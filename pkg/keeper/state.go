package keeper

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v3/pkg/mc/wire"

	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/server"
)

// state is what the keeper remembers about the player's world, built from the
// packets that pass through it in both directions. A core that attaches gets a
// snapshot of it (see snapshot.go) and ends up where a client that never left
// would be.
//
// Packets the keeper does not understand are still forwarded; they are simply
// not part of the snapshot. Decoding failures only lose that piece of state.
type state struct {
	// config is every configuration-phase packet the server sent (registries,
	// tags, known packs, features), replayed to the core's configuration phase.
	config []pk.Packet

	// login is the server's last Login and respawn its latest Respawn after it;
	// replayed in that order they put the core in the current dimension.
	login    []byte
	respawn  []byte
	playerID int32
	// loaded is set once PlayerLoaded went to the server for the current world;
	// the core's duplicate is swallowed.
	loaded bool

	// singles keeps the last packet of each kind whose latest copy is the whole
	// state (time, health, experience, world border, recipes...).
	singles map[packetid.ClientboundPacketID]pk.Packet
	// events are the persistent game events (game mode, weather, waiting for
	// chunks), by event id in arrival order.
	events []pk.Packet
	// recipes is the recipe book additions and removals in order.
	recipes []pk.Packet
	// effects are the player's own mob effects by effect id.
	effects map[int32]pk.Packet
	// players is the tab list: each player's raw field per PlayerInfoUpdate
	// action bit.
	players map[uuid.UUID]map[int][]byte

	world    world
	inv      inventory
	self     selfState
	nextPort int32
	// inBundle is set between a server's two BundleDelimiter packets.
	inBundle bool
}

// selfState is the player state the server never echoes back: the client
// predicts it and the keeper follows what the core sent.
type selfState struct {
	known      bool
	x, y, z    float64
	yaw, pitch float32
	moveFlags  int8
	held       int32
	// abilities is the server's last PlayerAbilities; flying is what the core
	// reported since.
	flying, flyingKnown bool
	input               uint8
	sprinting           bool
	usingItem           bool
	sequence            int32
}

// syntheticTeleportBase starts the teleport ids the keeper makes up for
// snapshots, far from the server's counter, so their confirmations can be
// told apart and swallowed.
const syntheticTeleportBase = 1 << 30

func newState() *state {
	s := &state{nextPort: syntheticTeleportBase}
	s.resetPlay()
	return s
}

// resetPlay forgets everything tied to one play session (a new Login).
func (s *state) resetPlay() {
	s.login, s.respawn = nil, nil
	s.loaded = false
	s.singles = make(map[packetid.ClientboundPacketID]pk.Packet)
	s.events = nil
	s.recipes = nil
	s.effects = make(map[int32]pk.Packet)
	s.players = make(map[uuid.UUID]map[int][]byte)
	s.world = newWorld()
	s.inv = newInventory()
	s.self = selfState{held: -1}
	s.inBundle = false
}

// singleKinds are the packets whose last copy is all the state they carry.
var singleKinds = map[packetid.ClientboundPacketID]bool{
	packetid.ClientboundChangeDifficulty:         true,
	packetid.ClientboundUpdateRecipes:            true,
	packetid.ClientboundRecipeBookSettings:       true,
	packetid.ClientboundCommands:                 true,
	packetid.ClientboundServerData:               true,
	packetid.ClientboundServerLinks:              true,
	packetid.ClientboundUpdateTags:               true,
	packetid.ClientboundTabList:                  true,
	packetid.ClientboundInitializeBorder:         true,
	packetid.ClientboundSetBorderCenter:          true,
	packetid.ClientboundSetBorderLerpSize:        true,
	packetid.ClientboundSetBorderSize:            true,
	packetid.ClientboundSetBorderWarningDelay:    true,
	packetid.ClientboundSetBorderWarningDistance: true,
	packetid.ClientboundSetTime:                  true,
	packetid.ClientboundSetDefaultSpawnPosition:  true,
	packetid.ClientboundGameRuleValues:           true,
	packetid.ClientboundTickingState:             true,
	packetid.ClientboundTickingStep:              true,
	packetid.ClientboundSetChunkCacheRadius:      true,
	packetid.ClientboundSetSimulationDistance:    true,
	packetid.ClientboundSetChunkCacheCenter:      true,
	packetid.ClientboundSetExperience:            true,
	packetid.ClientboundSetHealth:                true,
}

