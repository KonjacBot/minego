package client

import "github.com/KonjacBot/minego/v2/pkg/mc/nbt"

//codec:gen
type TagQueryResponse struct {
	TransactionID int32          `mc:"VarInt"`
	NBT           nbt.RawMessage `mc:"NBT"`
}
