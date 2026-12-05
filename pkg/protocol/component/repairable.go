package component

import (
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type Repairable struct {
	Items pk.IDSet
}

func (*Repairable) ID() string {
	return "minecraft:repairable"
}
