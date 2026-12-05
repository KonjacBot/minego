package bot

import (
	"github.com/go-gl/mathgl/mgl64"
	"github.com/google/uuid"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/entity"
	"github.com/KonjacBot/minego/v2/pkg/mc/level/block"

	"github.com/KonjacBot/minego/v2/pkg/protocol"
	"github.com/KonjacBot/minego/v2/pkg/protocol/metadata"
	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

type World interface {
	GetBlock(pos protocol.Position) (block.Block, error)
	SetBlock(pos protocol.Position, b block.Block) error

	GetNearbyBlocks(pos protocol.Position, radius int32) ([]block.Block, error)
	FindNearbyBlock(pos protocol.Position, radius int32, blk block.Block) (protocol.Position, error)

	Entities() []Entity
	GetEntity(id int32) Entity
	GetNearbyEntities(radius int32) []Entity
	GetEntitiesByType(entityType entity.ID) []Entity
}

type Entity interface {
	ID() int32
	UUID() uuid.UUID
	Type() entity.ID
	Position() mgl64.Vec3
	Rotation() mgl64.Vec2

	Metadata() map[uint8]metadata.Metadata
	Equipment() map[int8]slot.Slot
	// Data is the extra value sent with AddEntity: the facing direction (0 down, 1 up, 2 north, 3 south, 4 west, 5 east) for item frames and paintings.
	Data() int32

	SetPosition(pos mgl64.Vec3)
	SetRotation(rot mgl64.Vec2)
}
