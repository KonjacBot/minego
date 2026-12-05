// Command codecgen writes the wire codecs of the protocol types.
//
// For every struct marked with a "codec:gen" comment it generates, in the
// package's codecs.go:
//
//	Decode(r *wire.Reader)   reads the value; errors stay in r
//	Encode(w *wire.Writer)   writes it
//	Len() int                exact encoded size, so a packet is allocated once
//	Skip(r *wire.Reader)     advances over a value without building it, for
//	                         code that only needs to know where a field ends
//
// plus ReadFrom and WriteTo adapters so callers still on io.Reader/io.Writer
// keep working. Field wire types come from the Go type and the mc struct tag
// ("VarInt", "Identifier", ...); a comment line //opt:optional:Flag,
// //opt:enum:Field:value or //opt:id:Field above a field makes it conditional.
// Types that only have the io based ReadFrom/WriteTo are called through the
// Legacy bridge until they get a native codec.
//
// Usage, from the module root:
//
//	go run ./tools/codecgen
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

const (
	wirePath   = "/pkg/mc/wire"
	packetPath = "/pkg/mc/net/packet"
)

var defaultDirs = []string{
	"pkg/protocol",
	"pkg/protocol/slot",
	"pkg/protocol/metadata",
	"pkg/protocol/particle",
	"pkg/protocol/component",
	"pkg/protocol/packet/login/client",
	"pkg/protocol/packet/login/server",
	"pkg/protocol/packet/configuration/client",
	"pkg/protocol/packet/configuration/server",
	"pkg/protocol/packet/game/client",
	"pkg/protocol/packet/game/server",
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "codecgen:", err)
		os.Exit(1)
	}
}

type pkgSrc struct {
	dir   string
	path  string
	files []*ast.File
	names []string
}

func run(dirs []string) error {
	if len(dirs) == 0 {
		dirs = defaultDirs
	}
	mod, err := modulePath()
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	g := &gen{mod: mod, fset: fset, marked: map[string]bool{}, imp: importer.ForCompiler(fset, "source", nil)}
	var pkgs []*pkgSrc
	for _, dir := range dirs {
		p, err := g.parseDir(dir)
		if err != nil {
			return err
		}
		pkgs = append(pkgs, p)
	}
	for _, p := range pkgs {
		if err := g.generate(p); err != nil {
			return fmt.Errorf("%s: %w", p.dir, err)
		}
	}
	return nil
}

func modulePath() (string, error) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		return "", fmt.Errorf("run from the module root: %w", err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if m, ok := strings.CutPrefix(strings.TrimSpace(l), "module "); ok {
			return strings.TrimSpace(m), nil
		}
	}
	return "", fmt.Errorf("go.mod has no module line")
}

type gen struct {
	mod    string
	fset   *token.FileSet
	imp    types.Importer
	marked map[string]bool // "importpath.Name" of every codec:gen struct

	// per generated file
	cur     *types.Package
	imports map[string]string // path -> name
	taken   map[string]bool
	tmp     int
}

func hasMarker(groups ...*ast.CommentGroup) bool {
	for _, g := range groups {
		if g == nil {
			continue
		}
		for _, c := range g.List {
			if strings.Contains(c.Text, "codec:gen") {
				return true
			}
		}
	}
	return false
}

func (g *gen) parseDir(dir string) (*pkgSrc, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	p := &pkgSrc{dir: dir, path: g.mod + "/" + filepath.ToSlash(dir)}
	for _, e := range ents {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(g.fset, filepath.Join(dir, n), nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		p.files = append(p.files, f)
		p.names = append(p.names, n)
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				ts := s.(*ast.TypeSpec)
				if _, ok := ts.Type.(*ast.StructType); ok && hasMarker(gd.Doc, ts.Doc) {
					g.marked[p.path+"."+ts.Name.Name] = true
				}
			}
		}
	}
	return p, nil
}

// ---- code fragments ----

// codec describes how one wire value is read, written, measured and skipped.
// Each function takes the Go expression of the (addressable) value and returns
// statements.
type codec struct {
	dec, enc, ln, skip func(x string) []string
	// fixed is the encoded size when constant, else -1. min is the least size.
	fixed, min int
}

