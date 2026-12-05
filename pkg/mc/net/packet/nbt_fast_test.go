package packet

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/KonjacBot/minego/v3/pkg/mc/nbt"
)

func TestNBTFieldReadRaw(t *testing.T) {
	data := benchSignNBT(t)
	tail := []byte{1, 2, 3}

	var want nbt.RawMessage
	slow := countingSource{r: bytes.NewReader(append(append([]byte(nil), data...), tail...))}
	slowN, err := NBT(&want).ReadFrom(&slow)
	if err != nil {
		t.Fatal(err)
	}

	var got nbt.RawMessage
	r := bytes.NewReader(append(append([]byte(nil), data...), tail...))
	n, err := NBT(&got).ReadFrom(r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != want.Type || !bytes.Equal(got.Data, want.Data) || n != slowN || n != int64(len(data)) {
		t.Fatalf("fast read: type %d/%d, %d/%d bytes, consumed %d/%d", got.Type, want.Type, len(got.Data), len(want.Data), n, slowN)
	}
	if rest, _ := io.ReadAll(r); !bytes.Equal(rest, tail) {
		t.Fatalf("rest = %v, want %v", rest, tail)
	}

	// 只有一個 TagEnd:不是錯誤,不改目標。
	empty := nbt.RawMessage{Type: nbt.TagByte, Data: []byte{1}}
	if n, err := NBT(&empty).ReadFrom(bytes.NewReader([]byte{nbt.TagEnd})); err != nil || n != 1 {
		t.Errorf("TagEnd: n=%d err=%v", n, err)
	}

	// 截斷是錯誤。
	if _, err := NBT(&got).ReadFrom(bytes.NewReader(data[:len(data)-3])); err == nil {
		t.Error("truncated NBT read without an error")
	}
	if _, err := NBT(&got).ReadFrom(bytes.NewReader(nil)); err == nil || errors.Is(err, nbt.ErrEND) {
		t.Errorf("empty input: err=%v", err)
	}
}

// countingSource 只提供 io.Reader,逼它走一般(慢)路徑。
type countingSource struct{ r io.Reader }

func (c *countingSource) Read(p []byte) (int, error) { return c.r.Read(p) }
