package component

import (
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type TooltipStyle struct {
	Style pk.Identifier
}

func (*TooltipStyle) ID() string {
	return "minecraft:tooltip_style"
}
