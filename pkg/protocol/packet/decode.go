package packet

import (
	"bytes"
	"fmt"
)

// DecodeExact 解碼 data 成 pkt,而且封包必須剛好讀完:沒讀完代表解碼器少讀了欄位,
// 後面的內容會被默默丟掉。給測試與檢查用;連線的讀迴圈有自己的版本(為了重用 reader)。
func DecodeExact(pkt ClientboundPacket, data []byte) error {
	r := bytes.NewReader(data)
	if _, err := pkt.ReadFrom(r); err != nil {
		return fmt.Errorf("decode %v at byte %d/%d: %w", pkt.PacketID(), len(data)-r.Len(), len(data), err)
	}
	if r.Len() > 0 {
		return fmt.Errorf("decode %v: %d of %d bytes left unread", pkt.PacketID(), r.Len(), len(data))
	}
	return nil
}
