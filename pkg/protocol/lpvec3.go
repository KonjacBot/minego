package protocol

import (
	"io"
	"math"

	"github.com/KonjacBot/minego/v3/pkg/mc/wire"
)

type LpVec3 struct {
	X, Y, Z float64
}

const (
	lpMaxVal = 1.7179869183e10
	lpMinVal = 3.051944088384301e-05
)

// Decode reads the packed vector: one byte of 0 is the zero vector; otherwise
// six bytes, plus a VarInt when the scale does not fit in two bits.
func (v *LpVec3) Decode(r *wire.Reader) {
	lowest := uint32(r.Uint8())
	if lowest == 0 {
		v.X, v.Y, v.Z = 0, 0, 0
		return
	}
	middle := uint32(r.Uint8())
	highest := uint32(r.Int32())
	buffer := uint64(highest)<<16 | uint64(middle)<<8 | uint64(lowest)

	scaleVal := uint64(lowest & 3)
	if lowest&4 == 4 {
		// Java: scale |= (VarInt.read(input) & 4294967295L) << 2
		scaleVal |= (uint64(uint32(r.VarInt())) & 0xFFFFFFFF) << 2
	}
	scale := float64(scaleVal)
	v.X = lpUnpack(int64(buffer>>3)) * scale
	v.Y = lpUnpack(int64(buffer>>18)) * scale
	v.Z = lpUnpack(int64(buffer>>33)) * scale
}

// lpEncode packs v: the lead bytes, and the scale's high part when partial.
func (v LpVec3) lpEncode() (buffer uint64, scale int64, partial, zero bool) {
	x, y, z := lpSanitize(v.X), lpSanitize(v.Y), lpSanitize(v.Z)
	chessboard := math.Max(math.Abs(x), math.Max(math.Abs(y), math.Abs(z)))
	if chessboard < lpMinVal {
		return 0, 0, false, true
	}
	scale = int64(math.Ceil(chessboard))
	partial = (scale & 3) != scale
	markers := scale
	if partial {
		markers = (scale & 3) | 4
	}
	xn := lpPack(x/float64(scale)) << 3
	yn := lpPack(y/float64(scale)) << 18
	zn := lpPack(z/float64(scale)) << 33
	return uint64(markers | xn | yn | zn), scale, partial, false
}

// Encode writes the packed vector.
func (v LpVec3) Encode(w *wire.Writer) {
	buffer, scale, partial, zero := v.lpEncode()
	if zero {
		w.Uint8(0)
		return
	}
	w.Uint8(byte(buffer))
	w.Uint8(byte(buffer >> 8))
	w.Int32(int32(uint32(buffer >> 16)))
	if partial {
		w.VarInt(int32(scale >> 2))
	}
}

// Len is the encoded size.
func (v LpVec3) Len() int {
	_, scale, partial, zero := v.lpEncode()
	switch {
	case zero:
		return 1
	case partial:
		return 6 + wire.VarIntLen(int32(scale>>2))
	}
	return 6
}

// Skip advances r over one packed vector.
func (*LpVec3) Skip(r *wire.Reader) {
	lowest := r.Uint8()
	if lowest == 0 {
		return
	}
	r.Skip(5)
	if lowest&4 == 4 {
		r.SkipVarInt()
	}
}

// ReadFrom implements io.ReaderFrom on top of Decode.
func (v *LpVec3) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, v) }

// WriteTo implements io.WriterTo on top of Encode.
func (v *LpVec3) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, *v) }

// 內部轉換工具
func lpSanitize(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	if v > lpMaxVal {
		return lpMaxVal
	}
	if v < -lpMaxVal {
		return -lpMaxVal
	}
	return v
}

func lpPack(v float64) int64 {
	return int64(math.Round((v*0.5 + 0.5) * 32766.0))
}

func lpUnpack(v int64) float64 {
	val := float64(v & 32767)
	if val > 32766.0 {
		val = 32766.0
	}
	return val*2.0/32766.0 - 1.0
}
