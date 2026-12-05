package client

import pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"

//codec:gen
type SetDefaultSpawnPosition struct {
	DimensionName pk.Identifier
	Location      pk.Position
	Yaw           float32
	Pitch         float32
}
