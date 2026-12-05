package player

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-gl/mathgl/mgl64"

	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/level/block"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"

	"github.com/KonjacBot/minego/v3/pkg/bot"
	"github.com/KonjacBot/minego/v3/pkg/game/world"
	"github.com/KonjacBot/minego/v3/pkg/protocol"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/server"
)

type Player struct {
	c  bot.Client
	mu sync.RWMutex

	abilities                               int8
	entity                                  *world.Entity
	stateID, sequence, acknowledgedSequence int32
	sequenceChanged                         chan struct{}
	noTeleport                              bool

	// packetsReceived counts incoming packets; CheckServer watches it move.
	packetsReceived atomic.Uint64
}

// New 創建新的 Player 實例
// Option configures a Player.
type Option func(*Player)

// WithoutTeleport leaves ClientboundPlayerPosition to the caller: the Player no longer
// updates its entity, confirms the teleport or sends the follow-up move packet.
func WithoutTeleport() Option { return func(p *Player) { p.noTeleport = true } }

func New(c bot.Client, opts ...Option) *Player {
	pl := &Player{
		c:               c,
		entity:          &world.Entity{},
		stateID:         1,
		sequenceChanged: make(chan struct{}),
	}
	for _, opt := range opts {
		opt(pl)
	}

	startup := sync.OnceFunc(func() {
		//go func() {
		//	ticker := time.NewTicker(50 * time.Millisecond)
		//	for range ticker.C {
		//		_ = c.WritePacket(context.Background(), &server.ClientTickEnd{})
		//	}
		//}()
	})
	// loadedPending 表示進入新世界(Login、Respawn,包含 proxy 換分流)後還沒回報 PlayerLoaded。
	// 伺服器在收到之前會忽略玩家的移動、也不送校正,所以每次換世界都要再回報一次,不能只在連線時回報。
	var loadedPending atomic.Bool
	loadedPending.Store(true)

	c.Bus().OnFrame(func(packetid.ClientboundPacketID, int) {
		pl.packetsReceived.Add(1)
	})

	c.Bus().On(func(ctx context.Context, p *client.KeepAlive) {
		_ = c.WritePacket(ctx, &server.KeepAlive{
			ID: p.ID,
		})
	})
	c.Bus().On(func(ctx context.Context, _ *client.ChunkBatchFinished) {
		_ = c.WritePacket(ctx, &server.ChunkBatchReceived{
			ChunksPerTick: 64,
		})
	})
	c.Bus().On(func(ctx context.Context, p *client.PlayerAbilities) {
		pl.mu.Lock()
		pl.abilities = p.Flags
		pl.mu.Unlock()
	})
	c.Bus().On(func(ctx context.Context, p *client.BlockChangedAck) {
		pl.UpdateSequence(p.Sequence)
	})

	c.Bus().On(func(_ context.Context, _ *client.Respawn) {
		loadedPending.Store(true)
	})
	c.Bus().On(func(ctx context.Context, p *client.Login) {
		loadedPending.Store(true)
		startup()
		c.WritePacket(ctx, &server.ClientInformation{
			Location:            "zh_TW",
			ViewDistance:        16,
			ChatMode:            0,
			ChatColor:           true,
			DisplayedSkinParts:  127,
			MainHand:            0,
			EnableTextFiltering: false,
			AllowListing:        true,
			ParticleStatus:      0,
		})

		_ = c.WritePacket(ctx, &server.PlayerLoaded{})
		_ = c.WritePacket(ctx, &server.ClientTickEnd{})
	})
	c.Bus().On(func(ctx context.Context, p *client.Ping) {
		_ = c.WritePacket(ctx, &server.Pong{ID: p.ID})
	})
	c.Bus().On(func(ctx context.Context, p *client.SystemChatMessage) {
		if !p.Overlay {
			c.Bus().Emit(ctx, MessageEvent{Message: p.Content})
		}
	})
	c.Bus().On(func(ctx context.Context, p *client.PlayerPosition) {
		if pl.noTeleport {
			return
		}
		position := pl.entity.Position()
		if p.Flags&0x01 != 0 {
			position[0] += p.X
		} else {
			position[0] = p.X
		}

		if p.Flags&0x02 != 0 {
			position[1] += p.Y
		} else {
			position[1] = p.Y
		}

		if p.Flags&0x04 != 0 {
			position[2] += p.Z
		} else {
			position[2] = p.Z
		}

		pl.entity.SetPosition(position)

		rot := pl.entity.Rotation()
		if p.Flags&0x08 != 0 {
			rot[0] += float64(p.XRot)
		} else {
			rot[0] = float64(p.XRot)
		}

		if p.Flags&0x10 != 0 {
			rot[1] += float64(p.YRot)
		} else {
			rot[1] = float64(p.YRot)
		}
		pl.entity.SetRotation(rot)

		_ = c.WritePacket(ctx, &server.AcceptTeleportation{TeleportID: p.ID})
		_ = c.WritePacket(ctx, &server.MovePlayerPosRot{
			X:     position[0],
			FeetY: position[1],
			Z:     position[2],
			XRot:  float32(rot[0]),
			YRot:  float32(rot[1]),
			Flags: 0x00,
		})
	})
	c.Bus().On(func(ctx context.Context, p *client.PlayerRotation) {
		pl.entity.SetRotation(mgl64.Vec2{float64(p.Yaw), float64(p.Pitch)})
	})

	return pl
}

