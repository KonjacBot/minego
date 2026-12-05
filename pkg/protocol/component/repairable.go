package component

import (
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type Repairable struct {
	Items pk.IDSet
}

func (*Repairable) ID() string {
	return "minecraft:repairable"
}