func (g *gen) generate(p *pkgSrc) error {
	// Type-check with every file, including the codecs.go being replaced; type
	// errors are tolerated since only declarations are needed.
	conf := types.Config{Importer: g.imp, Error: func(error) {}, FakeImportC: true}
	pkg, _ := conf.Check(p.path, g.fset, p.files, nil)
	g.cur = pkg
	g.imports = map[string]string{}
	g.taken = map[string]bool{}
	g.tmp = 0
	g.use(g.mod+wirePath, "wire")
	g.use("io", "io")

	var body bytes.Buffer
	count := 0
	for fi, f := range p.files {
		if p.names[fi] == "codecs.go" {
			continue
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, s := range gd.Specs {
				ts := s.(*ast.TypeSpec)
				st, ok := ts.Type.(*ast.StructType)
				if !ok || !hasMarker(gd.Doc, ts.Doc) {
					continue
				}
				obj := pkg.Scope().Lookup(ts.Name.Name)
				if obj == nil {
					return fmt.Errorf("type %s not found", ts.Name.Name)
				}
				gst, ok := obj.Type().Underlying().(*types.Struct)
				if !ok {
					return fmt.Errorf("%s is not a struct", ts.Name.Name)
				}
				if err := g.structCodec(&body, ts.Name.Name, st, gst); err != nil {
					return fmt.Errorf("%s: %w", ts.Name.Name, err)
				}
				count++
			}
		}
	}

	var out bytes.Buffer
	out.WriteString("// Code generated by tools/codecgen; DO NOT EDIT.\n\npackage " + pkg.Name() + "\n\nimport (\n")
	var paths []string
	for ip, name := range g.imports {
		// types are registered while they are looked at, not only when the
		// generated text mentions them.
		if bytes.Contains(body.Bytes(), []byte(name+".")) {
			paths = append(paths, ip)
		}
	}
	sort.Strings(paths)
	for _, ip := range paths {
		name := g.imports[ip]
		if name == path.Base(ip) {
			fmt.Fprintf(&out, "\t%q\n", ip)
		} else {
			fmt.Fprintf(&out, "\t%s %q\n", name, ip)
		}
	}
	out.WriteString(")\n\n")
	out.Write(body.Bytes())
	src, err := format.Source(out.Bytes())
	if err != nil {
		os.WriteFile(filepath.Join(p.dir, "codecs.go.broken"), out.Bytes(), 0o644)
		return fmt.Errorf("format: %w (see codecs.go.broken)", err)
	}
	fmt.Printf("%s: %d types\n", p.dir, count)
	return os.WriteFile(filepath.Join(p.dir, "codecs.go"), src, 0o644)
}

// use registers an import and returns the name to refer to it by.
func (g *gen) use(importPath, name string) string {
	if n, ok := g.imports[importPath]; ok {
		return n
	}
	n := name
	for i := 2; g.taken[n]; i++ {
		n = name + strconv.Itoa(i)
	}
	g.taken[n] = true
	g.imports[importPath] = n
	return n
}

func (g *gen) typeStr(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string {
		if p == g.cur {
			return ""
		}
		return g.use(p.Path(), p.Name())
	})
}

func (g *gen) fresh(prefix string) string {
	g.tmp++
	return prefix + strconv.Itoa(g.tmp)
}

// ---- structs ----

type fieldInfo struct {
	name string
	typ  types.Type
	tag  reflect.StructTag
	opts []string // directive lines without the //opt: prefix
}

