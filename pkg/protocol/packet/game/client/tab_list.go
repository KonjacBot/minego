package client

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

//codec:gen
type SetTabListHeaderAndFooter struct {
	Header chat.Message
	Footer chat.Message
}
