// Command states 讀 block_states.nbt 與 blocks.go、properties_enum.go,產生 states.go:
// 狀態編號 → 方塊種類與屬性值的查表。不用反射,執行時也不再解開 nbt。
//
// 用法(在 pkg/mc/level/block 下):go run ./generator/states
package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/KonjacBot/minego/v2/pkg/mc/nbt"
)

type rawState struct {
	Name       string
	Properties map[string]string
}

type field struct {
	Name string // Go 欄位名
	Tag  string // nbt 屬性名
	Type string // Boolean / Integer / 列舉型別名
}

type prop struct {
	field
	order  []uint8 // 位數 → 屬性值
	stride int
}

type kind struct {
	id       string
	typeName string
	first    int
	count    int
	props    []prop
}

func main() {
	log.SetFlags(0)
	states := loadStates()
	structs, ids := parseBlocks("blocks.go")
	enums := parseEnums("properties_enum.go")

	var kinds []*kind
	for i, s := range states {
		if n := len(kinds); n > 0 && kinds[n-1].id == s.Name {
			kinds[n-1].count++
			continue
		}
		typeName, ok := ids[s.Name]
		if !ok {
			log.Fatalf("blocks.go 沒有 %s", s.Name)
		}
		kinds = append(kinds, &kind{id: s.Name, typeName: typeName, first: i, count: 1})
	}
	seen := map[string]bool{}
	for _, k := range kinds {
		if seen[k.id] {
			log.Fatalf("%s 的狀態不連續", k.id)
		}
		seen[k.id] = true
		buildProps(k, structs[k.typeName], states[k.first:k.first+k.count], enums)
	}
	for id := range ids {
		if !seen[id] {
			log.Fatalf("%s 在 blocks.go 但 block_states.nbt 沒有", id)
		}
	}

	out := render(kinds, len(states))
	src, err := format.Source(out)
	if err != nil {
		os.WriteFile("states.go", out, 0o644)
		log.Fatal(err)
	}
	if err := os.WriteFile("states.go", src, 0o644); err != nil {
		log.Fatal(err)
	}
}

func loadStates() []rawState {
	data, err := os.ReadFile("block_states.nbt")
	if err != nil {
		log.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	var states []rawState
	if _, err := nbt.NewDecoder(z).Decode(&states); err != nil {
		log.Fatal(err)
	}
	return states
}

// parseBlocks 回傳 型別名 → 欄位表,與 方塊 id → 型別名。
func parseBlocks(path string) (map[string][]field, map[string]string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		log.Fatal(err)
	}
	structs := map[string][]field{}
	ids := map[string]string{}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			for _, sp := range d.Specs {
				ts, ok := sp.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				var fs []field
				for _, fl := range st.Fields.List {
					tag := reflect.StructTag(strings.Trim(fl.Tag.Value, "`")).Get("nbt")
					for _, n := range fl.Names {
						fs = append(fs, field{Name: n.Name, Tag: tag, Type: fl.Type.(*ast.Ident).Name})
					}
				}
				structs[ts.Name.Name] = fs
			}
		case *ast.FuncDecl:
			if d.Name.Name != "ID" || d.Recv == nil {
				continue
			}
			recv := d.Recv.List[0].Type.(*ast.Ident).Name
			lit := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BasicLit)
			id, _ := strconv.Unquote(lit.Value)
			ids[id] = recv
		}
	}
	return structs, ids
}

// parseEnums 回傳 列舉型別名 → 常數值對應的字串(properties_enum.go 的 strXxx 陣列)。
func parseEnums(path string) map[string][]string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		log.Fatal(err)
	}
	enums := map[string][]string{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, sp := range gd.Specs {
			vs := sp.(*ast.ValueSpec)
			name := vs.Names[0].Name
			if !strings.HasPrefix(name, "str") || len(vs.Values) != 1 {
				continue
			}
			cl, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			var vals []string
			for _, e := range cl.Elts {
				s, _ := strconv.Unquote(e.(*ast.BasicLit).Value)
				vals = append(vals, s)
			}
			enums[strings.TrimPrefix(name, "str")] = vals
		}
	}
	return enums
}

func valueOf(f field, s string, enums map[string][]string) uint8 {
	switch f.Type {
	case "Boolean":
		switch s {
		case "true":
			return 1
		case "false":
			return 0
		}
	case "Integer":
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n > 254 {
			log.Fatalf("屬性 %s 的值 %q 超出 0..254", f.Tag, s)
		}
		return uint8(n)
	default:
		for i, e := range enums[f.Type] {
			if e == s {
				return uint8(i)
			}
		}
	}
	log.Fatalf("屬性 %s(%s)不認得值 %q", f.Tag, f.Type, s)
	return 0
}

// buildProps 從這個方塊的狀態順序推出每個屬性的 stride 與值順序,再逐一驗證。
func buildProps(k *kind, fields []field, states []rawState, enums map[string][]string) {
	if len(fields) != len(states[0].Properties) {
		log.Fatalf("%s:struct 有 %d 個欄位,狀態有 %d 個屬性", k.id, len(fields), len(states[0].Properties))
	}
	vals := func(si int, f field) uint8 {
		s, ok := states[si].Properties[f.Tag]
		if !ok {
			log.Fatalf("%s 沒有屬性 %s", k.id, f.Tag)
		}
		return valueOf(f, s, enums)
	}
	for _, f := range fields {
		p := prop{field: f, stride: 1}
		first := vals(0, f)
		p.order = []uint8{first}
		for j := 1; j < len(states); j++ {
			if vals(j, f) != first {
				p.stride = j
				break
			}
		}
		if len(states) > 1 && p.stride > 1 || len(states) > 1 && vals(1, f) != first {
			for j := p.stride; j < len(states); j += p.stride {
				v := vals(j, f)
				if v == first {
					break
				}
				p.order = append(p.order, v)
			}
		}
		k.props = append(k.props, p)
	}
	// 驗證:位數 = (state / stride) % count,值 = order[位數]
	total := 1
	for _, p := range k.props {
		total *= len(p.order)
	}
	if total != len(states) {
		log.Fatalf("%s:屬性乘積 %d 不等於狀態數 %d", k.id, total, len(states))
	}
	for i := range states {
		for _, p := range k.props {
			if p.order[(i/p.stride)%len(p.order)] != vals(i, p.field) {
				log.Fatalf("%s 第 %d 個狀態的 %s 不合排列規則", k.id, i, p.Tag)
			}
		}
	}
}

