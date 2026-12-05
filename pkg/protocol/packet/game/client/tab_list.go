package client

import "github.com/KonjacBot/minego/v3/pkg/mc/chat"

//codec:gen
type SetTabListHeaderAndFooter struct {
	Header chat.Message
	Footer chat.Message
}
