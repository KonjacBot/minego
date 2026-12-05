package client

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/chat"
	pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"
)

//codec:gen
type CommandSuggestionsMatch struct {
	Match   string
	Tooltip pk.Option[chat.Message, *chat.Message]
}

//codec:gen
type CommandSuggestions struct {
	ID      int32 `mc:"VarInt"`
	Start   int32 `mc:"VarInt"`
	Length  int32 `mc:"VarInt"`
	Matches []CommandSuggestionsMatch
}