func (g *gen) structCodec(buf *bytes.Buffer, name string, st *ast.StructType, gst *types.Struct) error {
	var fields []fieldInfo
	k := 0
	for _, f := range st.Fields.List {
		var opts []string
		if f.Doc != nil {
			for _, c := range f.Doc.List {
				if o, ok := strings.CutPrefix(c.Text, "//opt:"); ok {
					opts = append(opts, strings.TrimSpace(o))
				}
			}
		}
		if len(f.Names) == 0 {
			return fmt.Errorf("embedded field not supported")
		}
		for _, n := range f.Names {
			fv := gst.Field(k)
			tag := reflect.StructTag(gst.Tag(k))
			k++
			if !n.IsExported() {
				continue
			}
			fields = append(fields, fieldInfo{name: n.Name, typ: fv.Type(), tag: tag, opts: opts})
		}
	}

	// Fields whose value a later directive reads; Skip has to keep them.
	condVars := map[string]bool{}
	for _, f := range fields {
		for _, o := range f.opts {
			parts := strings.Split(o, ":")
			if len(parts) >= 2 {
				condVars[parts[1]] = true
			}
		}
	}

	type built struct {
		dec, enc, ln, skip []string
		fixed              int // constant part of Len outside conditions
	}
	var b built
	for _, f := range fields {
		ft := f.typ
		pt, isPtr := types.Unalias(f.typ).(*types.Pointer)
		if isPtr {
			ft = pt.Elem()
		}
		cd, err := g.codec(ft, f.tag.Get("mc"), f.tag.Get("size"))
		if err != nil {
			return fmt.Errorf("field %s: %w", f.name, err)
		}
		x := "c." + f.name
		var cond string // condition in terms of c.
		var skipCond string
		ptr := false
		for _, o := range f.opts {
			c, sc, isID, err := condition(o)
			if err != nil {
				return fmt.Errorf("field %s: %w", f.name, err)
			}
			_ = isID
			cond, skipCond = c, sc
		}
		if isPtr {
			if cond == "" {
				return fmt.Errorf("field %s: pointer needs an //opt: condition", f.name)
			}
			ptr = true
			elem := g.typeStr(pt.Elem())
			p := g.fresh("p")
			b.dec = append(b.dec, "if "+cond+" {", x+" = new("+elem+")")
			b.dec = append(b.dec, cd.dec("(*"+x+")")...)
			b.dec = append(b.dec, "}")
			b.enc = append(b.enc, "if "+cond+" {", p+" := "+x, "if "+p+" == nil {", p+" = new("+elem+")", "}")
			b.enc = append(b.enc, cd.enc("(*"+p+")")...)
			b.enc = append(b.enc, "}")
			b.ln = append(b.ln, "if "+cond+" {", p+" := "+x, "if "+p+" == nil {", p+" = new("+elem+")", "}")
			b.ln = append(b.ln, cd.ln("(*"+p+")")...)
			b.ln = append(b.ln, "}")
		}
		if !ptr {
			if cond != "" {
				b.dec = append(b.dec, "if "+cond+" {")
				b.dec = append(b.dec, cd.dec(x)...)
				b.dec = append(b.dec, "}")
				b.enc = append(b.enc, "if "+cond+" {")
				b.enc = append(b.enc, cd.enc(x)...)
				b.enc = append(b.enc, "}")
				b.ln = append(b.ln, "if "+cond+" {")
				b.ln = append(b.ln, cd.ln(x)...)
				b.ln = append(b.ln, "}")
			} else {
				b.dec = append(b.dec, cd.dec(x)...)
				b.enc = append(b.enc, cd.enc(x)...)
				if cd.fixed >= 0 {
					b.fixed += cd.fixed
				} else {
					b.ln = append(b.ln, cd.ln(x)...)
				}
			}
		}
		// skip
		switch {
		case cond != "" && condVars[f.name] && !isPtr:
			v := "v_" + f.name
			b.skip = append(b.skip, "var "+v+" "+g.typeStr(f.typ), "if "+skipCond+" {")
			b.skip = append(b.skip, cd.dec(v)...)
			b.skip = append(b.skip, "}")
		case cond != "":
			b.skip = append(b.skip, "if "+skipCond+" {")
			b.skip = append(b.skip, cd.skip("")...)
			b.skip = append(b.skip, "}")
		case condVars[f.name]:
			v := "v_" + f.name
			b.skip = append(b.skip, "var "+v+" "+g.typeStr(f.typ))
			b.skip = append(b.skip, cd.dec(v)...)
		default:
			b.skip = append(b.skip, cd.skip("")...)
		}
	}

	w := func(format string, args ...any) { fmt.Fprintf(buf, format, args...) }
	lines := func(ls []string) {
		for _, l := range ls {
			w("%s\n", l)
		}
	}
	w("// Decode reads %s from r.\nfunc (c *%s) Decode(r *wire.Reader) {\n", name, name)
	lines(b.dec)
	w("}\n\n")
	w("// Encode writes %s to w.\nfunc (c %s) Encode(w *wire.Writer) {\n", name, name)
	lines(b.enc)
	w("}\n\n")
	w("// Len is the encoded size of %s.\nfunc (c %s) Len() int {\n", name, name)
	if len(b.ln) == 0 {
		w("return %d\n", b.fixed)
	} else {
		w("n := %d\n", b.fixed)
		lines(b.ln)
		w("return n\n")
	}
	w("}\n\n")
	w("// Skip advances r over one %s without building it.\nfunc (*%s) Skip(r *wire.Reader) {\n", name, name)
	lines(b.skip)
	w("}\n\n")
	w("// ReadFrom decodes c from an io.Reader; see Decode.\nfunc (c *%s) ReadFrom(r io.Reader) (int64, error) { return wire.ReadFrom(r, c) }\n\n", name)
	w("// WriteTo encodes c to an io.Writer; see Encode.\nfunc (c %s) WriteTo(w io.Writer) (int64, error) { return wire.WriteTo(w, c) }\n\n", name)
	return nil
}

