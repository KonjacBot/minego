package client

import (
	"github.com/KonjacBot/minego/v3/pkg/mc/chat"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"
)

//codec:gen
type ServerData struct {
	MOTD    chat.Message
	HasIcon bool
	//opt:optional:HasIcon
	Icon pk.ByteArray
}
