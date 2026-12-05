package client

import (
	"fmt"

	"github.com/KonjacBot/minego/v3/pkg/mc/data/packetid"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet"
)

// ConnectionStateChangeEvent is emitted when the connection moves between
// login, configuration and play.
type ConnectionStateChangeEvent struct {
	From packet.State
	To   packet.State
}

// PacketDecodeError is emitted when a play packet could not be decoded and was
// dropped. The connection stays up; the packet is not delivered to handlers.
// Typical causes are a data component or field this version does not know.
type PacketDecodeError struct {
	Packet packetid.ClientboundPacketID
	Err    error
	// At is the byte offset where decoding stopped and Len the packet's size.
	At, Len int
	// Dump is the temp file holding the packet's bytes. It is only set the first
	// time a packet type fails, to keep the temp directory from filling up.
	Dump string
}

// TrailingBytesError means a packet decoded without error but did not consume
// all of its bytes, so the decoder is missing a field. With
// bot.ClientOptions.StrictDecode it drops the packet like any decode error;
// otherwise the packet is delivered and the problem is only logged.
type TrailingBytesError struct {
	Packet      packetid.ClientboundPacketID
	Left, Total int
}

func (e *TrailingBytesError) Error() string {
	return fmt.Sprintf("packet %v decoded but %d of %d bytes were left unread", e.Packet, e.Left, e.Total)
}