// persistentEvents are the GameEvent ids that describe lasting state.
var persistentEvents = map[uint8]bool{
	1:  true, // stop raining
	2:  true, // start raining
	3:  true, // change game mode
	7:  true, // rain level
	8:  true, // thunder level
	11: true, // immediate respawn
	12: true, // limited crafting
	13: true, // level chunks load start
}

// fromServer records a play-phase packet the server sent. It returns an error
// only for packets it should have understood; the caller logs and moves on.
func (s *state) fromServer(p pk.Packet) error {
	id := packetid.ClientboundPacketID(p.ID)
	if singleKinds[id] {
		s.singles[id] = p
		return nil
	}
	switch id {
	case packetid.ClientboundLogin:
		var login client.Login
		if err := decode(p, &login); err != nil {
			return err
		}
		s.resetPlay()
		s.login = p.Data
		s.playerID = login.PlayerID
		s.world.dimension = login.CommonPlayerSpawnInfo.Dimension
	case packetid.ClientboundRespawn:
		var respawn client.Respawn
		if err := decode(p, &respawn); err != nil {
			return err
		}
		s.respawn = p.Data
		if respawn.CommonPlayerSpawnInfo.Dimension != s.world.dimension {
			// Like the vanilla client (and minego): only a new dimension replaces the
			// level; respawning in the same one keeps chunks and entities.
			s.world = newWorld()
			s.world.dimension = respawn.CommonPlayerSpawnInfo.Dimension
		}
		s.loaded = false
		s.effects = make(map[int32]pk.Packet)
		s.inv.open = nil
		s.self.sprinting, s.self.usingItem = false, false
	case packetid.BundleDelimiter:
		s.inBundle = !s.inBundle
	case packetid.ClientboundGameEvent:
		var event client.GameEvent
		if err := decode(p, &event); err != nil {
			return err
		}
		if !persistentEvents[event.Event] {
			return nil
		}
		s.events = slices.DeleteFunc(s.events, func(old pk.Packet) bool {
			return p.Data[0] == old.Data[0] || (event.Event == 1 || event.Event == 2) && (old.Data[0] == 1 || old.Data[0] == 2)
		})
		s.events = append(s.events, p)
	case packetid.ClientboundSetHeldSlot:
		var held client.SetHeldItem
		if err := decode(p, &held); err != nil {
			return err
		}
		s.self.held = held.Slot
	case packetid.ClientboundPlayerAbilities:
		s.singles[id] = p
		s.self.flyingKnown = false
	case packetid.ClientboundRecipeBookAdd, packetid.ClientboundRecipeBookRemove:
		s.recipes = append(s.recipes, p)
	case packetid.ClientboundUpdateMobEffect:
		var effect client.EntityEffect
		if err := decode(p, &effect); err != nil {
			return err
		}
		if effect.EntityID == s.playerID {
			s.effects[effect.EffectID] = p
		}
	case packetid.ClientboundRemoveMobEffect:
		var effect client.RemoveMobEffect
		if err := decode(p, &effect); err != nil {
			return err
		}
		if effect.EntityID == s.playerID {
			delete(s.effects, effect.EffectID)
		}
	case packetid.ClientboundPlayerInfoUpdate:
		return s.playerInfo(p.Data)
	case packetid.ClientboundPlayerInfoRemove:
		var remove client.PlayerInfoRemove
		if err := decode(p, &remove); err != nil {
			return err
		}
		for _, id := range remove.UUIDs {
			delete(s.players, id)
		}
	case packetid.ClientboundPlayerPosition:
		var pos client.PlayerPosition
		if err := decode(p, &pos); err != nil {
			return err
		}
		s.teleport(pos)
	default:
		if handled, err := s.world.fromServer(id, p, s.playerID); handled {
			return err
		}
		if handled, err := s.inv.fromServer(id, p); handled {
			return err
		}
	}
	return nil
}