// CheckServer waits, for up to 5 seconds, until the server sends a packet,
// as a sign that it is responsive.
func (p *Player) CheckServer() {
	deadline := time.Now().Add(5 * time.Second)
	seen := p.packetsReceived.Load()
	wait := 5 * time.Millisecond // a busy server answers within a few ms
	for p.c.IsConnected() && time.Now().Before(deadline) {
		time.Sleep(wait)
		if p.packetsReceived.Load() != seen {
			return
		}
		wait = 50 * time.Millisecond
	}
}

// StateID 返回當前狀態 ID
func (p *Player) StateID() int32 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.stateID
}

// UpdateStateID 更新狀態 ID
func (p *Player) UpdateStateID(id int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stateID = id
}

// Sequence 返回當前互動狀態 ID
func (p *Player) Sequence() int32 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.sequence
}

// AcknowledgedSequence returns the highest block-action sequence processed by
// the server. It is deliberately distinct from Sequence, which is the highest
// sequence allocated locally for an outgoing interaction.
func (p *Player) AcknowledgedSequence() int32 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.acknowledgedSequence
}

// UpdateSequence 更新互動狀態 ID
func (p *Player) UpdateSequence(id int32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if id > p.acknowledgedSequence {
		p.acknowledgedSequence = id
		close(p.sequenceChanged)
		p.sequenceChanged = make(chan struct{})
	}
	if id > p.sequence {
		p.sequence = id
	}
}

// WaitForSequence waits until the server acknowledges the given block-action
// sequence or the caller's context ends.
func (p *Player) WaitForSequence(ctx context.Context, id int32) error {
	for {
		p.mu.RLock()
		if p.acknowledgedSequence >= id {
			p.mu.RUnlock()
			return nil
		}
		changed := p.sequenceChanged
		p.mu.RUnlock()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
	}
}

func (p *Player) nextSequence() int32 {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sequence++
	return p.sequence
}

// Entity 返回玩家實體
func (p *Player) Entity() bot.Entity {
	return p.entity
}

