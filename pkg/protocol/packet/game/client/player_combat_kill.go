package client

import "github.com/KonjacBot/minego/v2/pkg/mc/chat"

//codec:gen
type CombatDeath struct {
	PlayerID int32 `mc:"VarInt"`
	Message  chat.Message
}
