package client

import pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"

//codec:gen
type CustomPayload struct {
	Channel pk.Identifier
	Data    []byte `mc:"PluginMessageData"`
}