func render(kinds []*kind, numStates int) []byte {
	var b bytes.Buffer
	w := func(f string, a ...any) { fmt.Fprintf(&b, f, a...) }

	maxProps := 0
	orderIDs := map[string]int{}
	var orders [][]uint8
	var propOrder, propStride []int
	kindPropStart := []int{0}
	for _, k := range kinds {
		if len(k.props) > maxProps {
			maxProps = len(k.props)
		}
		for _, p := range k.props {
			key := fmt.Sprint(p.order)
			id, ok := orderIDs[key]
			if !ok {
				id = len(orders)
				orderIDs[key] = id
				orders = append(orders, p.order)
			}
			propOrder = append(propOrder, id)
			propStride = append(propStride, p.stride)
		}
		kindPropStart = append(kindPropStart, len(propOrder))
	}

	w("// Code generated by generator/states/main.go; DO NOT EDIT.\n\npackage block\n\n")
	w("const (\n\tnumStates = %d\n\tnumKinds = %d\n\tmaxProps = %d\n)\n\n", numStates, len(kinds), maxProps)

	w("// kindFirst[k] 是方塊種類 k 的第一個狀態編號;最後一格是狀態總數。\nvar kindFirst = [numKinds + 1]uint32{")
	for _, k := range kinds {
		w("%d,", k.first)
	}
	w("%d}\n\n", numStates)

	w("// kindPropStart[k]..kindPropStart[k+1] 是種類 k 的屬性在 propOrder、propStride 裡的範圍,順序同 struct 欄位。\nvar kindPropStart = [numKinds + 1]uint16{")
	for _, n := range kindPropStart {
		w("%d,", n)
	}
	w("}\n\n")

	w("// propOrder 是屬性的值順序編號(orderValues 的索引);propStride 是狀態編號裡這個屬性每變一格要走幾個狀態。\nvar propOrder = [...]uint16{")
	for _, n := range propOrder {
		w("%d,", n)
	}
	w("}\n\nvar propStride = [...]uint16{")
	for _, n := range propStride {
		w("%d,", n)
	}
	w("}\n\n")

	w("// orderValues[o][位數] 是該位數代表的屬性值(Boolean 0/1、Integer 數值、列舉常數)。\nvar orderValues = [...][]uint8{")
	for _, o := range orders {
		w("{")
		for _, v := range o {
			w("%d,", v)
		}
		w("},")
	}
	w("}\n\n")

	w("// kindFlags 是每種方塊的固定旗標。\nvar kindFlags = [numKinds]StateFlags{")
	for i, k := range kinds {
		switch k.id {
		case "minecraft:air", "minecraft:cave_air", "minecraft:void_air":
			w("%d: FlagAir,", i)
		case "minecraft:water", "minecraft:lava":
			w("%d: FlagLiquid,", i)
		}
	}
	w("}\n\n")

	w("// kindWaterlogged[k] 是種類 k 的 waterlogged 屬性在 struct 裡的位置,沒有則 -1。\nvar kindWaterlogged = [numKinds]int8{")
	for _, k := range kinds {
		idx := -1
		for i, p := range k.props {
			if p.Tag == "waterlogged" {
				idx = i
			}
		}
		w("%d,", idx)
	}
	w("}\n\n")

	w("// kindNew 依屬性值組出該種類的 struct;沒有欄位的種類不配置記憶體。\nvar kindNew = [numKinds]func(v [maxProps]uint8) Block{\n")
	for _, k := range kinds {
		w("\tfunc(v [maxProps]uint8) Block { return %s{", k.typeName)
		for i, p := range k.props {
			w("%s: %s,", p.Name, fromU(p, i))
		}
		w("} },\n")
	}
	w("}\n\n")

	for i, k := range kinds {
		w("func (b %s) stateProps() (int, [maxProps]uint8) {\n", k.typeName)
		if len(k.props) == 0 {
			w("\treturn %d, [maxProps]uint8{}\n}\n\n", i)
			continue
		}
		w("\treturn %d, [maxProps]uint8{", i)
		for j, p := range k.props {
			if j > 0 {
				w(", ")
			}
			w("%s", toU(p))
		}
		w("}\n}\n\n")
	}
	return b.Bytes()
}

func fromU(p prop, i int) string {
	switch p.Type {
	case "Boolean":
		return fmt.Sprintf("Boolean(v[%d] != 0)", i)
	default:
		return fmt.Sprintf("%s(v[%d])", p.Type, i)
	}
}

func toU(p prop) string {
	switch p.Type {
	case "Boolean":
		return fmt.Sprintf("boolU8(bool(b.%s))", p.Name)
	case "Integer":
		return fmt.Sprintf("intU8(int(b.%s))", p.Name)
	default:
		return fmt.Sprintf("uint8(b.%s)", p.Name)
	}
}
