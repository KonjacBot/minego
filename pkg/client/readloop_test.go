package client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/KonjacBot/minego/v3/pkg/bot"

	mcnet "github.com/KonjacBot/minego/v3/pkg/mc/net"
	pk "github.com/KonjacBot/minego/v3/pkg/mc/net/packet"

	"github.com/KonjacBot/minego/v3/pkg/game/player"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet"
	"github.com/KonjacBot/minego/v3/pkg/protocol/packet/game/client"
)

const replayThreshold = 256

// replayConn plays back a recorded server stream and discards writes.
type replayConn struct {
	net.Conn
	r *bytes.Reader
}

func (c *replayConn) Read(p []byte) (int, error)       { return c.r.Read(p) }
func (c *replayConn) Write(p []byte) (int, error)      { return len(p), nil }
func (c *replayConn) Close() error                     { return nil }
func (c *replayConn) SetDeadline(time.Time) error      { return nil }
func (c *replayConn) SetReadDeadline(time.Time) error  { return nil }
func (c *replayConn) SetWriteDeadline(time.Time) error { return nil }

// busyServerTick is one tick of play traffic around a few moving mobs: mostly
// entity movement, plus sounds, time and a chat line.
func busyServerTick(tick int) []client.ClientboundPacket {
	var out []client.ClientboundPacket
	for e := range int32(10) {
		out = append(out, &client.UpdateEntityPosition{EntityID: e, DeltaX: int16(tick), DeltaZ: 64})
	}
	for e := range int32(4) {
		out = append(out,
			&client.UpdateEntityRotation{EntityID: e},
			&client.SetHeadRotation{EntityID: e},
		)
	}
	out = append(out,
		&client.SetEntityVelocity{EntityID: 1},
		&client.SetEntityVelocity{EntityID: 2},
		&client.SoundEffect{SoundCategory: 1, Volume: 1, Pitch: 1},
		&client.SoundEffect{SoundCategory: 2, Volume: 1, Pitch: 1},
		&client.SetTime{GameTime: int64(tick)},
	)
	return out
}

func replayStream(tb testing.TB, ticks int) (stream []byte, packets int) {
	tb.Helper()
	var buf bytes.Buffer
	for tick := range ticks {
		for _, p := range busyServerTick(tick) {
			raw := pk.Marshal(p.PacketID(), p.(pk.FieldEncoder))
			if err := raw.Pack(&buf, replayThreshold); err != nil {
				tb.Fatal(err)
			}
			packets++
		}
	}
	return buf.Bytes(), packets
}

// playOnce runs HandleGame over stream until the stream ends.
func playOnce(tb testing.TB, c *Client, stream []byte) {
	tb.Helper()
	conn := mcnet.WrapConn(&replayConn{r: bytes.NewReader(stream)})
	conn.SetThreshold(replayThreshold)
	c.connMu.Lock()
	c.conn = conn
	c.connMu.Unlock()
	c.setConnectionState(packet.StatePlay)
	if err := c.HandleGame(context.Background()); !errors.Is(err, io.EOF) {
		tb.Fatalf("HandleGame = %v, want EOF at the end of the stream", err)
	}
}

func BenchmarkHandleGame(b *testing.B) {
	stream, packets := replayStream(b, 40)
	b.ReportAllocs()
	b.SetBytes(int64(len(stream)))
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		c := NewClient(nil)
		b.StartTimer()
		playOnce(b, c, stream)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*packets), "ns/packet")
}

// TestReconnectDoesNotLeak plays many sessions on one client, each with a
// user subscription scoped to the session, and checks that goroutines and
// subscriptions return to where they started.
func TestReconnectDoesNotLeak(t *testing.T) {
	defer goleak.VerifyNone(t)

	stream, _ := replayStream(t, 5)
	c := NewClient(nil)
	c.strictDecode = true
	c.On(func(_ context.Context, e PacketDecodeError) { t.Errorf("packet %v: %v", e.Packet, e.Err) })
	baseline := c.Bus().Subscribers()

	for range 100 {
		session, end := context.WithCancel(context.Background())
		moves := 0
		c.OnCtx(session, func(context.Context, *client.UpdateEntityPosition) { moves++ })
		c.OnCtx(session, func(context.Context, player.MessageEvent) {})
		playOnce(t, c, stream)
		if moves != 50 {
			t.Fatalf("saw %d entity moves, want 50", moves)
		}
		end()
		if err := c.Close(context.Background()); err != nil {
			t.Fatal(err)
		}
	}

	deadline := time.Now().Add(time.Second)
	for c.Bus().Subscribers() != baseline && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := c.Bus().Subscribers(); got != baseline {
		t.Fatalf("subscribers = %d after 100 sessions, want %d", got, baseline)
	}
}

