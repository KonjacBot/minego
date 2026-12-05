package server

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type TestInstanceBlockAction struct {
	Position pk.Position
	Action   int32 `mc:"VarInt"`
	IsTest   bool
	//opt:optional:IsTest
	Test                int32 `mc:"VarInt"`
	SizeX, SizeY, SizeZ int32 `mc:"VarInt"`
	Rotation            int32 `mc:"VarInt"`
	IgnoredEntities     bool
	Status              int32 `mc:"VarInt"`
	HasErrorMessage     bool
	//opt:optional:HasErrorMessage
	ErrorMessage chat.Message
}

func (*TestInstanceBlockAction) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundTestInstanceBlockAction
}

func init() {
	registerPacket(packetid.ServerboundTestInstanceBlockAction, func() ServerboundPacket {
		return &TestInstanceBlockAction{}
	})
}
