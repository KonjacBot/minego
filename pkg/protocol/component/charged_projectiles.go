package component

import (
	"github.com/KonjacBot/minego/v3/pkg/protocol/slot"
)

//codec:gen
type ChargedProjectiles struct {
	Projectiles []slot.ItemStackTemplate
}

func (*ChargedProjectiles) ID() string {
	return "minecraft:charged_projectiles"
}
