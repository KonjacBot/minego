package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

var _ ClientboundPacket = (*DeleteChat)(nil)
var _ packet.Field = (*DeleteChat)(nil)

// DeleteChatPacket
//
//codec:gen
type DeleteChat struct {
	MessageSignature []byte `mc:"ByteArray"`
}

func (DeleteChat) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundDeleteChat
}