// teleport applies a server position correction the way the client does.
func (s *state) teleport(p client.PlayerPosition) {
	rel := func(bit int32, old, v float64) float64 {
		if p.Flags&bit != 0 {
			return old + v
		}
		return v
	}
	s.self.x = rel(0x01, s.self.x, p.X)
	s.self.y = rel(0x02, s.self.y, p.Y)
	s.self.z = rel(0x04, s.self.z, p.Z)
	s.self.yaw = float32(rel(0x08, float64(s.self.yaw), float64(p.XRot)))
	s.self.pitch = float32(rel(0x10, float64(s.self.pitch), float64(p.YRot)))
	s.self.known = true
}

// fromCore records a play-phase packet the core sent to the server.
func (s *state) fromCore(p pk.Packet) error {
	id := packetid.ServerboundPacketID(p.ID)
	switch id {
	case packetid.ServerboundMovePlayerPos:
		var m server.MovePlayerPos
		if err := decode(p, &m); err != nil {
			return err
		}
		s.self.x, s.self.y, s.self.z, s.self.moveFlags, s.self.known = m.X, m.FeetY, m.Z, m.Flags, true
	case packetid.ServerboundMovePlayerPosRot:
		var m server.MovePlayerPosRot
		if err := decode(p, &m); err != nil {
			return err
		}
		s.self.x, s.self.y, s.self.z, s.self.moveFlags, s.self.known = m.X, m.FeetY, m.Z, m.Flags, true
		s.self.yaw, s.self.pitch = m.XRot, m.YRot
	case packetid.ServerboundMovePlayerRot:
		var m server.MovePlayerRot
		if err := decode(p, &m); err != nil {
			return err
		}
		s.self.yaw, s.self.pitch, s.self.moveFlags = m.XRot, m.YRot, m.Flags
	case packetid.ServerboundMovePlayerStatusOnly:
		var m server.MovePlayerStatusOnly
		if err := decode(p, &m); err != nil {
			return err
		}
		s.self.moveFlags = m.Flags
	case packetid.ServerboundPlayerAbilities:
		var a server.PlayerAbilities
		if err := decode(p, &a); err != nil {
			return err
		}
		s.self.flying, s.self.flyingKnown = a.Flags&0x02 != 0, true
	case packetid.ServerboundSetCarriedItem:
		var held server.SetCarriedItem
		if err := decode(p, &held); err != nil {
			return err
		}
		s.self.held = int32(held.Slot)
		s.self.usingItem = false
	case packetid.ServerboundPlayerInput:
		var in server.PlayerInput
		if err := decode(p, &in); err != nil {
			return err
		}
		s.self.input = in.Flags
	case packetid.ServerboundPlayerCommand:
		var cmd server.PlayerCommand
		if err := decode(p, &cmd); err != nil {
			return err
		}
		switch cmd.ActionID {
		case commandStartSprint:
			s.self.sprinting = true
		case commandStopSprint:
			s.self.sprinting = false
		}
	case packetid.ServerboundUseItem:
		s.self.usingItem = true
	case packetid.ServerboundPlayerAction:
		var action server.PlayerAction
		if err := decode(p, &action); err != nil {
			return err
		}
		s.self.sequence = max(s.self.sequence, action.Sequence)
		if action.Status == actionReleaseUseItem {
			s.self.usingItem = false
		}
	case packetid.ServerboundPlayerLoaded:
		s.loaded = true
	default:
		return s.inv.fromCore(id, p)
	}
	return nil
}

// PlayerCommand and PlayerAction values the keeper reads or sends.
const (
	commandStartSprint   = 1
	commandStopSprint    = 2
	actionReleaseUseItem = 5
)

