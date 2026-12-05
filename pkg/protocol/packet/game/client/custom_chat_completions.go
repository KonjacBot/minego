package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

var _ ClientboundPacket = (*CustomChatCompletions)(nil)
var _ packet.Field = (*CustomChatCompletions)(nil)

// CustomChatCompletionsPacket
//
//codec:gen
type CustomChatCompletions struct {
	Action  int32 `mc:"VarInt"`
	Entries []string
}

func (CustomChatCompletions) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundCustomChatCompletions
}
