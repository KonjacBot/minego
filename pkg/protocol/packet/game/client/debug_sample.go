package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

var _ ClientboundPacket = (*DebugSample)(nil)
var _ packet.Field = (*DebugSample)(nil)

// DebugSamplePacket
//
//codec:gen
type DebugSample struct {
	Sample          []int64
	DebugSampleType int32 `mc:"VarInt"`
}

func (DebugSample) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundDebugSample
}
