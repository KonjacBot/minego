package component

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type ItemModel struct {
	Model packet.Identifier
}

func (*ItemModel) ID() string {
	return "minecraft:item_model"
}
