package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

//codec:gen
type Lock struct {
	Key nbt.RawMessage `mc:"NBT"`
}

func (*Lock) ID() string {
	return "minecraft:lock"
}
