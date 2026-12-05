package client

import "github.com/KonjacBot/minego/v3/pkg/mc/chat"

//codec:gen
type Disconnect struct {
	Reason chat.Message
}