// condition turns an //opt: directive into Go conditions over c. (decode,
// encode, len) and over the locals Skip keeps (skip).
func condition(o string) (cond, skipCond string, isID bool, err error) {
	parts := strings.Split(o, ":")
	switch {
	case parts[0] == "optional" && len(parts) == 2:
		return "c." + parts[1], "v_" + parts[1], false, nil
	case parts[0] == "id" && len(parts) == 2:
		return "c." + parts[1] + " == 0", "v_" + parts[1] + " == 0", true, nil
	case parts[0] == "enum" && len(parts) == 3:
		switch parts[2] {
		case "true":
			return "c." + parts[1], "v_" + parts[1], false, nil
		case "false":
			return "!c." + parts[1], "!v_" + parts[1], false, nil
		}
		return "c." + parts[1] + " == " + parts[2], "v_" + parts[1] + " == " + parts[2], false, nil
	}
	return "", "", false, fmt.Errorf("bad directive //opt:%s", o)
}

// ---- types ----

func (g *gen) pkgIs(p *types.Package, suffix string) bool {
	return p != nil && p.Path() == g.mod+suffix
}

func single(f func(x string) string) func(x string) []string {
	return func(x string) []string { return []string{f(x)} }
}

// scalar builds the codec of a fixed or varint style value whose canonical Go
// type is canon; t is the declared type, converted from and to canon when they
// differ.
func (g *gen) scalar(t types.Type, canon, read, write string, size int, lenFn string) *codec {
	ts := g.typeStr(t)
	same := ts == canon
	cv := func(x string) string {
		if same {
			return x
		}
		return canon + "(" + x + ")"
	}
	if read == "String" {
		read = "Str"
	}
	rd := "r." + read + "()"
	if !same {
		rd = ts + "(" + rd + ")"
	}
	c := &codec{
		dec:   single(func(x string) string { return x + " = " + rd }),
		enc:   single(func(x string) string { return "w." + write + "(" + cv(x) + ")" }),
		fixed: size,
		min:   max(size, 1),
	}
	if size >= 0 {
		c.ln = single(func(x string) string { return "n += " + strconv.Itoa(size) })
		c.skip = single(func(x string) string { return "r.Skip(" + strconv.Itoa(size) + ")" })
	} else {
		c.ln = single(func(x string) string { return "n += " + lenFn + "(" + cv(x) + ")" })
		skip := "r.SkipVarInt()"
		switch read {
		case "VarLong":
			skip = "r.SkipVarLong()"
		case "Str":
			skip = "r.SkipString()"
		}
		c.skip = func(string) []string { return []string{skip} }
	}
	return c
}

var basicScalars = map[types.BasicKind]struct {
	canon, name string
	size        int
}{
	types.Bool:    {"bool", "Bool", 1},
	types.Int8:    {"int8", "Int8", 1},
	types.Uint8:   {"uint8", "Uint8", 1},
	types.Int16:   {"int16", "Int16", 2},
	types.Uint16:  {"uint16", "Uint16", 2},
	types.Int32:   {"int32", "Int32", 4},
	types.Int64:   {"int64", "Int64", 8},
	types.Float32: {"float32", "Float32", 4},
	types.Float64: {"float64", "Float64", 8},
}