// TestUnsubscribedPacketsAreNotDecoded sends a packet whose payload is not a
// valid SoundEffect. Nobody subscribes to SoundEffect, so it must be skipped,
// not decoded.
func TestUnsubscribedPacketsAreNotDecoded(t *testing.T) {
	var buf bytes.Buffer
	garbage := pk.Packet{ID: int32((&client.SoundEffect{}).PacketID()), Data: []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}}
	if err := garbage.Pack(&buf, replayThreshold); err != nil {
		t.Fatal(err)
	}
	c := NewClient(nil)
	c.On(func(ctx context.Context, e PacketDecodeError) { t.Errorf("unexpected decode error: %v", e.Err) })
	playOnce(t, c, buf.Bytes())
}

func packBytes(tb testing.TB, id int32, data []byte) []byte {
	tb.Helper()
	var buf bytes.Buffer
	p := pk.Packet{ID: id, Data: data}
	if err := p.Pack(&buf, replayThreshold); err != nil {
		tb.Fatal(err)
	}
	return buf.Bytes()
}

// TestUndecodablePacketIsDroppedNotFatal: a packet that cannot be decoded is
// dropped with its name in the event, and the packets after it still arrive.
func TestUndecodablePacketIsDroppedNotFatal(t *testing.T) {
	soundID := int32((&client.SoundEffect{}).PacketID())
	var stream []byte
	stream = append(stream, packBytes(t, soundID, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff})...)
	good := pk.Marshal((&client.SetTime{GameTime: 7}).PacketID(), &client.SetTime{GameTime: 7})
	stream = append(stream, packBytes(t, good.ID, good.Data)...)

	c := NewClient(nil)
	var drops []PacketDecodeError
	var times int
	c.On(func(context.Context, *client.SoundEffect) {})
	c.On(func(context.Context, *client.SetTime) { times++ })
	c.On(func(ctx context.Context, e PacketDecodeError) { drops = append(drops, e) })
	playOnce(t, c, stream)

	if len(drops) != 1 {
		t.Fatalf("got %d decode errors, want 1", len(drops))
	}
	if drops[0].Packet != (&client.SoundEffect{}).PacketID() || drops[0].Err == nil {
		t.Errorf("decode error = %+v, want the SoundEffect packet with an error", drops[0])
	}
	if drops[0].Dump != "" {
		_ = os.Remove(drops[0].Dump)
	}
	if times != 1 {
		t.Errorf("SetTime after the bad packet delivered %d times, want 1", times)
	}
}

// TestTrailingBytes: a decoder that does not read the whole packet is logged
// and the packet delivered; with StrictDecode it is dropped like a decode error.
func TestTrailingBytes(t *testing.T) {
	tests := []struct {
		name        string
		strict      bool
		wantDropped bool
	}{
		{"lenient delivers", false, false},
		{"strict drops", true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := pk.Marshal((&client.SetTime{}).PacketID(), &client.SetTime{GameTime: 7})
			stream := packBytes(t, raw.ID, append(raw.Data, 0x01, 0x02))

			c := NewClient(&bot.ClientOptions{StrictDecode: tt.strict})
			var got *TrailingBytesError
			delivered := 0
			c.On(func(context.Context, *client.SetTime) { delivered++ })
			c.On(func(ctx context.Context, e PacketDecodeError) { _ = errors.As(e.Err, &got) })
			playOnce(t, c, stream)

			if tt.wantDropped {
				if got == nil || got.Left != 2 || delivered != 0 {
					t.Errorf("trailing = %v, delivered = %d; want 2 bytes left and no delivery", got, delivered)
				}
				return
			}
			if got != nil || delivered != 1 {
				t.Errorf("trailing = %v, delivered = %d; want delivery without an error event", got, delivered)
			}
		})
	}
}
