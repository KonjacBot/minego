package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

// codec:gen
type BlockEntityData struct {
	Position packet.Position
	Type     int32          `mc:"VarInt"`
	Data     nbt.RawMessage `mc:"NBT"`
}