func (g *gen) codec(t types.Type, tag, size string) (*codec, error) {
	t = types.Unalias(t)

	if sl, ok := t.Underlying().(*types.Slice); ok {
		if _, named := t.(*types.Named); !named || g.isByteSlice(t) {
			return g.sliceCodec(t, sl, tag, size)
		}
	}

	switch tag {
	case "VarInt", "VarLong", "Int", "Byte", "UUID", "Identifier", "String":
		if b, ok := t.Underlying().(*types.Basic); ok || tag == "UUID" {
			switch tag {
			case "VarInt":
				return g.scalar(t, "int32", "VarInt", "VarInt", -1, "wire.VarIntLen"), nil
			case "VarLong":
				return g.scalar(t, "int64", "VarLong", "VarLong", -1, "wire.VarLongLen"), nil
			case "Int":
				return g.scalar(t, "int32", "Int32", "Int32", 4, ""), nil
			case "Byte":
				return g.scalar(t, "int8", "Int8", "Int8", 1, ""), nil
			case "Identifier", "String":
				if b.Kind() == types.String {
					return g.scalar(t, "string", "String", "String", -1, "wire.StringLen"), nil
				}
			case "UUID":
				return g.uuid(t), nil
			}
		}
	case "NBT":
		c := g.legacy(t, "packet.NBT(&%s)")
		c.skip = single(func(string) string { return "r.SkipNBT()" })
		c.dec = single(func(x string) string { return "r.NBT(&" + x + ", false)" })
		return c, nil
	}

	if named, ok := t.(*types.Named); ok {
		obj := named.Obj()
		if sk := g.skipOnly(named); sk != "" {
			c := g.legacy(t, "&%s")
			c.skip = single(func(string) string { return sk })
			if sk == "r.SkipNBT()" {
				// Decoding stays off the io bridge: r.NBT reads the value in place.
				c.dec = single(func(x string) string { return "r.NBT(&" + x + ", false)" })
			}
			return c, nil
		}
		switch {
		case g.pkgIs(obj.Pkg(), packetPath):
			switch obj.Name() {
			case "Angle", "Byte":
				return g.scalar(t, "int8", "Int8", "Int8", 1, ""), nil
			case "Boolean":
				return g.scalar(t, "bool", "Bool", "Bool", 1, ""), nil
			case "UnsignedByte":
				return g.scalar(t, "uint8", "Uint8", "Uint8", 1, ""), nil
			case "Short":
				return g.scalar(t, "int16", "Int16", "Int16", 2, ""), nil
			case "UnsignedShort":
				return g.scalar(t, "uint16", "Uint16", "Uint16", 2, ""), nil
			case "Int":
				return g.scalar(t, "int32", "Int32", "Int32", 4, ""), nil
			case "Long":
				return g.scalar(t, "int64", "Int64", "Int64", 8, ""), nil
			case "Float":
				return g.scalar(t, "float32", "Float32", "Float32", 4, ""), nil
			case "Double":
				return g.scalar(t, "float64", "Float64", "Float64", 8, ""), nil
			case "String":
				return g.scalar(t, "string", "String", "String", -1, "wire.StringLen"), nil
			case "VarInt":
				return g.scalar(t, "int32", "VarInt", "VarInt", -1, "wire.VarIntLen"), nil
			case "VarLong":
				return g.scalar(t, "int64", "VarLong", "VarLong", -1, "wire.VarLongLen"), nil
			case "Position":
				c := &codec{fixed: 8, min: 8}
				c.dec = single(func(x string) string { return x + ".X, " + x + ".Y, " + x + ".Z = r.Position()" })
				c.enc = single(func(x string) string { return "w.Position(" + x + ".X, " + x + ".Y, " + x + ".Z)" })
				c.ln = single(func(string) string { return "n += 8" })
				c.skip = single(func(string) string { return "r.Skip(8)" })
				return c, nil
			case "UUID":
				return g.uuid(t), nil
			case "ByteArray":
				return g.byteArray(t), nil
			case "PluginMessageData":
				return g.rest(t), nil
			case "Option":
				return g.option(named)
			case "OptID":
				return g.optID(named)
			}
		case obj.Pkg() != nil && obj.Pkg().Path() == "github.com/google/uuid" && obj.Name() == "UUID":
			return g.uuid(t), nil
		}
		if g.native(named) {
			return g.nested(named), nil
		}
	}

	if b, ok := t.Underlying().(*types.Basic); ok && !g.hasReadFrom(t) {
		if t.Underlying().(*types.Basic).Kind() == types.String {
			return g.scalar(t, "string", "String", "String", -1, "wire.StringLen"), nil
		}
		if s, ok := basicScalars[b.Kind()]; ok {
			return g.scalar(t, s.canon, s.name, s.name, s.size, ""), nil
		}
		return nil, fmt.Errorf("unsupported basic type %s", g.typeStr(t))
	}

	if g.hasReadFrom(t) {
		return g.legacy(t, "&%s"), nil
	}
	return nil, fmt.Errorf("no codec for %s (tag %q)", g.typeStr(t), tag)
}

