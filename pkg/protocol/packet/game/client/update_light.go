package client

import "github.com/KonjacBot/minego/v3/pkg/mc/level"

//codec:gen
type UpdateLight struct {
	ChunkX, ChunkZ int32 `mc:"VarInt"`
	Data           level.LightData
}
