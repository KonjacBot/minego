package world

import (
	"container/list"
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/go-gl/mathgl/mgl64"
	"golang.org/x/exp/constraints"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/entity"
	"github.com/KonjacBot/minego/v2/pkg/mc/level"
	"github.com/KonjacBot/minego/v2/pkg/mc/level/block"

	"github.com/KonjacBot/minego/v2/pkg/bot"
	"github.com/KonjacBot/minego/v2/pkg/protocol"
	cp "github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

type World struct {
	c bot.Client

	noChunks       bool
	keepLight      bool
	keepHeightmaps bool
	chunkHeight    uint32
	columns        map[level.ChunkPos]*level.Chunk
	entities       map[int32]*Entity
	// dimension 是目前所在的維度(Login、Respawn 帶的 Dimension),由 entityLock 保護。
	dimension string

	entityLock sync.RWMutex
	chunkLock  sync.RWMutex
}

// Option 調整 World 的行為。
type Option func(*World)

// WithoutChunks 讓 World 不保存區塊(方塊讀寫都回傳 chunk not loaded),只管實體;
// 區塊由使用者自己的實作保存時用,避免同一份地形存兩次。
func WithoutChunks() Option { return func(w *World) { w.noChunks = true } }

// WithLight keeps the sky and block light that chunk packets carry. By default
// World drops it: it is about half of a column's memory, nothing in minego
// reads it, and World does not apply light updates, so it would go stale.
func WithLight() Option { return func(w *World) { w.keepLight = true } }

// WithHeightmaps keeps the heightmaps that chunk packets carry. By default
// World drops them, as nothing in minego reads them.
func WithHeightmaps() Option { return func(w *World) { w.keepHeightmaps = true } }

// storedColumn returns the part of a decoded column that World keeps. It is a
// new Chunk, so other subscribers to the same packet still see everything.
//
// The decoder allocates room for the tallest possible column and trims the
// slice afterwards; cloning the sections lets the unused tail be collected.
func (w *World) storedColumn(c *level.Chunk) *level.Chunk {
	stored := &level.Chunk{
		Sections:    slices.Clone(c.Sections),
		BlockEntity: c.BlockEntity,
		Status:      c.Status,
	}
	if w.keepLight {
		stored.Light = c.Light
	} else {
		for i := range stored.Sections {
			stored.Sections[i].SkyLight = nil
			stored.Sections[i].BlockLight = nil
		}
	}
	if w.keepHeightmaps {
		stored.HeightMaps = c.HeightMaps
	}
	shareSingleValueSections(stored.Sections)
	return stored
}

func NewWorld(c bot.Client, opts ...Option) *World {
	w := &World{
		c:        c,
		columns:  make(map[level.ChunkPos]*level.Chunk),
		entities: make(map[int32]*Entity),
	}
	for _, opt := range opts {
		opt(w)
	}

	c.Bus().On(func(ctx context.Context, p *cp.LevelChunkWithLight) {
		if w.noChunks {
			return
		}
		w.chunkLock.Lock()
		defer w.chunkLock.Unlock()

		w.columns[p.Pos] = w.storedColumn(p.Data)
	})

	c.Bus().On(func(ctx context.Context, p *cp.Login) {
		w.chunkLock.Lock()
		switch p.CommonPlayerSpawnInfo.DimensionType {
		case 0:
			w.chunkHeight = 384
		case 1, 2:
			fallthrough
		default:
			w.chunkHeight = 256
		}
		w.columns = make(map[level.ChunkPos]*level.Chunk)
		w.chunkLock.Unlock()

		w.entityLock.Lock()
		w.entities = make(map[int32]*Entity)
		w.dimension = p.CommonPlayerSpawnInfo.Dimension
		w.entityLock.Unlock()
	})

	c.Bus().On(func(ctx context.Context, p *cp.ForgetLevelChunk) {
		w.chunkLock.Lock()
		defer w.chunkLock.Unlock()

		delete(w.columns, level.ChunkPos(p.Pos))
	})

	c.Bus().On(func(ctx context.Context, p *cp.Respawn) {
		// 原版客戶端只在換維度時換掉整個世界;同一個維度的重生(伺服器的傳送外掛、跨區傳送也會送)
		// 留著原本的區塊與實體,伺服器也不會重送還在追蹤的實體。這裡照樣清掉的話,展示框這種不會動的實體
		// 要等人離開追蹤距離再回來才會有。
		dimension := p.CommonPlayerSpawnInfo.Dimension
		w.entityLock.Lock()
		same := w.dimension != "" && w.dimension == dimension
		w.dimension = dimension
		w.entityLock.Unlock()
		if same {
			return
		}
		w.chunkLock.Lock()
		switch p.CommonPlayerSpawnInfo.DimensionType {
		case 0:
			w.chunkHeight = 384
		case 1, 2:
			fallthrough
		default:
			w.chunkHeight = 256
		}

		w.columns = make(map[level.ChunkPos]*level.Chunk)
		w.chunkLock.Unlock()

		w.entityLock.Lock()
		w.entities = make(map[int32]*Entity)
		w.entityLock.Unlock()
	})

	c.Bus().On(func(ctx context.Context, p *cp.AddEntity) {
		entity := &Entity{
			id:         p.ID,
			entityUUID: p.UUID,
			entityType: entity.ID(p.Type),
			pos:        mgl64.Vec3{p.X, p.Y, p.Z},
			rot:        mgl64.Vec2{p.Yaw.ToDeg(), p.Pitch.ToDeg()},
			metadata:   nil,
			equipment:  nil,
			data:       p.Data,
		}
		w.entityLock.Lock()
		w.entities[p.ID] = entity
		w.entityLock.Unlock()
		c.Bus().Emit(ctx, EntityAddEvent{EntityID: p.ID})
	})
	c.Bus().On(func(ctx context.Context, p *cp.RemoveEntities) {
		var removed []*Entity
		w.entityLock.Lock()
		for _, d := range p.EntityIDs {
			e, ok := w.entities[d]
			if ok {
				delete(w.entities, d)
				removed = append(removed, e)
			}
		}
		w.entityLock.Unlock()
		for _, e := range removed {
			c.Bus().Emit(ctx, EntityRemoveEvent{Entity: e})
		}
	})
	c.Bus().On(func(ctx context.Context, p *cp.SetEntityMetadata) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.updateMetadata(p.Metadata.Data)
		}
	})
	c.Bus().On(func(ctx context.Context, p *cp.SetEquipment) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.mu.Lock()
			if e.equipment == nil {
				e.equipment = make(map[int8]slot.Slot)
			}
			for _, equipment := range p.Equipment {
				e.equipment[equipment.Slot] = equipment.Item.Clone()
			}
			e.mu.Unlock()
		}
	})
	c.Bus().On(func(ctx context.Context, p *cp.UpdateEntityPosition) {
		w.entityLock.RLock()
		defer w.entityLock.RUnlock()
		if e, ok := w.entities[p.EntityID]; ok {
			e.addPosition(mgl64.Vec3{float64(p.DeltaX) / 4096.0, float64(p.DeltaY) / 4096.0, float64(p.DeltaZ) / 4096.0})
		}
	})

	c.Bus().On(func(ctx context.Context, p *cp.UpdateEntityRotation) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.SetRotation(mgl64.Vec2{p.Yaw.ToDeg(), p.Pitch.ToDeg()})
		}
	})

	c.Bus().On(func(ctx context.Context, p *cp.UpdateEntityPositionAndRotation) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.addPosition(mgl64.Vec3{float64(p.DeltaX) / 4096.0, float64(p.DeltaY) / 4096.0, float64(p.DeltaZ) / 4096.0})
			e.SetRotation(mgl64.Vec2{p.Yaw.ToDeg(), p.Pitch.ToDeg()})
		}
	})
	c.Bus().On(func(ctx context.Context, p *cp.TeleportEntity) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.SetPosition(mgl64.Vec3{p.X, p.Y, p.Z})
			e.SetRotation(mgl64.Vec2{float64(p.Yaw), float64(p.Pitch)})
		}
	})
	c.Bus().On(func(ctx context.Context, p *cp.SynchronizeVehiclePosition) {
		w.entityLock.RLock()
		e, ok := w.entities[p.EntityID]
		w.entityLock.RUnlock()
		if ok {
			e.SetPosition(mgl64.Vec3{p.X, p.Y, p.Z})
			e.SetRotation(mgl64.Vec2{float64(p.Yaw), float64(p.Pitch)})
		}
	})

	c.Bus().On(func(ctx context.Context, p *cp.BlockUpdate) {
		if w.noChunks {
			return
		}
		w.chunkLock.Lock()
		defer w.chunkLock.Unlock()

		pos := protocol.Position{int32(p.Position.X), int32(p.Position.Y), int32(p.Position.Z)}
		chunkX := pos[0] >> 4
		chunkZ := pos[2] >> 4
		pos2d := level.ChunkPos{chunkX, chunkZ}

		chunk, ok := w.columns[pos2d]
		if !ok {
			return // chunk not loaded, ignore update
		}

		blockX := pos[0] & 15
		blockZ := pos[2] & 15
		sectionY := pos[1] >> 4
		blockY := pos[1] & 15

		if len(chunk.Sections) > 16 {
			sectionY += 4
		}

		if sectionY < 0 || int(sectionY) >= len(chunk.Sections) {
			return // invalid section Y coordinate
		}

		section := writableSection(chunk, sectionY)
		blockIdx := (blockY << 8) | (blockZ << 4) | blockX
		section.SetBlock(int(blockIdx), level.BlocksState(p.BlockState))
	})

	c.Bus().On(func(ctx context.Context, p *cp.UpdateSectionsBlocks) {
		if w.noChunks {
			return
		}
		w.chunkLock.Lock()
		defer w.chunkLock.Unlock()

		sectionX, sectionY, sectionZ := p.ToSectionPos()
		chunkX := sectionX
		chunkZ := sectionZ
		pos2d := level.ChunkPos{chunkX, chunkZ}

		chunk, ok := w.columns[pos2d]
		if !ok {
			return // chunk not loaded, ignore update
		}

		if len(chunk.Sections) > 16 {
			sectionY += 4
		}

		if sectionY < 0 || int(sectionY) >= len(chunk.Sections) {
			return // invalid section Y coordinate
		}

		section := writableSection(chunk, sectionY)
		blocks := p.ParseBlocks()

		for localPos, stateID := range blocks {
			blockX := localPos[0]
			blockY := localPos[1]
			blockZ := localPos[2]
			blockIdx := (blockY << 8) | (blockZ << 4) | blockX
			section.SetBlock(int(blockIdx), level.BlocksState(stateID))
		}
	})

	w.handleBlockEntities(c)

	return w
}

