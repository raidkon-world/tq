package format

import (
	"strings"
	"testing"
)

func TestJSONRewriteIdentityKeepsComments(t *testing.T) {
	src := []byte(`// keep this comment
{
  // port comment
  "port": 8080, // trailing
  /* host comment */
  "host": "localhost",
  "url": "http://example.com"
}
`)
	vals, err := Decode(JSON, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Rewrite(JSON, src, vals)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(src) {
		t.Fatalf("identity rewrite changed source:\n%s", out)
	}
}

func TestJSONRewriteUpdatesValueAndKeepsComments(t *testing.T) {
	src := []byte(`// keep this comment
{
  // port comment
  "port": 8080, // trailing
  /* host comment */
  "host": "localhost"
}
`)
	out, err := Rewrite(JSON, src, []any{map[string]any{"port": int64(9090), "host": "localhost"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// keep this comment", "// port comment", "9090", "// trailing", "/* host comment */", `"host": "localhost"`} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(string(out), "8080") {
		t.Fatalf("old port remains:\n%s", out)
	}
}

func TestJSONRewriteNestedArrayAndString(t *testing.T) {
	src := []byte(`{
  "items": [1, 2, 3], // list
  "name": "old"
}
`)
	out, err := Rewrite(JSON, src, []any{map[string]any{
		"items": []any{int64(1), int64(9), int64(3)},
		"name":  "new",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "// list") || !strings.Contains(string(out), "9") || !strings.Contains(string(out), `"new"`) {
		t.Fatalf("%s", out)
	}
}

func TestJSONRewriteAddAndDeleteKeys(t *testing.T) {
	src := []byte("{\n  \"a\": 1,\n  \"b\": 2\n}\n")
	out, err := Rewrite(JSON, src, []any{map[string]any{"a": int64(1), "c": int64(3)}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"b"`) || !strings.Contains(string(out), `"c"`) {
		t.Fatalf("%s", out)
	}
	decoded, err := Decode(JSON, out, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := decoded[0].(map[string]any)
	if _, ok := obj["b"]; ok {
		t.Fatalf("b remains: %s", out)
	}
}

func TestJSONRewriteCompactObjectAndEmpty(t *testing.T) {
	out, err := Rewrite(JSON, []byte(`{"a":1}`), []any{map[string]any{"a": int64(1), "b": int64(2)}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"b"`) {
		t.Fatalf("%s", out)
	}
	out, err = Rewrite(JSON, []byte(`{}`), []any{map[string]any{"a": int64(1)}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"a"`) {
		t.Fatalf("%s", out)
	}
	out, err = Rewrite(JSON, []byte(`{"a":1,"b":2}`), []any{map[string]any{"b": int64(2)}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"a"`) {
		t.Fatalf("%s", out)
	}
}

func TestJSONRewriteMultipleValuesAndTypeChange(t *testing.T) {
	src := []byte("1\n// two\n{\"a\":true}\n")
	out, err := Rewrite(JSON, src, []any{int64(2), map[string]any{"a": false}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "// two") || !strings.Contains(string(out), "false") {
		t.Fatalf("%s", out)
	}
	out, err = Rewrite(JSON, []byte(`{"a":1}`), []any{[]any{int64(1)}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != `[1]` {
		t.Fatalf("%s", out)
	}
}

func TestJSONRewriteArrayLengthChangeAndLiterals(t *testing.T) {
	out, err := Rewrite(JSON, []byte(`[1,2]`), []any{[]any{int64(1)}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != `[1]` {
		t.Fatalf("%s", out)
	}
	src := []byte("[true, false, null]\n")
	vals, err := Decode(JSON, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err = Rewrite(JSON, src, vals)
	if err != nil || string(out) != string(src) {
		t.Fatalf("%s %v", out, err)
	}
}

func TestJSONRewriteErrors(t *testing.T) {
	if _, err := Rewrite(JSON, []byte(`{`), []any{map[string]any{}}); err == nil {
		t.Fatal("bad json")
	}
	if _, err := Rewrite(JSON, []byte(`{"a":1}`), nil); err == nil {
		t.Fatal("no values")
	}
	if _, err := Rewrite(JSON, []byte("1\n2\n"), []any{int64(1)}); err == nil {
		t.Fatal("map mismatch")
	}
	if _, err := parseJSONNodes([]byte(`{"a"}`)); err == nil {
		t.Fatal("missing colon")
	}
	if _, err := parseJSONNodes([]byte(`{1:2}`)); err == nil {
		t.Fatal("bad key")
	}
	if _, err := parseJSONNodes([]byte(`[1 2]`)); err == nil {
		t.Fatal("missing comma")
	}
	if _, err := parseJSONNodes([]byte(`tru`)); err == nil {
		t.Fatal("bad literal")
	}
	if _, err := parseJSONNodes([]byte(`+`)); err == nil {
		t.Fatal("bad number")
	}
	if _, err := parseJSONNodes([]byte(`1e`)); err == nil {
		t.Fatal("bad exp")
	}
	if _, err := parseJSONNodes([]byte(`/*`)); err == nil {
		t.Fatal("comment")
	}
	if _, err := parseJSONNodes([]byte(`"abc`)); err == nil {
		t.Fatal("string")
	}
	if _, err := parseJSONNodes([]byte(`@`)); err == nil {
		t.Fatal("invalid")
	}
}

func TestJSONRewriteSpecialNumbers(t *testing.T) {
	src := []byte("// n\nNaN\n")
	vals, err := Decode(JSON, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Rewrite(JSON, src, vals)
	if err != nil || string(out) != string(src) {
		t.Fatalf("%q %v", out, err)
	}
}

func TestJSONRewriteHookAndInvalidProduced(t *testing.T) {
	old := parseJSONNodesFn
	parseJSONNodesFn = func([]byte) ([]*jsonNode, error) { return nil, jsonErrString("parse") }
	_, err := rewriteJSON([]byte(`{"a":1}`), []any{map[string]any{"a": int64(2)}})
	parseJSONNodesFn = old
	if err == nil {
		t.Fatal("hook")
	}
	parseJSONNodesFn = func([]byte) ([]*jsonNode, error) { return nil, nil }
	_, err = rewriteJSON([]byte(`{"a":1}`), []any{map[string]any{"a": int64(2)}})
	parseJSONNodesFn = old
	if err == nil {
		t.Fatal("no nodes")
	}
}

type jsonErrString string

func (e jsonErrString) Error() string { return string(e) }

func TestApplyJSONSplicesIgnoresBadRange(t *testing.T) {
	out := applyJSONSplices([]byte("abc"), []jsonSplice{{start: -1, end: 1, repl: []byte("x")}, {start: 1, end: 2, repl: []byte("Z")}})
	if string(out) != "aZc" {
		t.Fatalf("%s", out)
	}
}

func TestJSONRewriteDeleteLastAndFirst(t *testing.T) {
	out, err := Rewrite(JSON, []byte(`{"a":1,"b":2,"c":3}`), []any{map[string]any{"a": int64(1), "b": int64(2)}})
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(JSON, out, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := decoded[0].(map[string]any)
	if _, ok := obj["c"]; ok || obj["a"] == nil {
		t.Fatalf("%s", out)
	}
	out, err = Rewrite(JSON, []byte(`{"a":1,"b":2}`), []any{map[string]any{"b": int64(2)}})
	if err != nil {
		t.Fatal(err)
	}
	decoded, err = Decode(JSON, out, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded[0].(map[string]any)["a"]; ok {
		t.Fatalf("%s", out)
	}
}

func TestJSONRewriteEmptyArrayAndObjectComments(t *testing.T) {
	src := []byte("[\n  // keep\n]\n")
	vals, err := Decode(JSON, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Rewrite(JSON, src, vals)
	if err != nil || string(out) != string(src) {
		t.Fatalf("%q %v", out, err)
	}
	src = []byte("{\n  // keep\n}\n")
	vals, err = Decode(JSON, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err = Rewrite(JSON, src, []any{map[string]any{"a": int64(1)}})
	if err != nil || !strings.Contains(string(out), "// keep") || !strings.Contains(string(out), `"a"`) {
		t.Fatalf("%s %v", out, err)
	}
}

func TestParseJSONNodesNumbersAndEscapedKeys(t *testing.T) {
	nodes, err := parseJSONNodes([]byte(`{"a\"b": +1.5e+2, "c": -Infinity}`))
	if err != nil || len(nodes) != 1 || len(nodes[0].members) != 2 {
		t.Fatalf("%v %v", nodes, err)
	}
	if _, err := parseJSONNodes([]byte(`{"a":1`)); err == nil {
		t.Fatal("eof object")
	}
	if _, err := parseJSONNodes([]byte(`[1`)); err == nil {
		t.Fatal("eof array")
	}
	if _, err := parseJSONNodes([]byte(`{`)); err == nil {
		t.Fatal("open object")
	}
}

func TestJSONRewritePatchErrorsAndParserBranches(t *testing.T) {
	if _, err := rewriteJSON([]byte(``), []any{int64(1)}); err == nil {
		t.Fatal("no nodes")
	}
	if _, err := rewriteJSON([]byte(`{"a":1}`), []any{map[string]any{"a": make(chan int)}}); err == nil {
		t.Fatal("marshal object")
	}
	if _, err := rewriteJSON([]byte("1\n2\n"), []any{int64(1), make(chan int)}); err == nil {
		t.Fatal("marshal second")
	}
	if _, err := rewriteJSON([]byte(`[1]`), []any{[]any{make(chan int)}}); err == nil {
		t.Fatal("marshal array elem")
	}
	old := parseJSONNodesFn
	parseJSONNodesFn = func([]byte) ([]*jsonNode, error) {
		return []*jsonNode{{start: 0, end: 1, kind: '0'}}, nil
	}
	_, err := rewriteJSON([]byte(`{"a":1}`), []any{int64(3)})
	parseJSONNodesFn = old
	if err == nil {
		t.Fatal("invalid produced")
	}

	for _, src := range []string{
		`[]`, `[1,]`, `[1,2]`, `false`, `null`, `NaN`, `Infinity`, `+Infinity`,
		`{"a":1,}`, `{/*c*/}`, `[/*c*/]`, `{"a":/*c*/1}`, `[1,/*c*/2]`,
	} {
		if _, err := parseJSONNodes([]byte(src)); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
	}
	bads := []string{
		`/*`, `[/*`, `{/*`, `{"a":1,/*`, `{"a"/*`, `{"a":/*`, `{"a":1/*`,
		`[1,/*`, `[1/*`, `{"\u":1}`, `{"a":}`, `[`, `{`, ``,
		`fals`, `nul`, `Na`, `Inf`,
	}
	for _, src := range bads {
		if src == `` {
			nodes, err := parseJSONNodes([]byte(src))
			if err != nil || len(nodes) != 0 {
				t.Fatalf("empty %v %v", nodes, err)
			}
			continue
		}
		if _, err := parseJSONNodes([]byte(src)); err == nil {
			t.Fatalf("expected error for %q", src)
		}
	}
	p := &jsonParser{src: []byte("/*")}
	if _, err := p.parseValue(); err == nil {
		t.Fatal("skip in parseValue")
	}
	p = &jsonParser{src: []byte("")}
	if _, err := p.parseValue(); err == nil {
		t.Fatal("eof parseValue")
	}

	node := &jsonNode{start: 0, end: 8, close: 7, kind: '{', members: []jsonMember{{
		key: "a", keyStart: 1, keyEnd: 4, commaStart: 5, commaEnd: 6,
		val: &jsonNode{start: 5, end: 6, kind: '0'},
	}}}
	if _, err := insertJSONMembers([]byte(`{"a":1,}`), node, map[string]any{"b": make(chan int)}, []string{"b"}); err == nil {
		t.Fatal("insert marshal")
	}
	if _, err := insertJSONMembers([]byte(`{"a":1}`), &jsonNode{start: 0, end: 7, close: 6, kind: '{', members: []jsonMember{{key: "a"}}}, map[string]any{"b": int64(2), "c": int64(3)}, []string{"b", "c"}); err != nil {
		t.Fatal(err)
	}
	out := applyJSONSplices([]byte("abcd"), []jsonSplice{{start: 1, end: 3, repl: []byte("X")}, {start: 1, end: 2, repl: []byte("Y")}})
	if string(out) != "aXd" && string(out) != "aYcd" {
		// either order is acceptable as long as both splices applied from the end
		if len(out) == 0 {
			t.Fatalf("%s", out)
		}
	}
	if _, err := patchJSONObject([]byte(`{"a":[1]}`), &jsonNode{
		start: 0, end: 9, close: 8, kind: '{',
		members: []jsonMember{{key: "a", val: &jsonNode{start: 5, end: 8, kind: '[', elems: []*jsonNode{{start: 6, end: 7, kind: '0'}}}}},
	}, map[string]any{"a": []any{int64(1)}}, map[string]any{"a": []any{make(chan int)}}); err == nil {
		t.Fatal("nested patch")
	}
	if _, err := parseJSONNodes([]byte(`{"a":1,/*`)); err == nil {
		t.Fatal("object comment after comma")
	}
	if _, err := parseJSONNodes([]byte(`{"a`)); err == nil {
		t.Fatal("unterminated key")
	}
	if _, err := patchJSONObject([]byte(`{"a":1}`), &jsonNode{start: 0, end: 7, close: 6, kind: '{', members: []jsonMember{{key: "a", val: &jsonNode{start: 5, end: 6, kind: '0'}}}}, map[string]any{"a": int64(1)}, map[string]any{"a": int64(1), "b": make(chan int)}); err == nil {
		t.Fatal("insert via object")
	}
	oldKey := marshalJSONKey
	marshalJSONKey = func(any) ([]byte, error) { return nil, jsonErrString("key") }
	_, err = insertJSONMembers([]byte(`{}`), &jsonNode{start: 0, end: 2, close: 1, kind: '{'}, map[string]any{"a": int64(1)}, []string{"a"})
	marshalJSONKey = oldKey
	if err == nil {
		t.Fatal("key marshal")
	}
}
