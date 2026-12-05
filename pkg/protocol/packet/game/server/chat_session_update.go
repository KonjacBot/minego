package server

import (
	"github.com/google/uuid"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v2/pkg/mc/yggdrasil/user"
)

//codec:gen
type ChatSessionUpdate struct {
	SessionId uuid.UUID `mc:"UUID"`
	PublicKey user.PublicKey
}

func (*ChatSessionUpdate) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundChatSessionUpdate
}

func init() {
	registerPacket(packetid.ServerboundChatSessionUpdate, func() ServerboundPacket {
		return &ChatSessionUpdate{}
	})
}