// neutral returns the packets that leave the player standing still when the
// core goes away mid-action: release keys and sprint, stop using an item and
// close an open container (the core reopens what it needs after checkpoint).
func (s *state) neutral() []server.ServerboundPacket {
	var out []server.ServerboundPacket
	if s.self.input != 0 {
		out = append(out, &server.PlayerInput{})
		s.self.input = 0
	}
	if s.self.sprinting {
		out = append(out, &server.PlayerCommand{EntityID: s.playerID, ActionID: commandStopSprint})
		s.self.sprinting = false
	}
	if s.self.usingItem {
		out = append(out, &server.PlayerAction{Status: actionReleaseUseItem, Sequence: s.self.sequence})
		s.self.usingItem = false
	}
	if s.inv.open != nil {
		out = append(out, &server.ContainerClose{WindowID: s.inv.open.id})
		s.inv.open = nil
	}
	return out
}

// decode reads the packet into v. It does not insist on consuming all of the
// payload: the keeper only needs the fields it looks at. Calling Decode on the
// concrete type keeps v on the caller's stack.
func decode[T any, P interface {
	*T
	wire.Decoder
}](p pk.Packet, v P) error {
	var r wire.Reader
	r.Reset(p.Data)
	v.Decode(&r)
	if err := r.Err(); err != nil {
		return fmt.Errorf("decode packet %#x at byte %d/%d: %w", p.ID, r.Offset(), r.Size(), err)
	}
	return nil
}

func marshal(p client.ClientboundPacket) pk.Packet {
	return pk.Marshal(p.PacketID(), p)
}

// playerField returns what finds the end of one PlayerInfoUpdate action's field.
func playerField(mask int) func(*wire.Reader) {
	switch mask {
	case 0x01:
		return (*client.PlayerInfoAddPlayer)(nil).Skip
	case 0x02:
		return (*client.PlayerInfoInitializeChat)(nil).Skip
	case 0x04:
		return (*client.PlayerInfoUpdateGameMode)(nil).Skip
	case 0x08:
		return (*client.PlayerInfoUpdateListed)(nil).Skip
	case 0x10:
		return (*client.PlayerInfoUpdateLatency)(nil).Skip
	case 0x20:
		return (*client.PlayerInfoUpdateDisplayName)(nil).Skip
	case 0x40:
		return (*client.PlayerInfoUpdateListPriority)(nil).Skip
	case 0x80:
		return (*client.PlayerInfoUpdateHat)(nil).Skip
	}
	return nil
}

// playerInfo merges a PlayerInfoUpdate into the tab list, keeping each
// player's raw field per action (the newest wins).
func (s *state) playerInfo(data []byte) error {
	r := wire.NewReader(data)
	actions := r.Uint8()
	count := r.Count(16)
	for range count {
		id := r.UUID()
		if err := r.Err(); err != nil {
			return err
		}
		fields := map[int][]byte{}
		for mask := 1; mask <= 0x80; mask <<= 1 {
			if int(actions)&mask == 0 {
				continue
			}
			skip := playerField(mask)
			if skip == nil {
				return fmt.Errorf("player info action %#x", mask)
			}
			raw, err := span(r, skip)
			if err != nil {
				return err
			}
			fields[mask] = raw
		}
		known := s.players[id]
		if known == nil {
			known = map[int][]byte{}
			s.players[id] = known
		}
		maps.Copy(known, fields)
	}
	return r.Err()
}

// playerGroups splits the tab list into PlayerInfoUpdate packets whose players
// all carry the same actions, which is what the packet format requires.
func (s *state) playerGroups() []pk.Packet {
	groups := map[int][]uuid.UUID{}
	for id, fields := range s.players {
		set := 0
		for mask := range fields {
			set |= mask
		}
		groups[set] = append(groups[set], id)
	}
	out := make([]pk.Packet, 0, len(groups))
	for _, set := range slices.Sorted(maps.Keys(groups)) {
		ids := groups[set]
		slices.SortFunc(ids, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
		data := append([]byte{byte(set)}, varint(int32(len(ids)))...)
		for _, id := range ids {
			data = append(data, id[:]...)
			for mask := 1; mask <= 0x80; mask <<= 1 {
				data = append(data, s.players[id][mask]...)
			}
		}
		out = append(out, pk.Packet{ID: int32(packetid.ClientboundPlayerInfoUpdate), Data: data})
	}
	return out
}