// FlyTo 直線飛行到指定位置，每5格飛行一段
func (p *Player) FlyTo(pos mgl64.Vec3) error {
	if p.c == nil {
		return fmt.Errorf("client is not initialized")
	}

	if p.entity == nil {
		return fmt.Errorf("player entity is not initialized")
	}
	p.mu.RLock()
	canFly := p.abilities&0x04 != 0
	p.mu.RUnlock()
	if !canFly {
		return fmt.Errorf("player abilities not requirements")
	}

	currentPos := p.entity.Position()
	direction := pos.Sub(currentPos)
	distance := direction.Len()

	if distance == 0 {
		return nil // 已經在目標位置
	}

	const segmentLength = 5.0

	slog.Info("flyto begin", "from", vecString(currentPos), "target", vecString(pos), "distance", distance)

	for {
		currentPos = p.entity.Position()

		direction = pos.Sub(currentPos)
		distance = direction.Len()

		if distance < 0.05 {
			if err := p.c.WritePacket(context.Background(), &server.MovePlayerPos{
				X:     pos.X(),
				FeetY: pos.Y(),
				Z:     pos.Z(),
				Flags: 0x02,
			}); err != nil {
				return fmt.Errorf("failed to move player: %w", err)
			}
			slog.Info("flyto done", "at", vecString(currentPos))
			return nil
		}

		// 正規化方向向量
		direction = direction.Normalize()

		moveDistance := math.Min(segmentLength, distance)

		target := currentPos.Add(direction.Mul(moveDistance))

		slog.Info("flyto step", "target", vecString(target), "remaining", distance)
		p.entity.SetPosition(target)

		if err := p.c.WritePacket(context.Background(), &server.MovePlayerPos{
			X:     target.X(),
			FeetY: target.Y(),
			Z:     target.Z(),
			Flags: 0x02,
		}); err != nil {
			return fmt.Errorf("failed to move player: %w", err)
		}
		time.Sleep(50 * time.Millisecond)

		p.mu.RLock()
		canFly = p.abilities&0x04 != 0
		p.mu.RUnlock()
		if !canFly {
			return fmt.Errorf("player abilities not requirements")
		}
		if p.entity.Position().Sub(target).LenSqr() > 0.25 {
			return fmt.Errorf("failed to move player: position updated by server")
		}
	}
}

func vecString(v mgl64.Vec3) string {
	return fmt.Sprintf("%.2f,%.2f,%.2f", v.X(), v.Y(), v.Z())
}

// WalkTo uses fast A* to walk to an exact cell.
func (p *Player) WalkTo(pos mgl64.Vec3) error {
	return p.walkTo(pos, 0)
}

// WalkToWithin walks to the closest reachable cell within maxDistance of pos.
func (p *Player) WalkToWithin(pos mgl64.Vec3, maxDistance float64) error {
	if maxDistance < 0 {
		return fmt.Errorf("walk target distance must not be negative: %f", maxDistance)
	}
	return p.movePathTo(pos, maxDistance, false)
}

func (p *Player) walkTo(pos mgl64.Vec3, maxDistance float64) error {
	return p.movePathTo(pos, maxDistance, false)
}

// FlyToWithin follows a bounded voxel path through two-block-high air and
// stops within maxDistance of pos.
func (p *Player) FlyToWithin(pos mgl64.Vec3, maxDistance float64) error {
	if maxDistance < 0 {
		return fmt.Errorf("flight target distance must not be negative: %f", maxDistance)
	}
	p.mu.RLock()
	canFly := p.abilities&0x04 != 0
	p.mu.RUnlock()
	if !canFly {
		return fmt.Errorf("player abilities not requirements")
	}
	return p.movePathTo(pos, maxDistance, true)
}

func (p *Player) movePathTo(pos mgl64.Vec3, maxDistance float64, flight bool) error {
	if p.c == nil {
		return fmt.Errorf("client is not initialized")
	}

	if p.entity == nil {
		return fmt.Errorf("player entity is not initialized")
	}

	currentPos := p.entity.Position()

	var path []mgl64.Vec3
	var err error
	if flight {
		path, err = FastFlightAStarWithin(p.c.World(), currentPos, pos, 4096, maxDistance)
	} else {
		path, err = FastAStarWithin(p.c.World(), currentPos, pos, 4096, maxDistance)
	}
	if err != nil {
		return fmt.Errorf("failed to find path: %w", err)
	}

	if len(path) == 0 {
		return fmt.Errorf("no path found to target position")
	}

	// 沿著路徑移動
	for _, waypoint := range path {
		if flight {
			p.mu.RLock()
			canFly := p.abilities&0x04 != 0
			p.mu.RUnlock()
			if !canFly {
				return fmt.Errorf("player abilities not requirements")
			}
		}
		destination := mgl64.Vec3{waypoint.X() + 0.5, waypoint.Y(), waypoint.Z() + 0.5}
		if err := p.c.WritePacket(context.Background(), &server.MovePlayerPos{
			X:     destination.X(),
			FeetY: destination.Y(),
			Z:     destination.Z(),
			Flags: 0x0,
		}); err != nil {
			return fmt.Errorf("failed to move to waypoint: %w", err)
		}
		p.entity.SetPosition(destination)

		time.Sleep(10 * time.Millisecond)
	}

	return nil
}