func (w *World) GetBlock(pos protocol.Position) (block.Block, error) {
	w.chunkLock.RLock()
	defer w.chunkLock.RUnlock()
	chunkX := pos[0] >> 4
	chunkZ := pos[2] >> 4
	pos2d := level.ChunkPos{chunkX, chunkZ}

	chunk, ok := w.columns[pos2d]
	if !ok {
		return nil, errors.New("chunk not loaded")
	}

	blockX := pos[0] & 15
	blockZ := pos[2] & 15
	blockY := pos[1] & 15
	blockIdx := (blockY << 8) | (blockZ << 4) | blockX
	sectionY := pos[1] >> 4
	if len(chunk.Sections) > 16 {
		sectionY += 4
	}
	if sectionY < 0 || int(sectionY) >= len(chunk.Sections) {
		return nil, errors.New("invalid section Y coordinate")
	}
	blockStateId := chunk.Sections[sectionY].GetBlock(int(blockIdx))
	if int(blockStateId) < 0 || int(blockStateId) >= len(block.StateList) {
		return nil, errors.New("unknown block state")
	}
	return block.StateList[blockStateId], nil
}

func (w *World) SetBlock(pos protocol.Position, blk block.Block) error {
	w.chunkLock.Lock()
	defer w.chunkLock.Unlock()

	chunkX := pos[0] >> 4
	chunkZ := pos[2] >> 4
	pos2d := level.ChunkPos{chunkX, chunkZ}

	chunk, ok := w.columns[pos2d]
	if !ok {
		return errors.New("chunk not loaded")
	}

	blockX := pos[0] & 15
	blockZ := pos[2] & 15
	sectionY := pos[1] >> 4
	blockY := pos[1] & 15
	if len(chunk.Sections) > 16 {
		sectionY += 4
	}
	if sectionY < 0 || int(sectionY) >= len(chunk.Sections) {
		return errors.New("invalid section Y coordinate")
	}

	section := writableSection(chunk, sectionY)

	blockIdx := (blockY << 8) | (blockZ << 4) | blockX
	stateID, ok := block.ToStateID[blk]
	if !ok {
		return errors.New("unknown block")
	}
	section.SetBlock(int(blockIdx), stateID)
	return nil
}

