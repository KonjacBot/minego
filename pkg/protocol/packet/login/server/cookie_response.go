package server

import "github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"

//codec:gen
type LoginCookieResponse struct {
	Key        string
	HasPayload bool
	//opt:optional:HasPayload
	Payload []byte `mc:"ByteArray"`
}

func (*LoginCookieResponse) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundLoginCookieResponse
}

func init() {
	registerPacket(packetid.ServerboundLoginCookieResponse, func() ServerboundPacket {
		return &LoginCookieResponse{}
	})
}