func (p *Player) UpdateLocation() {
	_ = p.c.WritePacket(context.Background(), &server.MovePlayerPosRot{
		X:     p.entity.Position().X(),
		FeetY: p.entity.Position().Y(),
		Z:     p.entity.Position().Z(),
		XRot:  float32(p.entity.Rotation().X()),
		YRot:  float32(p.entity.Rotation().Y()),
		Flags: 0x00,
	})
}

// LookAt 看向指定位置
func (p *Player) LookAt(target mgl64.Vec3) error {
	if p.c == nil {
		return fmt.Errorf("client is not initialized")
	}

	if p.entity == nil {
		return fmt.Errorf("player entity is not initialized")
	}

	// 計算視角
	playerPos := p.entity.Position()
	direction := target.Sub(playerPos).Normalize()

	// 計算 yaw 和 pitch
	yaw := float32(math.Atan2(-direction.X(), direction.Z()) * 180 / math.Pi)
	pitch := float32(math.Asin(-direction.Y()) * 180 / math.Pi)

	p.entity.SetRotation(mgl64.Vec2{float64(yaw), float64(pitch)})

	return p.c.WritePacket(context.Background(), &server.MovePlayerRot{
		XRot:  yaw,
		YRot:  pitch,
		Flags: 0x00,
	})
}

// BreakBlock 破壞指定位置的方塊
func (p *Player) BreakBlock(pos protocol.Position) error {
	if _, err := p.StartBreakingBlock(context.Background(), pos, 1); err != nil {
		return err
	}
	_, err := p.FinishBreakingBlock(context.Background(), pos, 1)
	return err
}

// StartBreakingBlock sends START_DESTROY_BLOCK and returns its acknowledgement
// sequence. Survival callers must wait for the correct mining duration before
// sending FinishBreakingBlock.
func (p *Player) StartBreakingBlock(ctx context.Context, pos protocol.Position, face int8) (int32, error) {
	return p.writeBlockAction(ctx, 0, pos, face, "start destroy")
}

// FinishBreakingBlock sends STOP_DESTROY_BLOCK and returns its acknowledgement
// sequence.
func (p *Player) FinishBreakingBlock(ctx context.Context, pos protocol.Position, face int8) (int32, error) {
	return p.writeBlockAction(ctx, 2, pos, face, "finish destroy")
}

// CancelBreakingBlock sends ABORT_DESTROY_BLOCK and returns its acknowledgement
// sequence.
func (p *Player) CancelBreakingBlock(ctx context.Context, pos protocol.Position, face int8) (int32, error) {
	return p.writeBlockAction(ctx, 1, pos, face, "cancel destroy")
}

func (p *Player) writeBlockAction(ctx context.Context, status int32, pos protocol.Position, face int8, action string) (int32, error) {
	if p.c == nil {
		return 0, fmt.Errorf("client is not initialized")
	}
	sequence := p.nextSequence()
	packet := &server.PlayerAction{
		Status:   status,
		Sequence: sequence,
		Location: pk.Position{X: int(pos[0]), Y: int(pos[1]), Z: int(pos[2])},
		Face:     face,
	}
	if err := p.c.WritePacket(ctx, packet); err != nil {
		return sequence, fmt.Errorf("failed to send %s packet: %w", action, err)
	}
	return sequence, nil
}

// PlaceBlock 在指定位置放置方塊
func (p *Player) PlaceBlock(pos protocol.Position) error {
	_, err := p.PlaceBlockWithArgsContext(context.Background(), pos, 1, mgl64.Vec3{0.5, 0.5, 0.5})
	return err
}

// PlaceBlock 在指定位置放置方塊
func (p *Player) PlaceBlockWithArgs(pos protocol.Position, face int32, cursor mgl64.Vec3) error {
	_, err := p.PlaceBlockWithArgsContext(context.Background(), pos, face, cursor)
	return err
}

