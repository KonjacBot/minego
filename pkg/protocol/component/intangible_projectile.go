package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

//codec:gen
type IntangibleProjectile struct {
	Empty nbt.RawMessage `mc:"NBT"` // Always empty compound tag
}

func (*IntangibleProjectile) ID() string {
	return "minecraft:intangible_projectile"
}
