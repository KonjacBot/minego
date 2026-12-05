package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
)

// BundleDelimiter
//
// codec:gen
type BundleDelimiter struct {
}

func (BundleDelimiter) PacketID() packetid.ClientboundPacketID {
	return packetid.BundleDelimiter
}
