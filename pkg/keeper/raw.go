package keeper

import (
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
)

// The snapshot reuses the server's own bytes wherever it can: finding where a
// field ends with the generated Skip functions (no values are built), then
// keeping that span. Re-encoding decoded values would depend on every minego
// type writing exactly what it reads, and a single asymmetric codec would make
// the core's decoder drop the connection.

// span advances r over one field with skip and returns the bytes it used. The
// result aliases r's buffer, which the keeper owns for as long as it keeps the
// packet.
func span(r *wire.Reader, skip func(*wire.Reader)) ([]byte, error) {
	start := r.Offset()
	skip(r)
	if err := r.Err(); err != nil {
		return nil, err
	}
	return r.Since(start), nil
}

func varint(v int32) []byte {
	w := wire.Writer{B: make([]byte, 0, wire.VarIntLen(v))}
	w.VarInt(v)
	return w.B
}
