package client

import pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"

//codec:gen
type OpenSignEditor struct {
	Location pk.Position
	Front    bool
}
