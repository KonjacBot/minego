package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type ContainerLoot struct {
	Data nbt.RawMessage `mc:"NBT"`
}

func (*ContainerLoot) ID() string {
	return "minecraft:container_loot"
}
