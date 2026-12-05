package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
)

//codec:gen
type Lore struct {
	Lines []chat.Message
}

func (*Lore) ID() string {
	return "minecraft:lore"
}
