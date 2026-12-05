package client

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

//codec:gen
type Disconnect struct {
	Reason chat.Message
}
