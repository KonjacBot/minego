package packet

import (
	"bytes"
	"encoding/hex"
	"flag"
	"io"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
	configclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/configuration/client"
	configserver "github.com/KonjacBot/minego/v2/pkg/protocol/packet/configuration/server"
	gameclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
	gameserver "github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/server"
	loginclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/login/client"
	loginserver "github.com/KonjacBot/minego/v2/pkg/protocol/packet/login/server"
)

// golden.txt holds, for every registered packet, a few randomly filled values
// as the bytes the original reflection-free io codec wrote for them. The
// generated codecs must produce those same bytes and read them back, which is
// the compatibility guarantee for replacing the codec generator.
//
// Regenerate (only when a packet's wire format intentionally changes):
//
//	go test ./pkg/protocol/packet -run TestGoldenUpdate -golden
var updateGolden = flag.Bool("golden", false, "rewrite testdata/golden.txt from the current codecs")

const goldenSamples = 3

type goldenPacket struct {
	key string
	new func() any
}

func goldenPackets() []goldenPacket {
	var out []goldenPacket
	add := func(prefix string, id fmt.Stringer, n func() any) {
		out = append(out, goldenPacket{prefix + "/" + id.String(), n})
	}
	for id, c := range gameclient.ClientboundPackets {
		add("play-c", id, func() any { return c() })
	}
	for id, c := range configclient.ClientboundPackets {
		add("config-c", id, func() any { return c() })
	}
	for id, c := range loginclient.ClientboundPackets {
		add("login-c", id, func() any { return c() })
	}
	for id, c := range gameserver.ServerboundPackets {
		add("play-s", id, func() any { return c() })
	}
	for id, c := range configserver.ServerboundPackets {
		add("config-s", id, func() any { return c() })
	}
	for id, c := range loginserver.ServerboundPackets {
		add("login-s", id, func() any { return c() })
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

var _ = packetid.ClientboundLogin

// fill sets v to random but valid-looking data. Interface and func fields stay
// empty; a packet that needs them is skipped by the caller.
func fill(rng *rand.Rand, v reflect.Value, depth int) {
	switch v.Kind() {
	case reflect.Bool:
		v.SetBool(rng.IntN(2) == 0)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		bits := v.Type().Bits()
		n := rng.Int64N(1 << min(bits-1, 20))
		if rng.IntN(3) == 0 {
			n = -n
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		bits := v.Type().Bits()
		v.SetUint(rng.Uint64N(1 << min(bits, 20)))
	case reflect.Float32, reflect.Float64:
		v.SetFloat(float64(rng.IntN(2000)-1000) / 8)
	case reflect.String:
		const letters = "abcdefghijklmnopqrstuvwxyz:_/"
		b := make([]byte, rng.IntN(8))
		for i := range b {
			b[i] = letters[rng.IntN(len(letters))]
		}
		v.SetString(string(b))
	case reflect.Slice:
		if depth > 5 {
			return
		}
		n := rng.IntN(4)
		s := reflect.MakeSlice(v.Type(), n, n)
		for i := range n {
			fill(rng, s.Index(i), depth+1)
		}
		v.Set(s)
	case reflect.Array:
		for i := range v.Len() {
			fill(rng, v.Index(i), depth+1)
		}
	case reflect.Pointer:
		if depth > 5 {
			return
		}
		p := reflect.New(v.Type().Elem())
		fill(rng, p.Elem(), depth+1)
		v.Set(p)
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				fill(rng, v.Field(i), depth+1)
			}
		}
	}
}

func seedFor(key string, i int) *rand.Rand {
	var h uint64 = 14695981039346656037
	for _, b := range []byte(key) {
		h = (h ^ uint64(b)) * 1099511628211
	}
	return rand.New(rand.NewPCG(h, uint64(i)))
}

func TestGoldenUpdate(t *testing.T) {
	if !*updateGolden {
		t.Skip("run with -golden to rewrite testdata/golden.txt")
	}
	var sb strings.Builder
	for _, p := range goldenPackets() {
		for i := range goldenSamples {
			data, ok := oldRoundTrip(p, i)
			if !ok {
				continue
			}
			fmt.Fprintf(&sb, "%s %d %s\n", p.key, i, hex.EncodeToString(data))
		}
	}
	if err := os.WriteFile("testdata/golden.txt", []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// oldRoundTrip encodes a random value with the io codec and keeps it only if
// that codec reads it back to the same bytes.
func oldRoundTrip(p goldenPacket, i int) (data []byte, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	v := p.new()
	fill(seedFor(p.key, i), reflect.ValueOf(v).Elem(), 0)
	var buf bytes.Buffer
	if _, err := v.(io.WriterTo).WriteTo(&buf); err != nil {
		return nil, false
	}
	back := p.new()
	r := bytes.NewReader(buf.Bytes())
	if _, err := back.(io.ReaderFrom).ReadFrom(r); err != nil || r.Len() != 0 {
		return nil, false
	}
	var again bytes.Buffer
	if _, err := back.(io.WriterTo).WriteTo(&again); err != nil || !bytes.Equal(again.Bytes(), buf.Bytes()) {
		return nil, false
	}
	return buf.Bytes(), true
}

type goldenNamer string

func (n goldenNamer) String() string { return string(n) }

// TestGoldenCompat checks every golden sample against the generated codecs:
// same bytes out, same value back, exact Len, exact Skip, no panic on any
// truncation, and the io adapters agree.
func TestGoldenCompat(t *testing.T) {
	raw, err := os.ReadFile("testdata/golden.txt")
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]goldenPacket{}
	for _, p := range goldenPackets() {
		byKey[p.key] = p
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(raw), "\r", "")), "\n")
	native := 0
	for _, line := range lines {
		f := strings.Fields(line)
		if len(f) == 2 {
			f = append(f, "")
		}
		if len(f) != 3 {
			t.Fatalf("bad golden line %q", line)
		}
		p, ok := byKey[f[0]]
		if !ok {
			t.Errorf("%s: packet no longer registered", f[0])
			continue
		}
		want, err := hex.DecodeString(f[2])
		if err != nil {
			t.Fatal(err)
		}
		name := goldenNamer(f[0] + "#" + f[1])

		// io adapters, for every packet whether generated or hand written
		back := p.new()
		r := bytes.NewReader(append(append([]byte{}, want...), 0xAA))
		n, err := back.(io.ReaderFrom).ReadFrom(r)
		if rest := strings.Contains(f[0], "CustomPayload") || strings.Contains(f[0], "CustomQueryAnswer"); rest {
			// these read everything up to the end of the packet
			if err != nil {
				t.Errorf("%s: ReadFrom = %d, %v", name, n, err)
			}
			r = bytes.NewReader(want)
			back = p.new()
			n, err = back.(io.ReaderFrom).ReadFrom(r)
		}
		if err != nil || n != int64(len(want)) || (r.Len() != 1 && r.Len() != 0) {
			t.Errorf("%s: ReadFrom = %d, %v (%d bytes left, want 1)", name, n, err, r.Len())
			continue
		}
		var again bytes.Buffer
		if _, err := back.(io.WriterTo).WriteTo(&again); err != nil || !bytes.Equal(again.Bytes(), want) {
			t.Errorf("%s: WriteTo after ReadFrom = %x (%v), want %x", name, again.Bytes(), err, want)
		}

		dec, isNative := back.(wire.Decoder)
		enc, _ := back.(wire.Encoder)
		if !isNative || enc == nil {
			continue
		}
		native++
		v := p.new().(wire.Decoder)
		if err := wire.Unmarshal(name, want, v); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, err := wire.Marshal(v.(wire.Encoder))
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s: Encode = %x (%v), want %x", name, got, err, want)
		}
		if n := v.(wire.Encoder).Len(); n != len(want) {
			t.Errorf("%s: Len() = %d, want %d", name, n, len(want))
		}
		if s, ok := v.(interface{ Skip(*wire.Reader) }); ok {
			rd := wire.NewReader(want)
			s.Skip(rd)
			if rd.Err() != nil || rd.Len() != 0 {
				t.Errorf("%s: Skip stopped at %d/%d (%v)", name, rd.Offset(), len(want), rd.Err())
			}
		}
		for cut := range want {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%s: panic decoding %d of %d bytes: %v", name, cut, len(want), r)
					}
				}()
				_ = wire.Unmarshal(name, want[:cut], p.new().(wire.Decoder))
				_ = dec
			}()
		}
	}
	if native < len(lines)/2 {
		t.Errorf("only %d of %d samples ran on the generated codec", native, len(lines))
	}
}