// skipOnly names the Reader call that finds the end of types whose codec stays
// on the io bridge (reflection based NBT) but whose extent is cheap to find.
func (g *gen) skipOnly(n *types.Named) string {
	p := n.Obj().Pkg()
	if p == nil {
		return ""
	}
	switch {
	case g.pkgIs(p, "/pkg/mc/chat") && n.Obj().Name() == "Message":
		return "r.SkipNBT()"
	case g.pkgIs(p, "/pkg/mc/chat") && n.Obj().Name() == "JsonMessage":
		return "r.SkipString()"
	case g.pkgIs(p, "/pkg/mc/nbt") && n.Obj().Name() == "RawMessage":
		return "r.SkipNBT()"
	}
	return ""
}

func (g *gen) isByteSlice(t types.Type) bool {
	sl, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := sl.Elem().Underlying().(*types.Basic)
	return ok && b.Kind() == types.Uint8
}

// native reports whether a named type has the generated codec (or a hand
// written one with the same methods).
func (g *gen) native(n *types.Named) bool {
	if n.Obj().Pkg() != nil && g.marked[n.Obj().Pkg().Path()+"."+n.Obj().Name()] {
		return true
	}
	return g.hasMethod(n, "Decode") && g.hasMethod(n, "Encode") && g.hasMethod(n, "Len")
}

func (g *gen) hasMethod(t types.Type, name string) bool {
	ms := types.NewMethodSet(types.NewPointer(t))
	return ms.Lookup(t.(*types.Named).Obj().Pkg(), name) != nil
}

func (g *gen) hasReadFrom(t types.Type) bool {
	ms := types.NewMethodSet(types.NewPointer(t))
	var pkg *types.Package
	if n, ok := t.(*types.Named); ok {
		pkg = n.Obj().Pkg()
	}
	return ms.Lookup(pkg, "ReadFrom") != nil && ms.Lookup(pkg, "WriteTo") != nil
}

func (g *gen) nested(n *types.Named) *codec {
	ts := g.typeStr(n)
	c := &codec{fixed: -1, min: 1}
	c.dec = single(func(x string) string { return x + ".Decode(r)" })
	c.enc = single(func(x string) string { return x + ".Encode(w)" })
	c.ln = single(func(x string) string { return "n += " + x + ".Len()" })
	if g.marked[n.Obj().Pkg().Path()+"."+n.Obj().Name()] || g.hasMethod(n, "Skip") {
		c.skip = single(func(string) string { return "(*" + ts + ")(nil).Skip(r)" })
	} else {
		c.skip = func(string) []string { return []string{"{", "var t " + ts, "t.Decode(r)", "}"} }
	}
	return c
}