// PlaceBlockWithArgsContext sends UseItemOn and returns the exact sequence that
// the server will acknowledge.
func (p *Player) PlaceBlockWithArgsContext(ctx context.Context, pos protocol.Position, face int32, cursor mgl64.Vec3) (int32, error) {
	if p.c == nil {
		return 0, fmt.Errorf("client is not initialized")
	}
	sequence := p.nextSequence()
	packet := &server.UseItemOn{
		Hand:        0,
		Location:    pk.Position{X: int(pos[0]), Y: int(pos[1]), Z: int(pos[2])},
		Face:        face,
		CursorX:     float32(cursor[0]),
		CursorY:     float32(cursor[1]),
		CursorZ:     float32(cursor[2]),
		InsideBlock: false,
		Sequence:    sequence,
	}
	if err := p.c.WritePacket(ctx, packet); err != nil {
		return sequence, err
	}
	return sequence, nil
}

// OpenContainer 打開指定位置的容器
func (p *Player) OpenContainer(pos protocol.Position, hand int32) (bot.Container, error) {
	if p.c == nil {
		return nil, fmt.Errorf("client is not initialized")
	}
	w := p.c.World()
	if w == nil {
		return nil, fmt.Errorf("world is not initialized")
	}
	blk, err := w.GetBlock(pos)
	if err != nil {
		return nil, fmt.Errorf("failed to open container: %w", err)
	}
	if block.IsAirBlock(blk) {
		return nil, fmt.Errorf("failed to open container: block at %v is air", pos)
	}

	previousContainerID := p.c.Inventory().CurrentContainerID()
	// 發送使用物品封包來打開容器
	packet := &server.UseItemOn{
		Hand:           hand,
		Location:       pk.Position{X: int(pos[0]), Y: int(pos[1]), Z: int(pos[2])},
		Face:           1,
		CursorX:        0.5,
		CursorY:        0.5,
		CursorZ:        0.5,
		InsideBlock:    false,
		WorldBorderHit: false,
		Sequence:       p.nextSequence(),
	}

	if err := p.c.WritePacket(context.Background(), packet); err != nil {
		return nil, fmt.Errorf("failed to open container: %w", err)
	}

	return p.waitForContainer(previousContainerID)
}

// UseItem 使用指定手中的物品,帶著目前的視角:伺服器處理前會把玩家轉到封包的視角
// (ServerGamePacketListenerImpl.handleUseItem),水桶撈水、丟東西都照這個方向。
func (p *Player) UseItem(hand int8) error {
	if p.c == nil {
		return fmt.Errorf("client is not initialized")
	}

	rot := p.entity.Rotation()
	return p.c.WritePacket(context.Background(), &server.UseItem{
		Hand:     int32(hand),
		Sequence: p.nextSequence(),
		Yaw:      float32(rot.X()),
		Pitch:    float32(rot.Y()),
	})
}

// OpenMenu 打開指定命令的選單
func (p *Player) OpenMenu(command string) (bot.Container, error) {
	if p.c == nil {
		return nil, fmt.Errorf("client is not initialized")
	}

	previousContainerID := p.c.Inventory().CurrentContainerID()
	if err := p.c.WritePacket(context.Background(), &server.ChatCommand{
		Command: command,
	}); err != nil {
		return nil, fmt.Errorf("failed to open menu with command '%s': %w", command, err)
	}

	return p.waitForContainer(previousContainerID)
}

func (p *Player) waitForContainer(previousID int32) (bot.Container, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()

	for {
		currentID := p.c.Inventory().CurrentContainerID()
		container := p.c.Inventory().Container()
		if currentID > 0 && currentID != previousID && container != nil && container.SlotCount() > 0 {
			return container, nil
		}
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("failed to open container: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (p *Player) Command(msg string) error {
	return p.c.WritePacket(context.Background(), &server.ChatCommand{
		Command: msg,
	})
}

func (p *Player) Chat(msg string) error {
	return p.c.WritePacket(context.Background(), &server.Chat{
		Message:      msg,
		Acknowledged: pk.NewFixedBitSet(20),
	})
}
