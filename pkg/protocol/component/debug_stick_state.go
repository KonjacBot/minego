package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type DebugStickState struct {
	Data nbt.RawMessage `mc:"NBT"`
}

func (*DebugStickState) ID() string {
	return "minecraft:debug_stick_state"
}
