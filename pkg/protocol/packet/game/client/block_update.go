package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

// codec:gen
type BlockUpdate struct {
	Position   packet.Position
	BlockState int32 `mc:"VarInt"`
}

func (BlockUpdate) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundBlockUpdate
}
