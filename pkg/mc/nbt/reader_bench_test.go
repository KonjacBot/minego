package nbt

import "testing"

// 頭顱方塊實體:profile.properties 是一串 {name,value},桌面端只要 textures 那一筆的 value。
func skullNBT(tb testing.TB) RawMessage {
	tb.Helper()
	w := NewWriter(nil, true)
	w.Compound("")
	w.String("id", "minecraft:skull")
	w.Int("x", 1)
	w.Int("y", 2)
	w.Int("z", 3)
	w.Compound("profile")
	w.String("name", "Steve")
	w.IntArray("id", []int32{1, 2, 3, 4})
	w.List("properties", TagCompound, 2)
	w.Compound("")
	w.String("name", "other")
	w.String("value", "zzzzzzzzzzzzzzzzzzzzzzzz")
	w.End()
	w.Compound("")
	w.String("name", "textures")
	w.String("value", "eyJ0ZXh0dXJlcyI6eyJTS0lOIjp7InVybCI6Imh0dHA6Ly90ZXh0dXJlcy5taW5lY3JhZnQubmV0L3RleHR1cmUvYWJjZGVmIn19fQ==")
	w.End()
	w.End()
	w.Compound("PublicBukkitValues")
	w.String("a:b", "c")
	w.End()
	w.End()
	if err := w.Err(); err != nil {
		tb.Fatal(err)
	}
	r, err := NewRootReader(w.Bytes(), true)
	if err != nil {
		tb.Fatal(err)
	}
	return r.Raw()
}

type skullReflect struct {
	Profile struct {
		Properties []struct {
			Name  string `nbt:"name"`
			Value string `nbt:"value"`
		} `nbt:"properties"`
	} `nbt:"profile"`
}

func skullTexture(m RawMessage) (value string) {
	r := m.Reader()
	for f := range r.Fields() {
		if !f.Is("profile") {
			continue
		}
		for g := range r.Fields() {
			if !g.Is("properties") {
				continue
			}
			for range r.Elems() {
				var name, v string
				for h := range r.Fields() {
					switch {
					case h.Is("name"):
						name = r.String()
					case h.Is("value"):
						v = r.String()
					}
				}
				if name == "textures" {
					value = v
				}
			}
		}
	}
	return value
}

func TestSkullTextureMatchesReflect(t *testing.T) {
	m := skullNBT(t)
	var viaReflect skullReflect
	if err := m.Unmarshal(&viaReflect); err != nil {
		t.Fatal(err)
	}
	want := viaReflect.Profile.Properties[1].Value
	if got := skullTexture(m); got != want || got == "" {
		t.Fatalf("Reader found %q, reflect found %q", got, want)
	}
}

// 從方塊實體取一個欄位:反射要把整個形狀 Unmarshal 進 struct,Reader 只走過去。
func BenchmarkLookupReflect(b *testing.B) {
	m := skullNBT(b)
	b.ReportAllocs()
	for b.Loop() {
		var v skullReflect
		if err := m.Unmarshal(&v); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLookupReader(b *testing.B) {
	m := skullNBT(b)
	b.ReportAllocs()
	for b.Loop() {
		if skullTexture(m) == "" {
			b.Fatal("not found")
		}
	}
}

func BenchmarkLookupGet(b *testing.B) {
	m := skullNBT(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, ok := m.GetString("id"); !ok {
			b.Fatal("not found")
		}
	}
}
