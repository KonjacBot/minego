package client

import (
	"io"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v2/pkg/mc/level"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

var _ ClientboundPacket = (*ForgetLevelChunk)(nil)

//codec:gen
type ForgetLevelChunk struct {
	Pos PackedChunkPos
}

func (ForgetLevelChunk) ClientboundPacketID() packetid.ClientboundPacketID {
	return packetid.ClientboundForgetLevelChunk
}

// PackedChunkPos 是原版 FriendlyByteBuf.writeChunkPos 的區塊座標:整個是一個 long,Z 在高 32 位元,
// 所以線上先 Z 後 X。照 level.ChunkPos(先 X 後 Z 兩個 int)讀會把 X、Z 讀反。
type PackedChunkPos level.ChunkPos

// Decode reads the packed long.
func (c *PackedChunkPos) Decode(r *wire.Reader) {
	v := r.Int64()
	*c = PackedChunkPos{int32(v), int32(v >> 32)}
}

// Encode writes the packed long.
func (c PackedChunkPos) Encode(w *wire.Writer) {
	w.Int64(int64(uint32(c[0])) | int64(c[1])<<32)
}

// Len is 8.
func (PackedChunkPos) Len() int { return 8 }

// Skip advances over one position.
func (*PackedChunkPos) Skip(r *wire.Reader) { r.Skip(8) }

func (c *PackedChunkPos) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, c) }

func (c PackedChunkPos) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, c) }
