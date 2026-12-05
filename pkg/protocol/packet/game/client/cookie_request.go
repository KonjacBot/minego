package client

import pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"

//codec:gen
type CookieRequest struct {
	Key pk.Identifier
}
