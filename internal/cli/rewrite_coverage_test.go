package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/raidkon-world/tq/internal/format"
	"github.com/raidkon-world/tq/internal/libjq"
)

func TestCanRewriteAndSourceErrors(t *testing.T) {
	if canRewriteOutput(&options{slurp: true, outputFormat: format.TOML}) {
		t.Fatal("slurp")
	}
	if canRewriteOutput(&options{outputFormat: format.TOML, files: []string{"a.toml", "b.toml"}}) {
		t.Fatal("multi")
	}
	if !canRewriteOutput(&options{outputFormat: format.TOML, inputFormat: format.TOML}) {
		t.Fatal("stdin toml")
	}
	if canRewriteOutput(&options{outputFormat: format.JSON, files: []string{"a.toml"}}) {
		t.Fatal("json out")
	}
	if !canRewriteOutput(&options{outputFormat: format.YAML, files: []string{"a.yaml"}}) {
		t.Fatal("detect yaml")
	}
	if canRewriteOutput(&options{outputFormat: format.TOML, inputFormat: format.Auto, files: []string{"a.yaml"}}) {
		t.Fatal("mismatch")
	}
	code := Run([]string{"--toml-input", "--toml-output", "."}, Runtime{
		Stdin:  failReader{},
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatalf("%d", code)
	}
}

func TestRewriteRuntimeFailures(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.toml")
	_ = os.WriteFile(path, []byte("a = 1\n"), 0644)
	oldJ := jsonBytes
	jsonBytes = func(any) ([]byte, error) { return nil, errors.New("json") }
	code, _, err := runTQ(t, "", "--toml-output", ".", path)
	jsonBytes = oldJ
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "--toml-output", `1+"a"`, path)
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "--toml-output", "halt", path)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "--toml-output", "false", path)
	if code != 2 {
		t.Fatalf("non object %d %s", code, err)
	}
	var errb bytes.Buffer
	code = Run([]string{"--toml-output", ".", path}, Runtime{
		Stdin:  strings.NewReader(""),
		Stdout: failWriter{},
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatal(code)
	}
	code, _, err = runTQ(t, "", "-i", "--toml-output", "false", path)
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestInPlaceJSONProcessErrorsAndCSVWrite(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "a.json")
	_ = os.WriteFile(jsonPath, []byte(`{"a":1}`), 0644)
	code, _, err := runTQ(t, "", "-i", `1+"a"`, jsonPath)
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-i", "halt", jsonPath)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-i", "false", jsonPath)
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	csvPath := filepath.Join(dir, "a.csv")
	_ = os.WriteFile(csvPath, []byte("a,b\n1,2\n"), 0644)
	code, _, err = runTQ(t, "", "-i", ".", csvPath)
	if code != 0 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, "", "-i", "--csv-output", "1", csvPath)
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	oldW := writeInPlaceFile
	writeInPlaceFile = func(string, []byte, os.FileMode) error { return errors.New("write") }
	code, _, err = runTQ(t, "", "-i", ".", jsonPath)
	writeInPlaceFile = oldW
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	oldS := statRewriteFile
	statRewriteFile = func(string) (os.FileInfo, error) { return nil, errors.New("stat") }
	code, _, err = runTQ(t, "", "-i", ".", jsonPath)
	statRewriteFile = oldS
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestResultValueAndReplaceFileHooks(t *testing.T) {
	if _, err := resultValue(libjq.Result{Text: "hi", Raw: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := resultValue(libjq.Result{Text: "{"}); err == nil {
		t.Fatal("bad json")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	if err := replaceFile(path, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	oldC := inplaceCreateTemp
	inplaceCreateTemp = func(string, string) (*os.File, error) { return nil, errors.New("tmp") }
	if err := replaceFile(path, []byte("y"), 0644); err == nil {
		t.Fatal("tmp")
	}
	inplaceCreateTemp = oldC
	oldW := inplaceWrite
	inplaceWrite = func(*os.File, []byte) (int, error) { return 0, errors.New("write") }
	if err := replaceFile(path, []byte("y"), 0644); err == nil {
		t.Fatal("write")
	}
	inplaceWrite = oldW
	oldH := inplaceChmod
	inplaceChmod = func(*os.File, os.FileMode) error { return errors.New("chmod") }
	if err := replaceFile(path, []byte("y"), 0644); err == nil {
		t.Fatal("chmod")
	}
	inplaceChmod = oldH
	oldCl := inplaceClose
	inplaceClose = func(*os.File) error { return errors.New("close") }
	if err := replaceFile(path, []byte("y"), 0644); err == nil {
		t.Fatal("close")
	}
	inplaceClose = oldCl
	calls := 0
	oldR := inplaceRename
	inplaceRename = func(oldpath, newpath string) error {
		calls++
		if calls == 1 {
			return errors.New("rename")
		}
		return os.Rename(oldpath, newpath)
	}
	if err := replaceFile(path, []byte("z"), 0644); err != nil {
		t.Fatal(err)
	}
	inplaceRename = oldR
	oldRm := inplaceRemove
	inplaceRename = func(string, string) error { return errors.New("rename") }
	inplaceRemove = func(string) error { return errors.New("remove") }
	if err := replaceFile(path, []byte("q"), 0644); err == nil {
		t.Fatal("remove fail")
	}
	inplaceRemove = oldRm
	calls = 0
	inplaceRename = func(oldpath, newpath string) error {
		calls++
		return errors.New("rename")
	}
	if err := replaceFile(path, []byte("q"), 0644); err == nil {
		t.Fatal("second rename")
	}
	inplaceRename = oldR
}

func TestRewriteExplicitInputFormatAndHaltMessage(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.txt")
	_ = os.WriteFile(path, []byte("# c\nport = 1\n"), 0644)
	code, out, err := runTQ(t, "", "--toml-input", "--toml-output", ".port = 2", path)
	if code != 0 || !strings.Contains(out, "# c") || !strings.Contains(out, "port = 2") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, "", "-i", "--toml-input", ".port = 3", path)
	if code != 0 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, "", "--toml-output", `halt_error("x")`, path)
	if code == 0 {
		t.Fatal("halt_error")
	}
	jsonPath := filepath.Join(dir, "a.json")
	_ = os.WriteFile(jsonPath, []byte(`1`), 0644)
	code, _, haltErr := runTQ(t, "", "-i", `halt_error("x")`, jsonPath)
	if code == 0 {
		t.Fatal(haltErr)
	}
	if _, _, srcErr := rewriteSource(&options{files: []string{filepath.Join(dir, "missing.toml")}}, Runtime{}); srcErr == nil {
		t.Fatal("missing")
	}
	kind, data, srcErr := rewriteSource(&options{inputFormat: format.TOML}, Runtime{Stdin: strings.NewReader("a=1\n")})
	if srcErr != nil || kind != format.TOML || string(data) != "a=1\n" {
		t.Fatalf("%s %s %v", kind, data, srcErr)
	}
	kind, _, srcErr = rewriteSource(&options{}, Runtime{Stdin: strings.NewReader("1")})
	if srcErr != nil || kind != format.JSON {
		t.Fatalf("%s %v", kind, srcErr)
	}
	oldM := marshalResult
	marshalResult = func(any) ([]byte, error) { return nil, errors.New("marshal") }
	if _, err := resultValue(libjq.Result{Text: "hi", Raw: true}); err == nil {
		t.Fatal("marshal")
	}
	marshalResult = oldM
	dir2 := t.TempDir()
	path2 := filepath.Join(dir2, "a.toml")
	_ = os.WriteFile(path2, []byte("a = 1\n"), 0644)
	oldU := unmarshalResult
	unmarshalResult = func([]byte, any) error { return errors.New("unmarshal") }
	code, _, err = runTQ(t, "", "--toml-output", ".", path2)
	unmarshalResult = oldU
	if code != 2 {
		t.Fatalf("unmarshal %d %s", code, err)
	}
	oldS := engineStart
	engineStart = func(*libjq.Engine, string, int) error { return errors.New("start") }
	code, _, err = runTQ(t, "", "--toml-output", ".", path2)
	if code != 5 {
		t.Fatalf("start rewrite %d %s", code, err)
	}
	jsonPath2 := filepath.Join(dir2, "a.json")
	_ = os.WriteFile(jsonPath2, []byte("1"), 0644)
	code, _, err = runTQ(t, "", "-i", ".", jsonPath2)
	engineStart = oldS
	if code != 5 {
		t.Fatalf("start json %d %s", code, err)
	}
	csvBad := filepath.Join(dir2, "bad.csv")
	_ = os.WriteFile(csvBad, []byte("\"unterminated"), 0644)
	code, _, err = runTQ(t, "", "-i", ".", csvBad)
	if code != 5 {
		t.Fatalf("csv %d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-i", `"bye"|halt_error(7)`, jsonPath2)
	if code == 0 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, "", "--toml-output", `"bye"|halt_error(7)`, path2)
	if code == 0 {
		t.Fatal(err)
	}
	eng, errEng := libjq.New()
	if errEng != nil {
		t.Fatal(errEng)
	}
	defer eng.Close()
	if err := eng.Compile(".", `{"ARGS":{"positional":[],"named":{}}}`); err != nil {
		t.Fatal(err)
	}
	produced := false
	last := -1
	proc := writingProcess(eng, &options{outputFormat: format.JSON}, Runtime{Stdout: failWriter{}, Stderr: &bytes.Buffer{}}, 0, 0, &produced, &last)
	if proc("1") != 2 {
		t.Fatal("write fail")
	}
}
