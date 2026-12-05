package server

import "github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"

//codec:gen
type CookieResponse struct {
	Key        string `mc:"Identifier"`
	HasPayload bool
	//opt:optional:HasPayload
	Payload []int8 `mc:"Byte"`
}

func (*CookieResponse) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundCookieResponse
}

func init() {
	registerPacket(packetid.ServerboundCookieResponse, func() ServerboundPacket {
		return &CookieResponse{}
	})
}