func (w *World) GetNearbyBlocks(pos protocol.Position, radius int32) ([]block.Block, error) {
	var blocks []block.Block

	for dx := -radius; dx <= radius; dx++ {
		for dy := -radius; dy <= radius; dy++ {
			for dz := -radius; dz <= radius; dz++ {
				blk, err := w.GetBlock(protocol.Position{pos[0] + dx, pos[1] + dy, pos[2] + dz})
				if err != nil {
					continue
				}
				blocks = append(blocks, blk)
			}
		}
	}

	return blocks, nil
}

func (w *World) FindNearbyBlock(pos protocol.Position, radius int32, blk block.Block) (protocol.Position, error) {
	visited := make(map[protocol.Position]bool)
	queue := list.New()
	start := pos
	queue.PushBack(start)
	visited[start] = true

	// Direction vectors for 6-way adjacent blocks
	dirs := []protocol.Position{
		{1, 0, 0}, {-1, 0, 0},
		{0, 1, 0}, {0, -1, 0},
		{0, 0, 1}, {0, 0, -1},
	}
	for queue.Len() > 0 {
		current := queue.Remove(queue.Front()).(protocol.Position)

		// Skip if beyond the radius
		if abs(current[0]-pos[0]) > radius || abs(current[1]-pos[1]) > radius || abs(current[2]-pos[2]) > radius {
			continue
		}

		// Check if current block matches target
		if currentBlock, err := w.GetBlock(current); err == nil {
			if currentBlock.ID() == blk.ID() {
				return current, nil
			}
		}

		// Check all 6 adjacent blocks
		for _, dir := range dirs {
			next := protocol.Position{
				current[0] + dir[0],
				current[1] + dir[1],
				current[2] + dir[2],
			}

			if !visited[next] {
				visited[next] = true
				queue.PushBack(next)
			}
		}
	}

	return protocol.Position{}, errors.New("block not found")
}

