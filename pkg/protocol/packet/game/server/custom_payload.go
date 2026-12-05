package server

import (
	"io"

	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/mc/wire"
)

// maxPayload is the protocol's cap on a serverbound plugin message.
const maxPayload = 32767

type CustomPayload struct {
	Channel string
	Data    []byte
}

func (*CustomPayload) PacketID() packetid.ServerboundPacketID {
	return packetid.ServerboundCustomPayload
}

func init() {
	registerPacket(packetid.ServerboundCustomPayload, func() ServerboundPacket {
		return &CustomPayload{}
	})
}

// Decode reads the channel and takes the rest of the packet as the payload.
func (p *CustomPayload) Decode(r *wire.Reader) {
	p.Channel = r.Str()
	if r.Err() == nil && r.Len() > maxPayload {
		r.Failf("plugin message of %d bytes exceeds %d", r.Len(), maxPayload)
		return
	}
	p.Data = r.Rest()
}

// Encode writes the channel and the payload.
func (p CustomPayload) Encode(w *wire.Writer) {
	w.String(p.Channel)
	w.Raw(p.Data)
}

// Len is the encoded size.
func (p CustomPayload) Len() int { return wire.StringLen(p.Channel) + len(p.Data) }

// Skip advances over the rest of the packet.
func (*CustomPayload) Skip(r *wire.Reader) {
	r.SkipString()
	r.Skip(r.Len())
}

func (p CustomPayload) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, p) }

func (p *CustomPayload) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, p) }
