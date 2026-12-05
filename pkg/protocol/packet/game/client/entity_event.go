package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

var _ ClientboundPacket = (*EntityEvent)(nil)
var _ packet.Field = (*EntityEvent)(nil)

// EntityEventPacket
//
//codec:gen
type EntityEvent struct {
	EntityID int32
	EventID  int8
}

func (EntityEvent) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundEntityEvent
}
