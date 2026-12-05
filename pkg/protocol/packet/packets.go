package packet

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)
import loginclient "github.com/KonjacBot/minego/v3/pkg/protocol/packet/login/client"
import gameclient "github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
import configclient "github.com/KonjacBot/minego/v3/pkg/protocol/packet/configuration/client"
import loginserver "github.com/KonjacBot/minego/v3/pkg/protocol/packet/login/server"
import gameserver "github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/server"
import configserver "github.com/KonjacBot/minego/v3/pkg/protocol/packet/configuration/server"

type ServerboundPacket interface {
	pk.Field
	PacketID() packetid.ServerboundPacketID
}

type ClientboundPacket interface {
	pk.Field
	PacketID() packetid.ClientboundPacketID
}

type State int32

const (
	StateLogin State = iota
	StateConfig
	StatePlay
)

func GetClientPacket(state State, id int32) ClientboundPacket {
	switch state {
	case StateLogin:
		creator := loginclient.ClientboundPackets[packetid.ClientboundPacketID(id)]
		if creator != nil {
			return creator()
		}
	case StateConfig:
		creator := configclient.ClientboundPackets[packetid.ClientboundPacketID(id)]
		if creator != nil {
			return creator()
		}
	case StatePlay:
		creator := gameclient.ClientboundPackets[packetid.ClientboundPacketID(id)]
		if creator != nil {
			return creator()
		}
	}
	return nil
}

func GetServerPacket(state State, id int32) ServerboundPacket {
	switch state {
	case StateLogin:
		creator := loginserver.ServerboundPackets[packetid.ServerboundPacketID(id)]
		if creator == nil {
			return nil
		}
		return creator()
	case StateConfig:
		creator := configserver.ServerboundPackets[packetid.ServerboundPacketID(id)]
		if creator == nil {
			return nil
		}
		return creator()
	case StatePlay:
		creator := gameserver.ServerboundPackets[packetid.ServerboundPacketID(id)]
		if creator == nil {
			return nil
		}
		return creator()
	}
	return nil
}
