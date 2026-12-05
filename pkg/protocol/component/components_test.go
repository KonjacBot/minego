package component

import (
	"testing"

	"github.com/KonjacBot/minego/v2/pkg/protocol/slot"
)

func TestComponentTable(t *testing.T) {
	seenName := map[string]bool{}
	seenID := map[int]bool{}
	for _, e := range componentTable {
		if seenID[e.id] {
			t.Errorf("編號 %d 重複", e.id)
		}
		if seenName[e.name] {
			t.Errorf("名稱 %s 重複", e.name)
		}
		seenID[e.id], seenName[e.name] = true, true

		c := slot.ComponentFromID(e.id)
		if c == nil || c.ID() != e.name {
			t.Errorf("ComponentFromID(%d) = %v, want %s", e.id, c, e.name)
		}
		if got, ok := slot.ComponentID(e.name); !ok || got != e.id {
			t.Errorf("ComponentID(%s) = %d,%v, want %d", e.name, got, ok, e.id)
		}
	}
}

// 這幾個編號是 26.2 伺服器實際用的;表被改壞時最先壞在這裡。
func TestComponentTableKnownIDs(t *testing.T) {
	tests := []struct {
		id   int
		name string
	}{
		{0, "minecraft:custom_data"},
		{1, "minecraft:max_stack_size"},
		{6, "minecraft:custom_name"},
	}
	for _, tt := range tests {
		if c := slot.ComponentFromID(tt.id); c == nil || c.ID() != tt.name {
			t.Errorf("編號 %d = %v, want %s", tt.id, c, tt.name)
		}
	}
}

// 表以外沒有元件:編號表之外的編號必須是未知,而不是猜一個。
func TestUnknownComponentID(t *testing.T) {
	for _, id := range []int{-1, len(componentTable) + 1000} {
		if c := slot.ComponentFromID(id); c != nil {
			t.Errorf("ComponentFromID(%d) = %v, want nil", id, c)
		}
	}
}
