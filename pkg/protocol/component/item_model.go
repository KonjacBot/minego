package component

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type ItemModel struct {
	Model packet.Identifier
}

func (*ItemModel) ID() string {
	return "minecraft:item_model"
}
