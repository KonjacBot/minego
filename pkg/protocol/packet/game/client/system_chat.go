package client

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

//codec:gen
type SystemChatMessage struct {
	Content chat.Message
	Overlay bool
}
