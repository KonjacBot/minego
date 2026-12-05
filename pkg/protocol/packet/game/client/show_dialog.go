package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

//codec:gen
type ShowDialog struct {
	DialogID int32 `mc:"VarInt"`
	//opt:id:DialogID
	DialogData nbt.RawMessage `mc:"NBT"`
}