// legacy bridges a type that only has ReadFrom/WriteTo. form wraps the
// addressable expression, e.g. "&%s".
func (g *gen) legacy(t types.Type, form string) *codec {
	if strings.Contains(form, "packet.") {
		form = strings.ReplaceAll(form, "packet.", g.use(g.mod+packetPath, "packet")+".")
	}
	wrap := func(x string) string { return fmt.Sprintf(form, x) }
	ts := g.typeStr(t)
	c := &codec{fixed: -1, min: 1}
	c.dec = single(func(x string) string { return "r.Legacy(" + wrap(x) + ")" })
	c.enc = single(func(x string) string { return "w.Legacy(" + wrap(x) + ")" })
	c.ln = single(func(x string) string { return "n += wire.LegacyLen(" + wrap(x) + ")" })
	c.skip = func(string) []string {
		return []string{"{", "var t " + ts, "r.Legacy(" + wrap("t") + ")", "}"}
	}
	return c
}

func (g *gen) uuid(t types.Type) *codec {
	ts := g.typeStr(t)
	u := g.use("github.com/google/uuid", "uuid") + ".UUID"
	rd, cv := "r.UUID()", func(x string) string { return x }
	if ts != u {
		rd = ts + "(r.UUID())"
		cv = func(x string) string { return u + "(" + x + ")" }
	}
	return &codec{
		fixed: 16, min: 16,
		dec:  single(func(x string) string { return x + " = " + rd }),
		enc:  single(func(x string) string { return "w.UUID(" + cv(x) + ")" }),
		ln:   single(func(string) string { return "n += 16" }),
		skip: single(func(string) string { return "r.Skip(16)" }),
	}
}

func (g *gen) byteArray(t types.Type) *codec {
	ts := g.typeStr(t)
	named := ts != "[]byte"
	return &codec{
		fixed: -1, min: 1,
		dec: single(func(x string) string {
			if named {
				return x + " = " + ts + "(r.ByteArray())"
			}
			return x + " = r.ByteArray()"
		}),
		enc: single(func(x string) string {
			if named {
				return "w.ByteArray([]byte(" + x + "))"
			}
			return "w.ByteArray(" + x + ")"
		}),
		ln:   single(func(x string) string { return "n += wire.ByteArrayLen([]byte(" + x + "))" }),
		skip: single(func(string) string { return "r.SkipString()" }),
	}
}

func (g *gen) rest(t types.Type) *codec {
	ts := g.typeStr(t)
	return &codec{
		fixed: -1, min: 0,
		dec:  single(func(x string) string { return x + " = " + ts + "(r.Rest())" }),
		enc:  single(func(x string) string { return "w.Raw([]byte(" + x + "))" }),
		ln:   single(func(x string) string { return "n += len(" + x + ")" }),
		skip: single(func(string) string { return "r.Skip(r.Len())" }),
	}
}

func (g *gen) sliceCodec(t types.Type, sl *types.Slice, tag, size string) (*codec, error) {
	ts := g.typeStr(t)
	switch tag {
	case "ByteArray":
		return g.byteArray(t), nil
	case "PluginMessageData":
		return g.rest(t), nil
	case "FixedBitSet":
		n, err := strconv.Atoi(size)
		if err != nil {
			return nil, fmt.Errorf("FixedBitSet needs a size tag")
		}
		bytesN := (n + 7) / 8
		sn := strconv.Itoa(bytesN)
		return &codec{
			fixed: bytesN, min: bytesN,
			dec:  single(func(x string) string { return x + " = " + ts + "(r.CopyBytes(" + sn + "))" }),
			enc:  single(func(x string) string { return "w.Fixed([]byte(" + x + "), " + sn + ")" }),
			ln:   single(func(string) string { return "n += " + sn }),
			skip: single(func(string) string { return "r.Skip(" + sn + ")" }),
		}, nil
	}
	if g.isByteSlice(t) && tag == "" && ts == "[]byte" {
		return g.byteArray(t), nil
	}
	if _, ok := types.Unalias(t).(*types.Named); ok {
		// a named slice type with its own io codec (pk.BitSet and the like)
		return g.legacy(t, "&%s"), nil
	}
	ec, err := g.codec(sl.Elem(), tag, size)
	if err != nil {
		return nil, fmt.Errorf("element: %w", err)
	}
	elem := g.typeStr(sl.Elem())
	minEl := strconv.Itoa(ec.min)
	c := &codec{fixed: -1, min: 1}
	c.dec = func(x string) []string {
		i := g.fresh("i")
		n := g.fresh("n")
		out := []string{n + " := r.Count(" + minEl + ")", "if " + n + " == 0 {", x + " = nil", "} else {", x + " = make([]" + elem + ", " + n + ")", "for " + i + " := range " + x + " {"}
		out = append(out, ec.dec(x+"["+i+"]")...)
		return append(out, "}", "}")
	}
	c.enc = func(x string) []string {
		i := g.fresh("i")
		out := []string{"w.VarInt(int32(len(" + x + ")))", "for " + i + " := range " + x + " {"}
		out = append(out, ec.enc(x+"["+i+"]")...)
		return append(out, "}")
	}
	c.ln = func(x string) []string {
		out := []string{"n += wire.VarIntLen(int32(len(" + x + ")))"}
		if ec.fixed >= 0 {
			return append(out, "n += len("+x+") * "+strconv.Itoa(ec.fixed))
		}
		i := g.fresh("i")
		out = append(out, "for "+i+" := range "+x+" {")
		out = append(out, ec.ln(x+"["+i+"]")...)
		return append(out, "}")
	}
	c.skip = func(string) []string {
		n := g.fresh("n")
		if ec.fixed >= 0 {
			return []string{"{", n + " := r.Count(" + minEl + ")", "r.Skip(" + n + " * " + strconv.Itoa(ec.fixed) + ")", "}"}
		}
		out := []string{"{", n + " := r.Count(" + minEl + ")", "for range " + n + " {"}
		out = append(out, ec.skip("")...)
		return append(out, "}", "}")
	}
	return c, nil
}

