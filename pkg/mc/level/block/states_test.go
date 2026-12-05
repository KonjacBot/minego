package block

import (
	"bytes"
	"compress/gzip"
	"os"
	"strings"
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

// 用 nbt 反射解碼(舊的建表方式)當對照,確認查表與它逐狀態一致。
func TestStatesMatchNBT(t *testing.T) {
	data, err := os.ReadFile("block_states.nbt")
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var states []State
	if _, err := nbt.NewDecoder(z).Decode(&states); err != nil {
		t.Fatal(err)
	}
	if len(states) != len(StateList) {
		t.Fatalf("狀態數 %d,表 %d", len(states), len(StateList))
	}
	for i := range states {
		want, err := states[i].Block()
		if err != nil {
			t.Fatal(err)
		}
		if StateList[i] != want {
			t.Fatalf("state %d: 表 %#v,nbt %#v", i, StateList[i], want)
		}
		got, ok := StateOf(want)
		if !ok || got != StateID(i) {
			t.Fatalf("state %d (%#v): StateOf = %d, %v", i, want, got, ok)
		}
		air := strings.HasSuffix(states[i].Name, "air")
		if IsAir(StateID(i)) != air {
			t.Fatalf("state %d (%s): IsAir = %v", i, states[i].Name, !air)
		}
		if IsAirBlock(want) != air {
			t.Fatalf("state %d (%s): IsAirBlock 不一致", i, states[i].Name)
		}
	}
}

func TestStateOfRejects(t *testing.T) {
	tests := []struct {
		name string
		b    Block
		ok   bool
	}{
		{"nil", nil, false},
		{"合法", OakLog{Axis: Z}, true},
		{"列舉超出範圍", OakLog{Axis: Axis(9)}, false},
		{"Integer 超出範圍", Water{Level: 16}, false},
		{"Integer 負數", Water{Level: -1}, false},
		{"Integer 溢位位元組", Water{Level: 256}, false},
	}
	for _, tt := range tests {
		if _, ok := StateOf(tt.b); ok != tt.ok {
			t.Errorf("%s: ok = %v", tt.name, ok)
		}
	}
	if id, ok := StateOf(Stone{}); !ok || id != 1 {
		t.Errorf("Stone = %d, %v", id, ok)
	}
}

func TestFlags(t *testing.T) {
	water := StateOfOrZero(Water{Level: 0})
	if Flags(water)&FlagLiquid == 0 {
		t.Error("water 應有 FlagLiquid")
	}
	for s, b := range StateList {
		_, isLiquid := b.(Water)
		_, isLava := b.(Lava)
		if (Flags(StateID(s))&FlagLiquid != 0) != (isLiquid || isLava) {
			t.Fatalf("state %d 的 FlagLiquid 不對", s)
		}
	}
	if Flags(-1) != 0 || Flags(StateID(numStates)) != 0 || KindOf(-1) != -1 {
		t.Error("超出範圍應回傳 0 / -1")
	}
	if _, ok := BlockOf(StateID(numStates)); ok {
		t.Error("BlockOf 超出範圍應為 false")
	}
}
