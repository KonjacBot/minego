package client

import pk "github.com/KonjacBot/minego/v2/pkg/mc/net/packet"

//codec:gen
type UpdateEntityRotation struct {
	EntityID   int32 `mc:"VarInt"`
	Yaw, Pitch pk.Angle
	OnGround   bool
}
