package format

import (
	"strings"
	"testing"
)

func TestStripJSONCommentsLineAndBlock(t *testing.T) {
	src := []byte("// head\n{\"a\":1, /* mid */ \"b\":\"http://x\"}\n/* tail\nstill */\n")
	out, found, err := StripJSONComments(src)
	if err != nil || !found {
		t.Fatalf("%v %v", found, err)
	}
	if strings.Contains(string(out), "head") || strings.Contains(string(out), "mid") || strings.Contains(string(out), "tail") {
		t.Fatalf("comments remain: %q", out)
	}
	if !strings.Contains(string(out), `"http://x"`) {
		t.Fatalf("string damaged: %q", out)
	}
	if strings.Count(string(out), "\n") != strings.Count(string(src), "\n") {
		t.Fatalf("newlines changed: %q", out)
	}
	vals, err := Decode(JSON, src, DefaultOptions())
	if err != nil || len(vals) != 1 {
		t.Fatalf("%v %v", vals, err)
	}
}

func TestStripJSONCommentsKeepsEscapesAndSlashSlashInStrings(t *testing.T) {
	src := []byte(`{"u":"http://example.com","q":"a\"//b","p":"/*no*/"}`)
	out, found, err := StripJSONComments(src)
	if err != nil || found {
		t.Fatalf("%q %v %v", out, found, err)
	}
	if string(out) != string(src) {
		t.Fatalf("changed: %q", out)
	}
}

func TestStripJSONCommentsErrors(t *testing.T) {
	if _, _, err := StripJSONComments([]byte("/* open")); err == nil {
		t.Fatal("unterminated block")
	}
	if _, _, err := StripJSONComments([]byte(`{"a":"unterminated`)); err == nil {
		t.Fatal("unterminated string")
	}
	if _, _, err := StripJSONComments([]byte(`{"a":"bad\`)); err == nil {
		t.Fatal("escape at eof")
	}
	if _, err := HasJSONComments([]byte("/*")); err == nil {
		t.Fatal("has comments error")
	}
	found, err := HasJSONComments([]byte(`{"a":1}`))
	if err != nil || found {
		t.Fatal("plain json")
	}
}

func TestDecodeJSONCAndSpecials(t *testing.T) {
	vals, err := Decode(JSON, []byte("// c\n{\"n\": NaN, \"i\": Infinity, \"j\": -Infinity, \"k\": +NaN}\n"), DefaultOptions())
	if err != nil || len(vals) != 1 {
		t.Fatalf("%v %v", vals, err)
	}
	obj := vals[0].(map[string]any)
	if obj["n"] != nil || obj["i"] != nil {
		t.Fatalf("%v", obj)
	}
	vals, err = Decode(JSON, []byte(`{"s":"NaN"}`), DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if vals[0].(map[string]any)["s"] != "NaN" {
		t.Fatal(vals)
	}
	if _, err := Decode(JSON, []byte("/*"), DefaultOptions()); err == nil {
		t.Fatal("bad comment")
	}
}

func TestStripJSONCommentsCRLFAndEOFLineComment(t *testing.T) {
	src := []byte("{\"a\":1} // eof")
	out, found, err := StripJSONComments(src)
	if err != nil || !found {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "eof") {
		t.Fatalf("%q", out)
	}
	src = []byte("// c\r\n{\"a\":1}\r\n")
	out, found, err = StripJSONComments(src)
	if err != nil || !found || !strings.Contains(string(out), "\r\n") {
		t.Fatalf("%q %v", out, err)
	}
}

func TestJSONSpecialTokenBoundaries(t *testing.T) {
	if _, n := jsonSpecialToken([]byte("NaN")); n != 3 {
		t.Fatal(n)
	}
	if _, n := jsonSpecialToken([]byte("NaNs")); n != 0 {
		t.Fatal("identifier")
	}
	if _, n := jsonSpecialToken([]byte("null")); n != 0 {
		t.Fatal("null")
	}
	got := replaceJSONSpecials([]byte(`{"a":"NaN", "b": NaN}`))
	if !strings.Contains(string(got), `"NaN"`) || !strings.Contains(string(got), "null") {
		t.Fatalf("%s", got)
	}
	got = replaceJSONSpecials([]byte(`"unterminated`))
	if string(got) != `"unterminated` {
		t.Fatalf("%s", got)
	}
}

func TestSkipJSONStringExpected(t *testing.T) {
	if _, err := skipJSONString([]byte("x"), 0); err == nil {
		t.Fatal("expected string")
	}
}
