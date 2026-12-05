package server

import "github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"

//codec:gen
type RecipeBookChangeSettings struct {
	BookId       int32 `mc:"VarInt"`
	BookOpen     bool
	FilterActive bool
}

func (*RecipeBookChangeSettings) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundRecipeBookChangeSettings
}

func init() {
	registerPacket(packetid.ServerboundRecipeBookChangeSettings, func() ServerboundPacket {
		return &RecipeBookChangeSettings{}
	})
}
