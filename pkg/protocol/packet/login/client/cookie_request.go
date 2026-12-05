package client

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type LoginCookieRequest struct {
	Key string `mc:"Identifier"`
}

func (*LoginCookieRequest) PacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundLoginCookieRequest
}

func init() {
	registerPacket(packetid.ClientboundLoginCookieRequest, func() ClientboundPacket {
		return &LoginCookieRequest{}
	})
}
