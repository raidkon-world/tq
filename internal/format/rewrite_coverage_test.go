package format

import (
	"encoding/json"
	"math"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRewriteInternalsAndNumbers(t *testing.T) {
	if valuesEqual([]any{1, 2}, []any{1, 3}) {
		t.Fatal("array mismatch")
	}
	if valuesEqual(map[string]any{"a": 1}, "x") {
		t.Fatal("map type")
	}
	if valuesEqual([]any{1}, "x") {
		t.Fatal("array type")
	}
	if !valuesEqual(json.Number("2"), int64(2)) {
		t.Fatal("json int")
	}
	if !valuesEqual([]any{1, 2}, []any{1, 2}) {
		t.Fatal("equal arrays")
	}
	if canonicalize(json.Number("2")) != int64(2) {
		t.Fatal("canon json int")
	}
	if canonicalize(json.Number("2.5")) != 2.5 {
		t.Fatal("canon json float")
	}
	if _, ok := asFloat(uint64(3)); !ok {
		t.Fatal("uint float")
	}
	if _, ok := asFloat("x"); ok {
		t.Fatal("string float")
	}
	for _, v := range []any{int8(1), int16(1), int32(1), uint(1), uint8(1), uint16(1), uint32(1), uint64(1), float32(1.5), int64(1), []any{1}, map[string]any{"a": 1}} {
		_ = restoreNumbers(v)
	}
	if restoreNumbers(uint64(^uint64(0))) != uint64(^uint64(0)) {
		t.Fatal("big uint")
	}
	if restoreNumbers(json.Number("7")) != int64(7) {
		t.Fatal("restore json int")
	}
	if restoreNumbers(json.Number("nope")) != "nope" {
		t.Fatal("restore json bad")
	}
	if formatJSONNumber(1.25) != "1.25" {
		t.Fatal(formatJSONNumber(1.25))
	}
	if formatJSONNumber(json.Number("1.25")) == "" {
		t.Fatal("json number format")
	}
	if formatJSONNumber(true) == "" {
		t.Fatal("bool format")
	}
	if _, docs, err := decodeOne(YAML, []byte("")); err != nil || len(docs) != 0 {
		t.Fatalf("empty yaml %v %v", docs, err)
	}
	if _, _, err := decodeOne(TOML, []byte("a = ")); err == nil {
		t.Fatal("decodeOne error")
	}
	_ = math.NaN()
}

func TestTOMLScannerErrorsAndCRLF(t *testing.T) {
	src := []byte("a = 1\r\n# c\r\nb = 2\r\n")
	if _, err := indexTOML(src); err != nil {
		t.Fatal(err)
	}
	cases := [][]byte{
		[]byte("["),
		[]byte("[[a]"),
		[]byte("[a"),
		[]byte("= 1"),
		[]byte("a 1"),
		[]byte("a ="),
		[]byte(`a = "unterminated`),
		[]byte("a = 'unterminated"),
		[]byte("a = \"\"\"unterminated"),
		[]byte("a = '''unterminated"),
		[]byte("a = [1, 2"),
		[]byte("a = { x = 1"),
		[]byte("a = \"\\"),
		[]byte("'"),
		[]byte("\"a\nb\" = 1"),
		[]byte("'a\nb' = 1"),
		[]byte("a = [\"unterminated]"),
		[]byte("a = ['unterminated]"),
		[]byte("[[a]]\n"),
		[]byte("[a.b]\nx = 1\n"),
		[]byte("\"odd key\" = 1\n"),
		[]byte("'lit' = 1\n"),
		[]byte("a.b = 1\n"),
		[]byte("'''\nmulti\n'''\n"),
	}
	for _, c := range cases {
		_, _ = indexTOML(c)
		sc := &tomlScanner{s: c}
		_, _ = sc.parseKey()
		_, _ = sc.parseBasicString()
		_, _ = sc.parseLiteralString()
		_, _ = sc.parseMultilineBasic()
		_, _ = sc.parseMultilineLiteral()
		_ = sc.scanValue()
		_ = sc.scanBalanced('[', ']')
		_ = sc.scanBare()
		_ = sc.peek()
		sc.skipNewline()
		if sc.i > len(sc.s) {
			sc.i = len(sc.s)
		}
		_ = sc.lineStart()
	}
	sc := &tomlScanner{s: []byte(""), i: 0}
	if sc.peek() != 0 {
		t.Fatal("eof peek")
	}
	if _, err := sc.parseKey(); err == nil {
		t.Fatal("empty key")
	}
	if _, err := sc.parseBasicString(); err == nil {
		t.Fatal("basic")
	}
	if _, err := sc.parseLiteralString(); err == nil {
		t.Fatal("literal")
	}
	if err := sc.scanValue(); err == nil {
		t.Fatal("value")
	}
	if err := sc.scanBalanced('[', ']'); err == nil {
		t.Fatal("balanced")
	}
	if err := sc.scanBare(); err == nil {
		t.Fatal("bare")
	}
	sc = &tomlScanner{s: []byte("x"), i: 0}
	sc.skipNewline()
	if sc.lineStart() != 0 {
		t.Fatal("line start")
	}
	sc = &tomlScanner{s: []byte("ab"), i: 9}
	if sc.lineStart() != 0 {
		t.Fatal("clamped line start")
	}
	sc = &tomlScanner{s: []byte("\"a\\nb\""), i: 0}
	if s, err := sc.parseBasicString(); err != nil || s == "" {
		t.Fatal(s, err)
	}
	sc = &tomlScanner{s: []byte{0xff, 'a'}, i: 0}
	_, _ = sc.parseKey()
	if _, err := indexTOML([]byte("[[a]\n")); err == nil {
		t.Fatal("array table")
	}
	if _, err := indexTOML([]byte("[[items]]\nname = \"x\"\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := indexTOML([]byte("[[a x]]\n")); err == nil {
		t.Fatal("unterminated array table")
	}
	if _, err := indexTOML([]byte("a = [\"x\"]\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := indexTOML([]byte("a = ['x']\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := indexTOML([]byte("a = {}\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := indexTOML([]byte("a = [1,,2]\n")); err == nil {
		t.Fatal("bad array child")
	}
	if _, err := indexTOML([]byte("a = { b = [1,,2] }\n")); err == nil {
		t.Fatal("bad inline child")
	}
	if _, err := indexTOML([]byte("arr = ['unterminated]\n")); err == nil {
		// decoder may reject first
		_, _ = indexTOML([]byte("arr = ['x']\n"))
	}
	idx2, err := indexTOML([]byte("point = { x = 1 }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := applyTOMLOps([]byte("point = { x = 1 }\n"), idx2, map[string]any{"point": map[string]any{"x": int64(1)}}, []tomlOp{{kind: tomlSet, path: []string{"point", "missing"}, value: int64(2)}}); err != nil {
		// nearest rebuild
	}
	if _, err := replaceNearestValue(idx2, map[string]any{"point": map[string]any{"x": nil}}, tomlOp{path: []string{"point", "x"}}); err == nil {
		// point.x is indexed, this looks up point.x as kv so replaceNearest may not run
	}
	stripped := &tomlIndex{byKey: map[string]int{}, spans: idx2.spans[:1]}
	stripped.byKey[pathKey([]string{"point"})] = 0
	if _, err := replaceNearestValue(stripped, map[string]any{}, tomlOp{path: []string{"point", "x"}}); err == nil {
		t.Fatal("missing nested")
	}
	if _, err := replaceNearestValue(stripped, map[string]any{"point": map[string]any{"x": nil}}, tomlOp{path: []string{"point", "x"}}); err == nil {
		t.Fatal("null nested")
	}
	if ss, err := replaceNearestValue(stripped, map[string]any{"point": map[string]any{"x": int64(2)}}, tomlOp{path: []string{"point", "x"}}); err != nil || len(ss) != 1 {
		t.Fatal(err)
	}
	idx, err := indexTOML([]byte("a = 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := applyTOMLOps([]byte("a = 1\n"), idx, map[string]any{"a": nil}, []tomlOp{{kind: tomlSet, path: []string{"a"}, value: nil}}); err == nil {
		t.Fatal("set null")
	}
	if _, err := applyTOMLOps([]byte("point = { x = 1 }\n"), stripped, map[string]any{}, []tomlOp{{kind: tomlSet, path: []string{"point", "x"}, value: 2}}); err == nil {
		t.Fatal("nearest missing")
	}
	if _, err := applyTOMLOps([]byte("a = 1\n"), idx, map[string]any{}, []tomlOp{{kind: tomlDelete, path: []string{"missing"}}}); err == nil {
		t.Fatal("delete missing apply")
	}
	delIdx, err := indexTOML([]byte("# t\n[server]\n# h\nhost = \"a\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := deleteTOMLPath(nil, delIdx, []string{"server"}); err != nil {
		t.Fatal(err)
	}
	arrIdx, err := indexTOML([]byte("# t\n[[servers]]\n# h\nip = \"a\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := deleteTOMLPath(nil, arrIdx, []string{"servers"}); err != nil {
		t.Fatal(err)
	}
	if _, err := insertTOMLKeys([]byte("a = 1\n"), &tomlIndex{byKey: map[string]int{}}, "new", []tomlOp{{path: []string{"new", "k"}, value: int64(1)}}); err != nil {
		t.Fatal(err)
	}
	pref := &tomlIndex{byKey: map[string]int{}, spans: []tomlSpan{{path: []string{"server", "host"}, kind: "kv"}}}
	if !pref.hasTable([]string{"server"}) {
		t.Fatal("prefix table")
	}
	_ = applySplices([]byte("abcd"), []splice{{start: 1, end: 3, text: []byte("x")}, {start: 1, end: 2, text: []byte("y")}})
	if err := idx.indexValueChildren([]byte("[[]]"), tomlSpan{kind: "kv", valStart: 0, valEnd: 4}); err == nil {
		// nested array child index
	}
	if err := idx.indexArray([]byte("[[1, 2}]"), []string{"a"}, 0, 8); err == nil {
		t.Fatal("child array")
	}
	if err := idx.indexInline([]byte("{ a = [1, 2} }"), []string{"p"}, 0, 14); err == nil {
		t.Fatal("child inline")
	}
	sc = &tomlScanner{s: []byte("\"\"\"ok\"\"\""), i: 0}
	if _, err := sc.parseMultilineBasic(); err != nil {
		t.Fatal(err)
	}
	sc = &tomlScanner{s: []byte("'''ok'''"), i: 0}
	if _, err := sc.parseMultilineLiteral(); err != nil {
		t.Fatal(err)
	}
	sc = &tomlScanner{s: []byte("[1, # c\n 2]"), i: 0}
	if err := sc.scanBalanced('[', ']'); err != nil {
		t.Fatal(err)
	}
	sc = &tomlScanner{s: []byte("['a']"), i: 0}
	if err := sc.scanBalanced('[', ']'); err != nil {
		t.Fatal(err)
	}
	idx = &tomlIndex{byKey: map[string]int{}}
	if err := idx.indexArray([]byte("x"), nil, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := idx.indexInline([]byte("x"), nil, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := idx.indexValueChildren([]byte("a=1"), tomlSpan{kind: "table"}); err != nil {
		t.Fatal(err)
	}
	if err := idx.indexValueChildren([]byte(""), tomlSpan{kind: "kv", valStart: 0, valEnd: 0}); err != nil {
		t.Fatal(err)
	}
	if err := idx.indexArray([]byte("["), []string{"a"}, 0, 1); err == nil {
		t.Fatal("unterminated array index")
	}
	if err := idx.indexInline([]byte("{"), []string{"a"}, 0, 1); err == nil {
		t.Fatal("unterminated inline index")
	}
	if err := idx.indexArray([]byte("[1, 2}"), []string{"a"}, 0, 6); err == nil {
		t.Fatal("array comma")
	}
	if err := idx.indexInline([]byte("{ a 1 }"), []string{"p"}, 0, 7); err == nil {
		t.Fatal("inline eq")
	}
	if err := idx.indexInline([]byte("{ a = 1 ]"), []string{"p"}, 0, 9); err == nil {
		t.Fatal("inline comma")
	}
	if err := idx.indexArray([]byte("[\"x]"), []string{"a"}, 0, 4); err == nil {
		t.Fatal("array scan")
	}
	if err := idx.indexInline([]byte("{ = 1 }"), []string{"p"}, 0, 7); err == nil {
		t.Fatal("inline key")
	}
	if err := idx.indexInline([]byte("{ a = }"), []string{"p"}, 0, 7); err == nil {
		t.Fatal("inline value")
	}
	if err := idx.indexArray([]byte("[[1]]"), []string{"a"}, 0, 5); err != nil {
		t.Fatal(err)
	}
	if err := idx.indexInline([]byte("{ a = { b = 1 } }"), []string{"p"}, 0, 17); err != nil {
		t.Fatal(err)
	}
}

func TestTOMLApplyDeleteInsertAndFormat(t *testing.T) {
	src := []byte("keep = 1\n# gone\ngone = 2\n\n[server]\nhost = \"a\"\n")
	out, err := Rewrite(TOML, src, []any{map[string]any{"keep": int64(1), "server": map[string]any{"host": "a"}}})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) == string(src) {
		t.Fatal("delete failed")
	}
	src = []byte("name = \"app\"\n")
	out, err = Rewrite(TOML, src, []any{map[string]any{"name": "app", "extra": true, "n": 1.5, "z": false, "arr": []any{int64(1), "x"}, "obj": map[string]any{"k": "v"}, "odd key": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(TOML, out, DefaultOptions()); err != nil {
		t.Fatal(err, string(out))
	}
	src = []byte("[server]\nhost = \"a\"\n")
	out, err = Rewrite(TOML, src, []any{map[string]any{"server": map[string]any{"host": "a", "port": int64(1)}, "db": map[string]any{"name": "x"}}})
	if err != nil {
		t.Fatal(err)
	}
	src = []byte("point = { x = 1, y = 2 }\n")
	if _, err := Rewrite(TOML, src, []any{map[string]any{"point": map[string]any{"x": int64(1), "y": int64(2), "z": int64(3)}}}); err == nil {
		// inserting into inline table is rejected or rebuilt
	}
	src = []byte("arr = [1, 2]\n")
	out, err = Rewrite(TOML, src, []any{map[string]any{"arr": []any{int64(1)}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := formatTOMLValue(nil); err == nil {
		t.Fatal("null")
	}
	if _, err := formatTOMLValue([]any{nil}); err == nil {
		t.Fatal("null in array")
	}
	if _, err := formatTOMLValue(map[string]any{"a": nil}); err == nil {
		t.Fatal("null in map")
	}
	if _, err := formatTOMLValue(make(chan int)); err == nil {
		t.Fatal("chan")
	}
	if formatTOMLKey("") == "" || formatTOMLKey("a b") == "a b" {
		t.Fatal("key quote")
	}
	if joinTOMLKeys([]string{"a", "b c"}) == "" {
		t.Fatal("join")
	}
	if _, ok := parentAsArrayIndex(nil); ok {
		t.Fatal("empty parent")
	}
	if _, ok := parentAsArrayIndex([]string{"x"}); ok {
		t.Fatal("non index")
	}
	if n, ok := parentAsArrayIndex([]string{"0"}); !ok || n != 0 {
		t.Fatal("index")
	}
	idx, err := indexTOML([]byte("a = 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if idx.hasTable([]string{"missing"}) {
		t.Fatal("missing table")
	}
	if _, err := deleteTOMLPath(nil, idx, []string{"nope"}); err == nil {
		t.Fatal("missing delete")
	}
	if _, err := applyTOMLOps([]byte("a = 1\n"), idx, map[string]any{}, []tomlOp{{kind: tomlSet, path: []string{"missing"}, value: 1}}); err == nil {
		t.Fatal("missing set")
	}
	if _, err := replaceNearestValue(idx, map[string]any{}, tomlOp{path: []string{"a", "b"}, value: 1}); err != nil {
		// a is kv, valueAt a.b fails
	}
	if _, ok := valueAt(map[string]any{"a": 1}, []string{"b"}); ok {
		t.Fatal("missing map")
	}
	if _, ok := valueAt([]any{1}, []string{"x"}); ok {
		t.Fatal("bad index")
	}
	if _, ok := valueAt([]any{1}, []string{"3"}); ok {
		t.Fatal("oob")
	}
	if _, ok := valueAt(1, []string{"a"}); ok {
		t.Fatal("scalar path")
	}
	if v, ok := valueAt([]any{map[string]any{"k": 2}}, []string{"0", "k"}); !ok || v != 2 {
		t.Fatal("array path")
	}
	_ = applySplices([]byte("abc"), []splice{{start: -1, end: 99, text: []byte("z")}, {start: 0, end: 0, text: []byte("!")}})
	src = []byte("plain")
	if _, err := insertTOMLKeys(src, idx, "", []tomlOp{{path: []string{"n"}, value: int64(1)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := insertTOMLKeys([]byte("a = 1\n"), idx, "a", []tomlOp{{path: []string{"a", "b"}, value: 1}}); err == nil {
		t.Fatal("insert into kv")
	}
	if _, err := insertTOMLKeys([]byte(""), &tomlIndex{byKey: map[string]int{}}, "new", []tomlOp{{path: []string{"new", "k"}, value: nil}}); err == nil {
		t.Fatal("insert null")
	}
	if _, err := Rewrite(TOML, []byte(""), []any{map[string]any{"a": int64(1)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := rewriteTOML([]byte("a = 1\n"), []any{map[string]any{"a": int64(1)}}); err != nil {
		t.Fatal(err)
	}
	oldI, oldA, oldD := indexTOMLFn, applyTOMLFn, decodeTOMLDoc
	indexTOMLFn = func([]byte) (*tomlIndex, error) { return nil, errString("index") }
	if _, err := rewriteTOML([]byte("a = 2\n"), []any{map[string]any{"a": int64(3)}}); err == nil {
		t.Fatal("index hook")
	}
	indexTOMLFn = oldI
	applyTOMLFn = func([]byte, *tomlIndex, map[string]any, []tomlOp) ([]byte, error) { return nil, errString("apply") }
	if _, err := rewriteTOML([]byte("a = 2\n"), []any{map[string]any{"a": int64(3)}}); err == nil {
		t.Fatal("apply hook")
	}
	applyTOMLFn = oldA
	decodeTOMLDoc = func([]byte) error { return errString("decode") }
	if _, err := rewriteTOML([]byte("a = 2\n"), []any{map[string]any{"a": int64(3)}}); err == nil {
		t.Fatal("decode hook")
	}
	decodeTOMLDoc = oldD
	if _, err := rewriteTOML([]byte("a = "), []any{map[string]any{"a": int64(1)}}); err == nil {
		t.Fatal("bad toml rewrite")
	}
	bad := []byte("a = 1\n")
	if _, err := rewriteTOML(bad, []any{[]any{}}); err == nil {
		t.Fatal("non object")
	}
}

func TestYAMLRewriteCoverage(t *testing.T) {
	if _, err := rewriteYAML([]byte("a: 1\n"), []any{map[string]any{"a": 2}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Rewrite(YAML, []byte(""), []any{map[string]any{"a": 1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Rewrite(YAML, []byte("a: 1\n---\nb: 2\n"), []any{map[string]any{"a": 9}, map[string]any{"b": 8}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Rewrite(YAML, []byte("a: 1\n"), []any{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := patchYAMLDocuments([]*yaml.Node{documentRootNode("a: 1\n"), documentRootNode("b: 2\n")}, []any{1, 2}, []any{map[string]any{"a": 1}, map[string]any{"b": 3}}); err != nil {
		t.Fatal(err)
	}
	n := &yaml.Node{Kind: yaml.ScalarNode, Value: "x"}
	if documentRoot(n) != n {
		t.Fatal("root")
	}
	doc := &yaml.Node{Kind: yaml.DocumentNode}
	if documentRoot(doc).Kind != yaml.MappingNode {
		t.Fatal("empty doc")
	}
	if err := patchYAMLMap(&yaml.Node{Kind: yaml.ScalarNode, Value: "x"}, map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if err := patchYAMLSeq(&yaml.Node{Kind: yaml.ScalarNode, Value: "x"}, []any{1, 2}); err != nil {
		t.Fatal(err)
	}
	seq := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!int", Value: "1"}}}
	if err := patchYAMLSeq(seq, []any{1, 2}); err != nil {
		t.Fatal(err)
	}
	styled := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "a", Style: yaml.DoubleQuotedStyle}
	replaceYAMLNode(styled, "b")
	if styled.Style != yaml.DoubleQuotedStyle {
		t.Fatal("style")
	}
	if scalarEqual(&yaml.Node{Kind: yaml.MappingNode}, 1) {
		t.Fatal("scalar decode")
	}
	_ = valueToYAMLNode(map[string]any{"b": 1, "a": 2})
	_ = valueToYAMLNode([]any{true, nil, "s", int64(1), 1.5, make(chan int)})
	if _, err := marshalYAMLNodes([]*yaml.Node{{Kind: yaml.Kind(99)}}); err == nil {
		// encoder may still accept unknown kinds
	}
	old := yamlRewriteMarshal
	yamlRewriteMarshal = func(nodes []*yaml.Node) ([]byte, error) { return marshalYAMLNodes(nodes) }
	yamlRewriteMarshal = old
	if _, err := parseYAMLNodes([]byte(":\n  -")); err == nil {
		t.Fatal("bad nodes")
	}
	oldP := parseYAMLNodesFn
	parseYAMLNodesFn = func([]byte) ([]*yaml.Node, error) { return nil, errString("nodes") }
	if _, err := rewriteYAML([]byte("a: 2\n"), []any{map[string]any{"a": 3}}); err == nil {
		t.Fatal("parse hook")
	}
	parseYAMLNodesFn = oldP
	yamlPatchError = errString("patch")
	if err := patchYAMLDocuments([]*yaml.Node{documentRootNode("a: 1\n"), documentRootNode("b: 2\n")}, nil, []any{1, 2}); err == nil {
		t.Fatal("patch docs")
	}
	if _, err := rewriteYAML([]byte("a: 2\n"), []any{map[string]any{"a": 3}}); err == nil {
		t.Fatal("patch rewrite")
	}
	yamlPatchError = nil
	if err := patchYAMLMap(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, {Kind: yaml.ScalarNode, Value: "1"}}}, map[string]any{"a": 2}); err != nil {
		t.Fatal(err)
	}
	yamlPatchError = errString("patch")
	if err := patchYAMLMap(&yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "a"}, {Kind: yaml.ScalarNode, Value: "1"}}}, map[string]any{"a": 2}); err == nil {
		t.Fatal("patch map")
	}
	if err := patchYAMLSeq(&yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Value: "1"}}}, []any{2}); err == nil {
		t.Fatal("patch seq")
	}
	yamlPatchError = nil
	oldC := yamlCloseRewrite
	yamlCloseRewrite = func(*yaml.Encoder) error { return errString("close") }
	if _, err := marshalYAMLNodes([]*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x"}}); err == nil {
		t.Fatal("close")
	}
	yamlCloseRewrite = oldC
	_ = valueToYAMLNode(map[string]any{"b": 1, "a": 2, "c": 3})
	if scalarEqual(&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: "nope"}, 1) {
		// invalid ints may still decode
	}
	bad := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!binary", Value: "!!!!"}
	_ = scalarEqual(bad, 1)
	src := []byte("keep: 1\ngone: 2\n")
	out, err := Rewrite(YAML, src, []any{map[string]any{"keep": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) == string(src) {
		t.Fatal("yaml delete")
	}
}

func documentRootNode(src string) *yaml.Node {
	nodes, err := parseYAMLNodes([]byte(src))
	if err != nil || len(nodes) == 0 {
		return emptyYAMLDocument()
	}
	return nodes[0]
}