func (w *World) Entities() []bot.Entity {
	w.entityLock.RLock()
	defer w.entityLock.RUnlock()
	var entities []bot.Entity
	for _, e := range w.entities {
		entities = append(entities, e)
	}
	return entities
}

func (w *World) GetEntity(id int32) bot.Entity {
	w.entityLock.RLock()
	defer w.entityLock.RUnlock()
	entity, ok := w.entities[id]
	if !ok {
		return nil
	}
	return entity
}

func (w *World) GetNearbyEntities(radius int32) []bot.Entity {
	w.entityLock.RLock()
	defer w.entityLock.RUnlock()

	selfPos := w.c.Player().Entity().Position()
	var entities []bot.Entity

	for _, e := range w.entities {
		sqr := e.Position().Sub(selfPos).LenSqr()
		if sqr <= float64(radius)*float64(radius) {
			entities = append(entities, e)
		}
	}
	return entities
}

func (w *World) GetEntitiesByType(entityType entity.ID) []bot.Entity {
	w.entityLock.RLock()
	defer w.entityLock.RUnlock()

	var entities []bot.Entity
	for _, e := range w.entities {
		if e.Type() == entityType {
			entities = append(entities, e)
		}
	}
	return entities
}

func abs[T constraints.Signed | constraints.Float](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
