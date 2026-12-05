package component

import (
	"bytes"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/wire"
	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

// Every registered component, alone in a slot: the native codec must write
// what the io codec wrote, Len must be exact, and Skip must stop exactly where
// Decode does without building the component.
func TestSlotComponentsWire(t *testing.T) {
	for _, entry := range componentTable {
		t.Run(entry.name, func(t *testing.T) {
			s := slot.Slot{Count: 3, ItemID: 7, AddComponent: map[int32]slot.Component{int32(entry.id): entry.new()}, RemoveComponent: []int32{1, 200}}

			var legacy bytes.Buffer
			if _, err := s.WriteTo(&legacy); err != nil {
				t.Skipf("zero value does not encode: %v", err)
			}
			got, err := wire.Marshal(s)
			if err != nil || !bytes.Equal(got, legacy.Bytes()) || s.Len() != len(got) {
				t.Fatalf("Encode = %x (%v), Len %d, want %x", got, err, s.Len(), legacy.Bytes())
			}

			var back slot.Slot
			if err := wire.Unmarshal(stringer(entry.name), got, &back); err != nil {
				t.Fatal(err)
			}
			again, err := wire.Marshal(back)
			if err != nil || !bytes.Equal(again, got) {
				t.Fatalf("round trip = %x (%v), want %x", again, err, got)
			}

			r := wire.NewReader(append(got, 0xEE))
			(*slot.Slot)(nil).Skip(r)
			if r.Err() != nil || r.Len() != 1 {
				t.Fatalf("Skip stopped with %d left (err %v), want 1", r.Len(), r.Err())
			}
		})
	}
}

type stringer string

func (s stringer) String() string { return string(s) }
