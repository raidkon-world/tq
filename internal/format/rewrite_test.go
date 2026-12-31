package format

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRewriteRejectsUnknownKind(t *testing.T) {
	if _, err := Rewrite(CSV, []byte(`a,b`), []any{[]any{"a", "b"}}); err == nil {
		t.Fatal("expected error")
	}
}

func TestTOMLRewriteIdentityKeepsComments(t *testing.T) {
	src := []byte(`# keep this comment
title = "demo"
# port comment
port = 8080 # trailing

[server]
# host comment
host = "localhost"
`)
	vals, err := Decode(TOML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Rewrite(TOML, src, vals)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(src) {
		t.Fatalf("identity rewrite changed source:\n%s", out)
	}
}

func TestTOMLRewriteUpdatesValueAndKeepsComments(t *testing.T) {
	src := []byte(`# keep this comment
title = "demo"
# port comment
port = 8080 # trailing

[server]
# host comment
host = "localhost"
`)
	vals, err := Decode(TOML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := vals[0].(map[string]any)
	obj["port"] = int64(9090)
	out, err := Rewrite(TOML, src, []any{obj})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"# keep this comment", "# port comment", "port = 9090 # trailing", "# host comment", `host = "localhost"`, `title = "demo"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "8080.0") || strings.Contains(got, "port = 8080") {
		t.Fatalf("port was not updated:\n%s", got)
	}
}

func TestTOMLRewriteNestedAndArrayTables(t *testing.T) {
	src := []byte(`name = "app"

[database]
# keep pool
pool = 5

[[servers]]
# first
ip = "10.0.0.1"

[[servers]]
ip = "10.0.0.2"
`)
	vals, err := Decode(TOML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := normalize(vals[0]).(map[string]any)
	db := obj["database"].(map[string]any)
	db["pool"] = int64(9)
	servers := obj["servers"].([]any)
	servers[1].(map[string]any)["ip"] = "10.0.0.3"
	out, err := Rewrite(TOML, src, []any{obj})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"# keep pool", "pool = 9", "# first", `ip = "10.0.0.1"`, `ip = "10.0.0.3"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestTOMLRewriteInsertDeleteAndQuotedKeys(t *testing.T) {
	src := []byte(`# title
title = "demo"
"odd.key" = 1
gone = true

[server]
host = "localhost"
`)
	vals, err := Decode(TOML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := vals[0].(map[string]any)
	delete(obj, "gone")
	obj["added"] = "yes"
	obj["server"].(map[string]any)["port"] = int64(80)
	obj["odd.key"] = int64(2)
	out, err := Rewrite(TOML, src, []any{obj})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	if strings.Contains(got, "gone") {
		t.Fatalf("deleted key remains:\n%s", got)
	}
	for _, want := range []string{"# title", `"odd.key" = 2`, `added = "yes"`, "port = 80", "[server]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestTOMLRewriteMultilineArrayInlineAndLiteral(t *testing.T) {
	src := []byte(`text = """
hello
world
"""
lit = 'raw'
arr = [
  1, # one
  2,
]
point = { x = 1, y = 2 }
when = 1979-05-27 07:32:00Z
`)
	vals, err := Decode(TOML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := normalize(vals[0]).(map[string]any)
	obj["lit"] = "cooked"
	arr := obj["arr"].([]any)
	arr[1] = int64(3)
	obj["arr"] = arr
	point := obj["point"].(map[string]any)
	point["y"] = int64(4)
	out, err := Rewrite(TOML, src, []any{obj})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{`lit = "cooked"`, "hello", "world", "# one", "1979-05-27"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestTOMLRewriteErrors(t *testing.T) {
	if _, err := Rewrite(TOML, []byte("a = 1\n"), nil); err == nil {
		t.Fatal("empty values")
	}
	if _, err := Rewrite(TOML, []byte("a = 1\n"), []any{1, 2}); err == nil {
		t.Fatal("multi values")
	}
	if _, err := Rewrite(TOML, []byte("a = 1\n"), []any{1}); err == nil {
		t.Fatal("non object")
	}
	if _, err := Rewrite(TOML, []byte("a = "), []any{map[string]any{"a": 1}}); err == nil {
		t.Fatal("bad source")
	}
	if _, err := Rewrite(TOML, []byte("a = 1\n"), []any{map[string]any{"a": nil}}); err == nil {
		t.Fatal("null")
	}
}

func TestYAMLRewriteIdentityKeepsComments(t *testing.T) {
	src := []byte(`# keep this comment
title: demo
# port comment
port: 8080 # trailing
nested:
  # inner
  host: localhost
`)
	vals, err := Decode(YAML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Rewrite(YAML, src, vals)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(src) {
		t.Fatalf("identity rewrite changed source:\n%s", out)
	}
}

func TestYAMLRewriteUpdatesValueAndKeepsComments(t *testing.T) {
	src := []byte(`# keep this comment
title: demo
# port comment
port: 8080 # trailing
nested:
  # inner
  host: localhost
`)
	vals, err := Decode(YAML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	obj := vals[0].(map[string]any)
	obj["port"] = 9090
	obj["nested"].(map[string]any)["host"] = "example"
	out, err := Rewrite(YAML, src, []any{obj})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"# keep this comment", "# port comment", "port: 9090", "# trailing", "# inner", "host: example"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestYAMLRewriteMultiDocSequenceAndInsert(t *testing.T) {
	src := []byte(`# first
a: 1
---
# second
items:
  - name: one # n
    qty: 2
`)
	vals, err := Decode(YAML, src, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	vals[0].(map[string]any)["a"] = 3
	item := vals[1].(map[string]any)["items"].([]any)[0].(map[string]any)
	item["qty"] = 8
	vals[1].(map[string]any)["extra"] = true
	out, err := Rewrite(YAML, src, vals)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"# first", "a: 3", "# second", "qty: 8", "# n", "extra: true"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestYAMLRewriteTypeChangesAndRootScalar(t *testing.T) {
	src := []byte("# doc\nvalue: 1\n")
	out, err := Rewrite(YAML, src, []any{map[string]any{"value": []any{1, 2}, "flag": false, "none": nil, "f": 1.5}})
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, want := range []string{"# doc", "flag: false", "none: null", "1.5", "- 1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	out, err = Rewrite(YAML, []byte("# s\nhello\n"), []any{"world"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "world") {
		t.Fatal(string(out))
	}
}

func TestYAMLRewriteErrorsAndFallbackShape(t *testing.T) {
	if _, err := Rewrite(YAML, []byte("a: 1\n"), nil); err == nil {
		t.Fatal("no values")
	}
	if _, err := Rewrite(YAML, []byte(":\n  -"), []any{1}); err == nil {
		t.Fatal("bad yaml")
	}
	if _, err := Rewrite(YAML, []byte("a: 1\n---\nb: 2\n"), []any{map[string]any{"a": 1}}); err == nil {
		t.Fatal("shape")
	}
	old := yamlRewriteMarshal
	yamlRewriteMarshal = func(nodes []*yaml.Node) ([]byte, error) { return nil, errString("marshal") }
	_, err := Rewrite(YAML, []byte("a: 1\n"), []any{map[string]any{"a": 2}})
	yamlRewriteMarshal = old
	if err == nil {
		t.Fatal("marshal hook")
	}
}

func TestEqualAndRestoreNumbers(t *testing.T) {
	if !valuesEqual(int64(8080), float64(8080)) {
		t.Fatal("int/float")
	}
	if valuesEqual([]any{1}, []any{1, 2}) {
		t.Fatal("len")
	}
	if valuesEqual(map[string]any{"a": 1}, map[string]any{"b": 1}) {
		t.Fatal("keys")
	}
	if !valuesEqual(map[any]any{1: "x"}, map[string]any{"1": "x"}) {
		t.Fatal("mapany")
	}
	if valuesEqual("a", "b") {
		t.Fatal("string")
	}
	if restoreNumbers(float64(3)).(int64) != 3 {
		t.Fatal("restore int")
	}
	if _, ok := restoreNumbers(float64(3.5)).(float64); !ok {
		t.Fatal("restore float")
	}
	if restoreNumbers(jsonNumber()).(float64) != 1.5 {
		t.Fatal("json number")
	}
	if formatJSONNumber(int64(4)) != "4" {
		t.Fatal(formatJSONNumber(int64(4)))
	}
	_ = canonicalize(uint64(1))
	_ = canonicalize(uint64(^uint64(0)))
	_ = canonicalize(int(1))
	_ = canonicalize(int8(1))
	_ = canonicalize(int16(1))
	_ = canonicalize(int32(1))
	_ = canonicalize(uint(1))
	_ = canonicalize(uint8(1))
	_ = canonicalize(uint16(1))
	_ = canonicalize(uint32(1))
	_ = canonicalize(float32(1.5))
	_ = canonicalize(json.Number("nope"))
}
