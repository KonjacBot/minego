package client

import "github.com/KonjacBot/minego/v3/pkg/protocol"

//codec:gen
type SetEntityVelocity struct {
	EntityID int32 `mc:"VarInt"`
	Velocity protocol.LpVec3
}
