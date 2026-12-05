package component

import (
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type UseCooldown struct {
	Seconds       float32
	CooldownGroup pk.Option[pk.Identifier, *pk.Identifier]
}

func (*UseCooldown) ID() string {
	return "minecraft:use_cooldown"
}
