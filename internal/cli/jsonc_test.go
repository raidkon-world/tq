package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raidkon-world/tq/internal/libjq"
)

func TestJSONCParsesLineAndBlockComments(t *testing.T) {
	src := "// comment\n{\"a\":1}\n"
	code, out, err := runTQ(t, src, "-c", ".")
	if code != 0 || strings.TrimSpace(out) != `{"a":1}` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "/* c */ {\"a\":1}", "-c", ".")
	if code != 0 || strings.TrimSpace(out) != `{"a":1}` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, "/* open", ".")
	if code != 5 || !strings.Contains(err, "parse error") {
		t.Fatalf("%d %s", code, err)
	}
}

func TestJSONCFileAndStdinIdentityKeepsComments(t *testing.T) {
	src := "// keep\n{\n  \"port\": 8080 // trailing\n}\n"
	code, out, err := runTQ(t, src, ".")
	if code != 0 || out != src {
		t.Fatalf("%d %q %s", code, out, err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err = runTQ(t, "", ".", path)
	if code != 0 || out != src {
		t.Fatalf("%d %q %s", code, out, err)
	}
}

func TestJSONCRewriteAndInPlaceKeepComments(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	src := "// keep this comment\n{\n  // port comment\n  \"port\": 8080, // trailing\n  \"host\": \"localhost\"\n}\n"
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err := runTQ(t, "", ".port = 9090", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	for _, want := range []string{"// keep this comment", "// port comment", "9090", "// trailing", `"host": "localhost"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	code, _, err = runTQ(t, "", "-i", ".port = 9090", path)
	if code != 0 {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	for _, want := range []string{"// keep this comment", "// port comment", "9090", "// trailing"} {
		if !strings.Contains(string(got), want) {
			t.Fatalf("inplace missing %q in:\n%s", want, got)
		}
	}
}

func TestPlainJSONStillPrettyPrints(t *testing.T) {
	code, out, err := runTQ(t, `{"b":1,"a":2}`, ".")
	if code != 0 || !strings.Contains(out, "\n") || !strings.Contains(out, `"b"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
}

func TestJSONCCompactAndSlurpDropRewrite(t *testing.T) {
	src := "// c\n{\"a\":1}\n{\"a\":2}\n"
	code, out, err := runTQ(t, src, "-c", ".")
	if code != 0 || out != "{\"a\":1}\n{\"a\":2}\n" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, src, "-c", "-s", ".")
	if code != 0 || !strings.Contains(out, `"a":1`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
}

func TestJSONCInPlaceLeavesFileOnError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.json")
	src := []byte("// keep\n{\"port\":8080}\n")
	if err := os.WriteFile(path, src, 0644); err != nil {
		t.Fatal(err)
	}
	code, _, _ := runTQ(t, "", "-i", `1+"a"`, path)
	if code != 5 {
		t.Fatal(code)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(src) {
		t.Fatalf("changed: %s", got)
	}
}

func TestJSONCNullInputAndFilename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.json")
	if err := os.WriteFile(path, []byte("// c\n1\n2\n"), 0644); err != nil {
		t.Fatal(err)
	}
	code, out, err := runTQ(t, "", "-n", "-c", "[inputs]", path)
	if code != 0 || strings.TrimSpace(out) != "[1,2]" {
		t.Fatalf("%d %q %s", code, out, err)
	}
}

func TestHelpMentionsJSONC(t *testing.T) {
	code, out, _ := runTQ(t, "", "--help")
	if code != 0 || !strings.Contains(out, "JSONC") {
		t.Fatalf("%d %s", code, out)
	}
}

func TestJSONCRewriteRuntimeErrorAndFlags(t *testing.T) {
	src := "// c\n{\"a\":1}\n"
	code, _, err := runTQ(t, src, `1+"a"`)
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, out, err := runTQ(t, src, "--yaml-output", ".")
	if code != 0 || !strings.Contains(out, "a:") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	dir := t.TempDir()
	a := filepath.Join(dir, "a.json")
	b := filepath.Join(dir, "b.json")
	_ = os.WriteFile(a, []byte("// a\n1\n"), 0644)
	_ = os.WriteFile(b, []byte("// b\n2\n"), 0644)
	code, out, err = runTQ(t, "", "-c", ".", a, b)
	if code != 0 || out != "1\n2\n" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	if jsonRewriteWanted(&options{files: []string{"a.json", "b.json"}, outputFormat: "json", inputFormat: "json"}) {
		t.Fatal("multi")
	}
	if jsonRewriteWanted(&options{outputFormat: "yaml", inputFormat: "json"}) {
		t.Fatal("yaml out")
	}
}

func TestJSONCCompatParseAndTempErrors(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("/* open"), 0644)
	code, _, err := runTQ(t, "", "-c", ".", bad)
	if code != 5 || !strings.Contains(err, "parse error") {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "/* open", "-c", ".")
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	good := filepath.Join(dir, "good.json")
	_ = os.WriteFile(good, []byte("// c\n{\"a\":1}\n"), 0644)
	oldC := createTemp
	createTemp = func(string, string) (*os.File, error) { return nil, os.ErrPermission }
	code, _, err = runTQ(t, "", "-c", ".", good)
	createTemp = oldC
	if code != 5 {
		t.Fatalf("temp %d %s", code, err)
	}
	createTemp = func(dir, pattern string) (*os.File, error) {
		f, err := os.CreateTemp(dir, pattern)
		if err != nil {
			return nil, err
		}
		f.Close()
		return f, nil
	}
	code, _, err = runTQ(t, "", "-c", ".", good)
	createTemp = oldC
	if code != 5 {
		t.Fatalf("write %d %s", code, err)
	}
	_ = stripJSONCommentsOrSame([]byte("/*"))
	code, out, err := runTQ(t, "// c\n1\n", "-n", "-c", "1")
	if code != 0 || strings.TrimSpace(out) != "1" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, "/*", "-n", "-c", "[inputs]")
	_ = code
	_ = err
	code, _, err = runTQ(t, "", "-i", "-c", ".a = 2", good)
	if code != 0 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, "", "-i", ".", bad)
	if code != 5 {
		t.Fatalf("inplace bad %d %s", code, err)
	}
}

func TestProcessJSONCompatDirectReadError(t *testing.T) {
	eng, err := libjq.New()
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	code := processJSONCompat(eng, &options{}, Runtime{Stdin: failReader{}, Stderr: &strings.Builder{}, Stdout: &strings.Builder{}}, func(string) int { return 0 })
	if code != 2 {
		t.Fatalf("%d", code)
	}
}
