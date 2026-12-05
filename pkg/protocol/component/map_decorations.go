package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type MapDecorations struct {
	Data nbt.RawMessage `mc:"NBT"` // Always a Compound Tag
}

func (*MapDecorations) ID() string {
	return "minecraft:map_decorations"
}
