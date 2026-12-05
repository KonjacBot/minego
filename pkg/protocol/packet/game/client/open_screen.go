package client

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

//codec:gen
type OpenScreen struct {
	WindowID    int32 `mc:"VarInt"`
	WindowType  int32 `mc:"VarInt"`
	WindowTitle chat.Message
}
