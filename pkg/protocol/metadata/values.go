package metadata

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/chat"
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
	"github.com/KonjacBot/minego/v3/pkg/mc/yggdrasil/user"
	"github.com/KonjacBot/minego/v3/pkg/protocol"
	"github.com/google/uuid"

	"github.com/KonjacBot/minego/v3/pkg/protocol/component"
	"github.com/KonjacBot/minego/v3/pkg/protocol/particle"
	"github.com/KonjacBot/minego/v3/pkg/protocol/slot"
)

type Byte struct {
	pk.Byte
}

func (b Byte) EntityMetadataType() MetadataType {
	return MetadataByte
}

type VarInt struct {
	pk.VarInt
}

func (b VarInt) EntityMetadataType() MetadataType {
	return MetadataVarInt
}

type VarLong struct {
	pk.VarLong
}

func (b VarLong) EntityMetadataType() MetadataType {
	return MetadataVarLong
}

type Float struct {
	pk.Float
}

func (b Float) EntityMetadataType() MetadataType {
	return MetadataFloat
}

type String struct {
	pk.String
}

func (b String) EntityMetadataType() MetadataType {
	return MetadataString
}

type Chat struct {
	chat.Message
}

func (b Chat) EntityMetadataType() MetadataType {
	return MetadataChat
}

type OptChat struct {
	pk.Option[chat.Message, *chat.Message]
}

func (b OptChat) EntityMetadataType() MetadataType {
	return MetadataChat
}

type Slot struct {
	slot.Slot
}

func (b Slot) EntityMetadataType() MetadataType {
	return MetadataSlot
}

type Boolean struct {
	pk.Boolean
}

func (b Boolean) EntityMetadataType() MetadataType {
	return MetadataBoolean
}

//codec:gen
type Rotation struct {
	X, Y, Z float32
}

func (b Rotation) EntityMetadataType() MetadataType {
	return MetadataRotation
}

type Position struct {
	pk.Position
}

func (b Position) EntityMetadataType() MetadataType {
	return MetadataPosition
}

type OptPosition struct {
	pk.Option[pk.Position, *pk.Position]
}

func (b OptPosition) EntityMetadataType() MetadataType {
	return MetadataOptPosition
}

type Direction struct {
	pk.VarInt
}

func (b Direction) EntityMetadataType() MetadataType {
	return MetadataDirection
}

type OptLivingEntity struct {
	pk.Option[pk.UUID, *pk.UUID]
}

func (b OptLivingEntity) EntityMetadataType() MetadataType {
	return MetadataOptLivingEntity
}

type BlockState struct {
	pk.VarInt
}

func (b BlockState) EntityMetadataType() MetadataType {
	return MetadataBlockState
}

type OptBlockState struct {
	pk.VarInt
}

func (b OptBlockState) EntityMetadataType() MetadataType {
	return MetadataOptBlockState
}

//codec:gen
type NBT struct {
	Data nbt.RawMessage `mc:"NBT"`
}

//func (b NBT) EntityMetadataType() MetadataType {
//	return MetadataNBT
//}

type Particle struct {
	particle.Particle
}

func (b Particle) EntityMetadataType() MetadataType {
	return MetadataParticle
}

//codec:gen
type Particles struct {
	Particles []particle.Particle
}

func (b Particles) EntityMetadataType() MetadataType {
	return MetadataParticles
}

//codec:gen
type VillagerData struct {
	Type, Profession, Level int32 `mc:"VarInt"`
}

func (b VillagerData) EntityMetadataType() MetadataType {
	return MetadataVillagerData
}

type OptVarInt struct {
	pk.Option[pk.VarInt, *pk.VarInt]
}

func (b OptVarInt) EntityMetadataType() MetadataType {
	return MetadataOptVarInt
}

type Pose struct {
	pk.VarInt
}

func (b Pose) EntityMetadataType() MetadataType {
	return MetadataPose
}

type CatVariant struct {
	pk.VarInt
}

func (b CatVariant) EntityMetadataType() MetadataType {
	return MetadataCatVariant
}

type CatSoundVariant struct {
	pk.VarInt
}

func (CatSoundVariant) EntityMetadataType() MetadataType {
	return MetadataCatSoundVariant
}

