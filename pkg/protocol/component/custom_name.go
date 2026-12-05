package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/chat"
)

//codec:gen
type CustomName struct {
	Name chat.Message
}

func (*CustomName) ID() string {
	return "minecraft:custom_name"
}
