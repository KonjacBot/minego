package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"

	"github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
)

type ConfigCustomReportDetails struct {
	client.CustomReportDetails
}

func (*ConfigCustomReportDetails) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundConfigCustomReportDetails
}

func init() {
	registerPacket(packetid.ClientboundConfigCustomReportDetails, func() ClientboundPacket {
		return &ConfigCustomReportDetails{}
	})
}