type CowVariant struct {
	pk.VarInt
}

func (CowVariant) EntityMetadataType() MetadataType {
	return MetadataCowVariant
}

type CowSoundVariant struct {
	pk.VarInt
}

func (CowSoundVariant) EntityMetadataType() MetadataType {
	return MetadataCowSoundVariant
}

type WolfVariant struct {
	pk.VarInt
}

func (WolfVariant) EntityMetadataType() MetadataType {
	return MetadataWolfVariant
}

type WolfSoundVariant struct {
	pk.VarInt
}

func (WolfSoundVariant) EntityMetadataType() MetadataType {
	return MetadataWolfSoundVariant
}

type FrogVariant struct {
	pk.VarInt
}

func (FrogVariant) EntityMetadataType() MetadataType {
	return MetadataFrogVariant
}

type PigVariant struct {
	pk.VarInt
}

func (PigVariant) EntityMetadataType() MetadataType {
	return MetadataPigVariant
}

type PigSoundVariant struct {
	pk.VarInt
}

func (PigSoundVariant) EntityMetadataType() MetadataType {
	return MetadataPigSoundVariant
}

type ChickenVariant struct {
	pk.VarInt
}

func (ChickenVariant) EntityMetadataType() MetadataType {
	return MetadataChickenVariant
}

type ChickenSoundVariant struct {
	pk.VarInt
}

func (ChickenSoundVariant) EntityMetadataType() MetadataType {
	return MetadataChickenSoundVariant
}

//codec:gen
type GlobalPosition struct {
	Dimension pk.Identifier
	Position  pk.Position
}

//codec:gen
type OptGlobalPosition struct {
	GlobalPosition pk.Option[GlobalPosition, *GlobalPosition]
}

func (OptGlobalPosition) EntityMetadataType() MetadataType {
	return MetadataOptGlobalPosition
}

type PaintingVariant struct {
	pk.OptID[component.PaintingVariantData, *component.PaintingVariantData]
}

func (PaintingVariant) EntityMetadataType() MetadataType {
	return MetadataPaintingVariant
}

type SnifferVariant struct {
	pk.VarInt
}

func (SnifferVariant) EntityMetadataType() MetadataType {
	return MetadataSnifferVariant
}

type ArmadilloState struct {
	pk.VarInt
}

func (ArmadilloState) EntityMetadataType() MetadataType {
	return MetadataArmadilloState
}

type CopperGolemState struct {
	pk.VarInt
}

func (CopperGolemState) EntityMetadataType() MetadataType {
	return MetadataCopperGolemState
}

type WeatheringCopperState struct {
	pk.VarInt
}

func (WeatheringCopperState) EntityMetadataType() MetadataType {
	return MetadataWeatheringCopperState
}

type ZombieNautilusVariant struct {
	pk.VarInt
}

func (ZombieNautilusVariant) EntityMetadataType() MetadataType {
	return MetadataZombieNautilusVariant
}

type HumanoidArm struct {
	pk.VarInt
}

func (HumanoidArm) EntityMetadataType() MetadataType {
	return MetadataHumanoidArm
}

//codec:gen
type Vector3 struct {
	X, Y, Z float32
}

func (Vector3) EntityMetadataType() MetadataType {
	return MetadataVector3
}

//codec:gen
type Quaternion struct {
	X, Y, Z, W float32
}

func (Quaternion) EntityMetadataType() MetadataType {
	return MetadataQuaternion
}

//codec:gen
type ResolvableProfilePartial struct {
	Name     string
	UUID     uuid.UUID `mc:"UUID"`
	Property []user.Property
}

//codec:gen
type ResolvableProfile struct {
	IsFullProfile bool
	//opt:enum:IsFullProfile:true
	Profile *protocol.GameProfile
	//opt:enum:IsFullProfile:false
	Partial *ResolvableProfilePartial
	Body    pk.Option[pk.Identifier, *pk.Identifier]
	Cape    pk.Option[pk.Identifier, *pk.Identifier]
	Elytra  pk.Option[pk.Identifier, *pk.Identifier]
	Model   bool
}

func (ResolvableProfile) EntityMetadataType() MetadataType {
	return MetadataResolvableProfile
}