func (g *gen) option(n *types.Named) (*codec, error) {
	inner, err := g.codec(n.TypeArgs().At(0), "", "")
	if err != nil {
		return nil, fmt.Errorf("option value: %w", err)
	}
	has := g.typeStr(n.Underlying().(*types.Struct).Field(0).Type())
	return &codec{
		fixed: -1, min: 1,
		dec: func(x string) []string {
			out := []string{x + ".Has = " + has + "(r.Bool())", "if " + x + ".Has {"}
			out = append(out, inner.dec(x+".Val")...)
			return append(out, "}")
		},
		enc: func(x string) []string {
			out := []string{"w.Bool(bool(" + x + ".Has))", "if " + x + ".Has {"}
			out = append(out, inner.enc(x+".Val")...)
			return append(out, "}")
		},
		ln: func(x string) []string {
			out := []string{"n++", "if " + x + ".Has {"}
			out = append(out, inner.ln(x+".Val")...)
			return append(out, "}")
		},
		skip: func(string) []string {
			out := []string{"if r.Bool() {"}
			out = append(out, inner.skip("")...)
			return append(out, "}")
		},
	}, nil
}

func (g *gen) optID(n *types.Named) (*codec, error) {
	inner, err := g.codec(n.TypeArgs().At(0), "", "")
	if err != nil {
		return nil, fmt.Errorf("optid value: %w", err)
	}
	return &codec{
		fixed: -1, min: 1,
		dec: func(x string) []string {
			out := []string{x + ".ID = r.VarInt()", "if " + x + ".ID > 0 {", x + ".Has = true", x + ".ID--", "} else {", x + ".Has = false"}
			out = append(out, inner.dec(x+".Val")...)
			return append(out, "}")
		},
		enc: func(x string) []string {
			id := g.fresh("id")
			out := []string{id + " := " + x + ".ID", "if " + x + ".Has {", id + "++", "}", "w.VarInt(" + id + ")", "if !" + x + ".Has {"}
			out = append(out, inner.enc(x+".Val")...)
			return append(out, "}")
		},
		ln: func(x string) []string {
			id := g.fresh("id")
			out := []string{id + " := " + x + ".ID", "if " + x + ".Has {", id + "++", "}", "n += wire.VarIntLen(" + id + ")", "if !" + x + ".Has {"}
			out = append(out, inner.ln(x+".Val")...)
			return append(out, "}")
		},
		skip: func(string) []string {
			out := []string{"if r.VarInt() <= 0 {"}
			out = append(out, inner.skip("")...)
			return append(out, "}")
		},
	}, nil
}
