package packet

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/data/packetid"
	configclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/configuration/client"
	gameclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/game/client"
	loginclient "github.com/KonjacBot/minego/v2/pkg/protocol/packet/login/client"
)

func TestDecodeExactRejectsTrailingBytes(t *testing.T) {
	pkt := gameclient.ClientboundPackets[packetid.ClientboundSetTime]()
	var buf bytes.Buffer
	if _, err := pkt.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		data    []byte
		wantErr bool
	}{
		{"exact", buf.Bytes(), false},
		{"trailing", append(append([]byte{}, buf.Bytes()...), 0), true},
		{"truncated", buf.Bytes()[:buf.Len()-1], true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := DecodeExact(gameclient.ClientboundPackets[packetid.ClientboundSetTime](), tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("DecodeExact err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// 每個登記的 clientbound 封包:零值編碼後再解碼,必須剛好讀完。
// 這抓的是編碼與解碼不對稱(少讀或多讀欄位)。
// zeroValueInvalid 列出零值本身不是合法封包的種類(線上格式至少要有一筆)。
var zeroValueInvalid = map[string]string{
	"ClientboundSetEquipment": "equipment list needs at least one entry on the wire",
}

func TestClientboundZeroValueRoundTrip(t *testing.T) {
	type entry struct {
		state string
		name  string
		new   func() ClientboundPacket
	}
	var all []entry
	for id, c := range gameclient.ClientboundPackets {
		all = append(all, entry{"game", id.String(), func() ClientboundPacket { return c() }})
	}
	for id, c := range configclient.ClientboundPackets {
		all = append(all, entry{"config", id.String(), func() ClientboundPacket { return c() }})
	}
	for id, c := range loginclient.ClientboundPackets {
		all = append(all, entry{"login", id.String(), func() ClientboundPacket { return c() }})
	}
	for _, e := range all {
		t.Run(e.state+"/"+e.name, func(t *testing.T) {
			if reason, ok := zeroValueInvalid[e.name]; ok {
				t.Skip(reason)
			}
			var buf bytes.Buffer
			if err := encodeZero(e.new(), &buf); err != nil {
				t.Skipf("zero value does not encode: %v", err)
			}
			if err := DecodeExact(e.new(), buf.Bytes()); err != nil {
				t.Error(err)
			}
		})
	}
}

// encodeZero 編碼零值;有些封包的零值(例如 nil 區塊)編不出來,那不是這個測試要抓的。
func encodeZero(p ClientboundPacket, buf *bytes.Buffer) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("encoder panicked: %v", rec)
		}
	}()
	_, err = p.WriteTo(buf)
	return err
}
