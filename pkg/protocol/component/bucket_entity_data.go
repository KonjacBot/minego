package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

//codec:gen
type BucketEntityData struct {
	Data nbt.RawMessage `mc:"NBT"`
}

func (*BucketEntityData) ID() string {
	return "minecraft:bucket_entity_data"
}
