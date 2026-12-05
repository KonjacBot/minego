package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

var _ ClientboundPacket = (*LevelEvent)(nil)

//codec:gen
type LevelEvent struct {
	Type        int32
	Pos         pk.Position
	Data        int32
	GlobalEvent bool
}

func (LevelEvent) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundLevelEvent
}
