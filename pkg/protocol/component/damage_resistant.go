package component

import (
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type DamageResistant struct {
	Types pk.IDSet // HolderSet of damage types
}

func (*DamageResistant) ID() string {
	return "minecraft:damage_resistant"
}
