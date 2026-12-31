package format

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

func TestParseKind(t *testing.T) {
	cases := map[string]Kind{
		"": Auto, "auto": Auto, "json": JSON, "toml": TOML, "yaml": YAML, "yml": YAML, "csv": CSV,
	}
	for in, want := range cases {
		got, err := ParseKind(in)
		if err != nil || got != want {
			t.Fatalf("%q: got %q %v", in, got, err)
		}
	}
	if _, err := ParseKind("xml"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDetect(t *testing.T) {
	if Detect("a.toml", Auto) != TOML {
		t.Fatal("toml")
	}
	if Detect("a.YAML", Auto) != YAML {
		t.Fatal("yaml")
	}
	if Detect("a.yml", Auto) != YAML {
		t.Fatal("yml")
	}
	if Detect("a.csv", Auto) != CSV {
		t.Fatal("csv")
	}
	if Detect("a.json", Auto) != JSON {
		t.Fatal("json")
	}
	if Detect("a.toml", JSON) != JSON {
		t.Fatal("fallback")
	}
	if Detect("-", Auto) != JSON {
		t.Fatal("stdin")
	}
}

func TestDecodeEncodeJSON(t *testing.T) {
	vals, err := Decode(JSON, []byte(`{"a":1} 2`), DefaultOptions())
	if err != nil || len(vals) != 2 {
		t.Fatalf("%v %v", vals, err)
	}
	if _, err := Decode(JSON, []byte(`{`), DefaultOptions()); err == nil {
		t.Fatal("bad json")
	}
	out, err := Encode(JSON, vals, DefaultOptions())
	if err != nil || !strings.Contains(string(out), `"a"`) {
		t.Fatalf("%s %v", out, err)
	}
	if _, err := Encode(JSON, []any{make(chan int)}, DefaultOptions()); err == nil {
		t.Fatal("encode error")
	}
}

func TestTOML(t *testing.T) {
	vals, err := Decode(TOML, []byte("n = 1\n[t]\nx = 2\n"), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	out, err := Encode(TOML, []any{vals[0]}, DefaultOptions())
	if err != nil || !strings.Contains(string(out), "n") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err := Decode(TOML, []byte("n = "), DefaultOptions()); err == nil {
		t.Fatal("bad toml")
	}
	if _, err := Encode(TOML, []any{1}, DefaultOptions()); err == nil {
		t.Fatal("toml needs object")
	}
	empty, err := Encode(TOML, nil, DefaultOptions())
	if err != nil || empty != nil {
		t.Fatal(err)
	}
	two, err := Encode(TOML, []any{map[string]any{"a": int64(1)}, map[string]any{"b": int64(2)}}, DefaultOptions())
	if err != nil || !strings.Contains(string(two), "b") {
		t.Fatalf("%s %v", two, err)
	}
}

func TestYAML(t *testing.T) {
	vals, err := Decode(YAML, []byte("a: 1\n---\nb: 2\n"), DefaultOptions())
	if err != nil || len(vals) != 2 {
		t.Fatalf("%v %v", vals, err)
	}
	out, err := Encode(YAML, vals, DefaultOptions())
	if err != nil || !strings.Contains(string(out), "a:") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err := Decode(YAML, []byte(":\n  -"), DefaultOptions()); err == nil {
		t.Fatal("bad yaml")
	}
	nested, err := Decode(YAML, []byte("k: [1, {x: 2}]\n"), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Encode(YAML, nested, DefaultOptions()); err != nil {
		t.Fatal(err)
	}
}

func TestCSV(t *testing.T) {
	vals, err := Decode(CSV, []byte("a,b\n1,2\n3\n"), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	rows := vals[0].([]any)
	if len(rows) != 2 {
		t.Fatalf("%v", rows)
	}
	empty, err := Decode(CSV, []byte(""), DefaultOptions())
	if err != nil || len(empty[0].([]any)) != 0 {
		t.Fatalf("%v %v", empty, err)
	}
	raw, err := Decode(CSV, []byte("1,2\n3,4\n"), Options{CSVHeader: false})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(CSV, []byte("\"unterminated"), DefaultOptions()); err == nil {
		t.Fatal("bad csv")
	}
	out, err := Encode(CSV, vals, DefaultOptions())
	if err != nil || !strings.Contains(string(out), "a") {
		t.Fatalf("%s %v", out, err)
	}
	out, err = Encode(CSV, raw, Options{CSVHeader: false})
	if err != nil || !strings.Contains(string(out), "1,2") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err := Encode(CSV, []any{map[string]any{"a": 1}}, DefaultOptions()); err == nil {
		t.Fatal("csv needs array")
	}
	emptyOut, err := Encode(CSV, nil, DefaultOptions())
	if err != nil || emptyOut != nil {
		t.Fatal(err)
	}
	emptyArr, err := Encode(CSV, []any{[]any{}}, DefaultOptions())
	if err != nil || len(emptyArr) != 0 {
		t.Fatalf("%q %v", emptyArr, err)
	}
	mixed, err := Encode(CSV, []any{[]any{[]any{"x"}, "y", 3, true, nil, jsonNum()}}, Options{CSVHeader: false})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mixed), "x") {
		t.Fatal(string(mixed))
	}
	objs, err := Encode(CSV, []any{[]any{map[string]any{"z": 1}, "nope"}}, DefaultOptions())
	if err == nil && objs != nil {
		// first element object triggers object mode, second fails
	}
	if _, err := Encode(CSV, []any{[]any{map[string]any{"z": 1}, "nope"}}, DefaultOptions()); err == nil {
		t.Fatal("mixed csv")
	}
}

func jsonNum() any { return stringify(nil) }

func TestNormalizeAndHelpers(t *testing.T) {
	if normalize(map[any]any{1: "a"}).(map[string]any)["1"] != "a" {
		t.Fatal("map keys")
	}
	got := normalize([]map[string]any{{"k": 1}}).([]any)
	if got[0].(map[string]any)["k"] != 1 {
		t.Fatal("array of maps")
	}
	ts := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if normalize(ts).(string) == "" {
		t.Fatal("time")
	}
	if stringify(false) != "false" || stringify(true) != "true" {
		t.Fatal("bool")
	}
	if stringify([]int{1}) == "" {
		t.Fatal("marshal")
	}
	b, err := JSONBytes(map[string]any{"t": ts})
	if err != nil || !strings.Contains(string(b), "2020") {
		t.Fatalf("%s %v", b, err)
	}
	if _, err := JSONBytes(make(chan int)); err == nil {
		t.Fatal("jsonbytes")
	}
	if _, err := Decode("xml", nil, DefaultOptions()); err == nil {
		t.Fatal("decode kind")
	}
	if _, err := Encode("xml", nil, DefaultOptions()); err == nil {
		t.Fatal("encode kind")
	}
	if _, err := Encode(Auto, []any{1}, DefaultOptions()); err != nil {
		t.Fatal(err)
	}
	if _, err := Decode("", []byte("1"), DefaultOptions()); err != nil {
		t.Fatal(err)
	}
	if _, err := Encode(CSV, []any{[]any{map[string]any{"a": 1}}}, DefaultOptions()); err != nil {
		t.Fatal(err)
	}
}

func TestYAMLEncodeError(t *testing.T) {
	if _, err := Encode(YAML, []any{make(chan int)}, DefaultOptions()); err == nil {
		t.Fatal("yaml encode")
	}
}

func TestTOMLEncodeError(t *testing.T) {
	if _, err := Encode(TOML, []any{map[string]any{"bad": make(chan int)}}, DefaultOptions()); err == nil {
		t.Fatal("toml encode")
	}
}

func TestEncodeHookErrors(t *testing.T) {
	oldE, oldC, oldW := yamlEncode, yamlClose, csvWriteAll
	defer func() { yamlEncode, yamlClose, csvWriteAll = oldE, oldC, oldW }()
	yamlEncode = func(enc *yaml.Encoder, v any) error { return errString("enc") }
	if _, err := Encode(YAML, []any{1}, DefaultOptions()); err == nil {
		t.Fatal("yaml encode hook")
	}
	yamlEncode = oldE
	yamlClose = func(enc *yaml.Encoder) error { return errString("close") }
	if _, err := Encode(YAML, []any{1}, DefaultOptions()); err == nil {
		t.Fatal("yaml close hook")
	}
	csvWriteAll = func(w *csv.Writer, rows [][]string) error { return errString("csv") }
	if _, err := Encode(CSV, []any{[]any{[]any{"a"}}}, DefaultOptions()); err == nil {
		t.Fatal("csv hook")
	}
	if stringify(jsonNumber()) != "1.5" {
		t.Fatal(stringify(jsonNumber()))
	}
	if stringify(1.5) != "1.5" {
		t.Fatal("float")
	}
	if normalize(jsonNumber()).(json.Number) != "1.5" {
		t.Fatal("number")
	}
	_ = stringify(make(chan int))
}

type errString string

func (e errString) Error() string { return string(e) }

func jsonNumber() json.Number { return json.Number("1.5") }
