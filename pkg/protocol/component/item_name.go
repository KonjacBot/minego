package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
)

//codec:gen
type ItemName struct {
	Name chat.Message
}

func (*ItemName) ID() string {
	return "minecraft:item_name"
}
