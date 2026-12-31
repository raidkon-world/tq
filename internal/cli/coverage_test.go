package cli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/raidkon-world/tq/internal/format"
	"github.com/raidkon-world/tq/internal/libjq"
)

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("write fail") }

type failReader struct{}

func (failReader) Read([]byte) (int, error) { return 0, errors.New("read fail") }

func TestRuntimeDefaultsAndLongFlags(t *testing.T) {
	code := Run([]string{"-n", "-c", "1"}, Runtime{})
	if code != 0 {
		t.Fatal(code)
	}
	long := []string{
		"--slurp", "--raw-output", "--join-output", "--compact-output",
		"--color-output", "--monochrome-output", "--ascii-output", "--unbuffered",
		"--sort-keys", "--raw-input", "--null-input", "--from-file", "--binary",
		"--tab", "--seq", "--stream", "--stream-errors", "--exit-status",
		"--args", "--jsonargs", "--help", "--version", "--build-configuration",
		"--raw-output0",
	}
	for _, fl := range long {
		_, err := parseArgs([]string{fl})
		if fl == "--from-file" || fl == "--help" || fl == "--version" || fl == "--build-configuration" || fl == "--args" || fl == "--jsonargs" {
			if err != nil {
				t.Fatalf("%s %v", fl, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s %v", fl, err)
		}
	}
	if _, err := parseArgs([]string{"--indent", " 1"}); err == nil {
		t.Fatal("indent spaces")
	}
	if _, err := parseArgs([]string{"--indent", ""}); err == nil {
		t.Fatal("indent empty")
	}
	code, _, _ = runTQ(t, ``, "--from-file")
	if code != 2 {
		t.Fatal(code)
	}
	code, _, errb := runTQ(t, ``, "-n", "--arg", "x", "1", "--arg", "x", "2", "$x")
	_ = errb
	if code != 0 {
		t.Fatal(code)
	}
	code, out, _ := runTQ(t, `{"a":1}`, "--compact-output", "--sort-keys", ".")
	if code != 0 || !strings.Contains(out, `"a"`) {
		t.Fatal(out)
	}
}

func TestEngineAndInputFailures(t *testing.T) {
	oldE := newEngine
	newEngine = func() (*libjq.Engine, error) { return nil, errors.New("boom") }
	code, _, err := runTQ(t, `1`, ".")
	newEngine = oldE
	if code != 2 || !strings.Contains(err, "boom") {
		t.Fatalf("%d %s", code, err)
	}

	oldI := newInput
	newInput = func() (*libjq.Input, error) { return nil, errors.New("noinput") }
	code, _, err = runTQ(t, `1`, ".")
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, _ = runTQ(t, `1`, "-n", "[inputs]")
	newInput = oldI
	if code != 0 {
		t.Fatal(code)
	}

	oldR := readAll
	readAll = func(io.Reader) ([]byte, error) { return nil, errors.New("read") }
	code, _, err = runTQ(t, `1`, ".")
	readAll = oldR
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}

	oldC := createTemp
	createTemp = func(string, string) (*os.File, error) { return nil, errors.New("tmp") }
	code, _, err = runTQ(t, `1`, ".")
	createTemp = oldC
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}

	createTemp = func(dir, pattern string) (*os.File, error) {
		f, err := os.CreateTemp(dir, pattern)
		if err != nil {
			return nil, err
		}
		f.Close()
		return f, nil
	}
	code, _, err = runTQ(t, `1`, ".")
	createTemp = oldC
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}

	oldJ := jsonBytes
	jsonBytes = func(any) ([]byte, error) { return nil, errors.New("jb") }
	code, _, err = runTQ(t, "a: 1\n", "--yaml-input", ".")
	jsonBytes = oldJ
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	jsonBytes = func(any) ([]byte, error) { return nil, errors.New("jb") }
	code, _, err = runTQ(t, "a: 1\n", "--yaml-input", "-s", ".")
	jsonBytes = oldJ
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestWriteFailuresAndFormats(t *testing.T) {
	var errb bytes.Buffer
	code := Run([]string{"-c", "."}, Runtime{
		Stdin:  strings.NewReader(`{"a":1}`),
		Stdout: failWriter{},
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatalf("%d %s", code, errb.String())
	}
	code = Run([]string{"-c", "--seq", "."}, Runtime{
		Stdin:  strings.NewReader("\x1e{\"a\":1}\n"),
		Stdout: failWriter{},
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatal(code)
	}
	code = Run([]string{"--raw-output0", "."}, Runtime{
		Stdin:  strings.NewReader(`"a"`),
		Stdout: failWriter{},
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatal(code)
	}
	code = Run([]string{"-c", "."}, Runtime{
		Stdin:  strings.NewReader(`{"a":1}`),
		Stdout: failOnNewline{},
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatalf("newline write %d", code)
	}

	code, _, err := runTQ(t, "1,2\n", "--csv-input", "--csv-no-header", "-s", ".")
	if code != 0 {
		t.Fatal(err)
	}
	dir := t.TempDir()
	y1 := filepath.Join(dir, "a.yaml")
	y2 := filepath.Join(dir, "b.yaml")
	_ = os.WriteFile(y1, []byte("a: 1\n"), 0644)
	_ = os.WriteFile(y2, []byte("b: 2\n"), 0644)
	code, out, err := runTQ(t, ``, "-c", "-s", ".", y1, y2)
	if code != 0 || !strings.Contains(out, `"a"`) {
		t.Fatalf("%d %s %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, ".", filepath.Join(dir, "missing.yaml"))
	if code != 2 {
		t.Fatal(err)
	}
	code, out, _ = runTQ(t, "true\n", "-r", ".")
	if code != 0 {
		t.Fatal(out)
	}
	code, _, _ = runTQ(t, ``, "-n", "-e", `"x"|halt_error(3)`)
	code, out, _ = runTQ(t, `{"a":1}`, "-c", ".")
	_ = out

	code = Run([]string{"-c", "."}, Runtime{
		Stdin:  strings.NewReader(`1`),
		Stdout: io.Discard,
		Stderr: io.Discard,
		Args0:  "/",
		IsTTY:  func() bool { return true },
		Environ: func() []string {
			return []string{"NO_COLOR=1", "JQ_COLORS=not-a-valid-scheme"}
		},
	})
	_ = code
}

type failOnNewline struct{}

func (failOnNewline) Write(p []byte) (int, error) {
	if string(p) == "\n" {
		return 0, errors.New("nl")
	}
	return len(p), nil
}

func TestStdinDashAndRawEmpty(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "in.json")
	if err := os.WriteFile(path, []byte("{\"a\":1}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	syscall.Dup2(int(f.Fd()), 0)

	var out, errb bytes.Buffer
	code := Run([]string{"-c", "."}, Runtime{
		Stdin:  os.Stdin,
		Stdout: &out,
		Stderr: &errb,
		IsTTY:  func() bool { return false },
	})
	if code != 0 || !strings.Contains(out.String(), `"a"`) {
		t.Fatalf("%d %q %s", code, out.String(), errb.String())
	}

	code2, rawOut, _ := runTQ(t, "", "-R", "-c", ".")
	if code2 != 0 || rawOut != "" {
		t.Fatalf("%q", rawOut)
	}
	code2, rawOut, _ = runTQ(t, "abc", "-R", "-c", ".")
	if code2 != 0 || strings.TrimSpace(rawOut) != `"abc"` {
		t.Fatal(rawOut)
	}
	code2, _, err2 := runTQ(t, "a: 1\nb: 2\n", "--yaml-input", "-s", "-c", ".")
	if code2 != 0 {
		t.Fatal(err2)
	}
	code2, _, _ = runTQ(t, "\x1e\n", "-c", "--seq", ".")
	_ = code2
	code2, _, err2 = runTQ(t, `{`, "--input-format", "json", ".")
	_ = code2
	_ = err2

	closed, _ := os.CreateTemp(dir, "c")
	closed.Close()
	_ = isTerminal(closed)
	_ = stdinTTY(closed)

}

func TestRemainingBranches(t *testing.T) {
	old := stdinIsTTY
	stdinIsTTY = func(io.Reader) bool { return true }
	var errb bytes.Buffer
	code := Run(nil, Runtime{
		Stdin:  strings.NewReader(""),
		Stdout: io.Discard,
		Stderr: &errb,
		IsTTY:  func() bool { return true },
	})
	stdinIsTTY = old
	if code != 2 || !strings.Contains(errb.String(), "Usage:") {
		t.Fatalf("%d %s", code, errb.String())
	}

	code, _, err := runTQ(t, `1`, "-c", "debug")
	if code != 0 {
		t.Fatal(err)
	}

	oldJ := jsonBytes
	jsonBytes = func(any) ([]byte, error) { return []byte("{"), nil }
	code, _, err = runTQ(t, "a: 1\n", "--yaml-input", ".")
	jsonBytes = oldJ
	if code != 5 {
		t.Fatalf("start %d %s", code, err)
	}

	code, _, err = runTQ(t, "a: 1\n", "--yaml-input", `1+"a"`)
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "a: 1\n", "--yaml-input", "halt")
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}

	code, out, err := runTQ(t, `"hi"`, "-r", "--yaml-output", ".")
	if code != 0 || !strings.Contains(out, "hi") {
		t.Fatalf("%d %q %s", code, out, err)
	}

	var errb2 bytes.Buffer
	code = Run([]string{"--raw-output0", "."}, Runtime{
		Stdin:  strings.NewReader(`"a"`),
		Stdout: failOnNUL{},
		Stderr: &errb2,
		IsTTY:  func() bool { return false },
	})
	if code != 2 {
		t.Fatal(code)
	}

	dir := t.TempDir()
	p := filepath.Join(dir, "a.json")
	_ = os.WriteFile(p, []byte("1\n2\n"), 0644)
	code, out, err = runTQ(t, ``, "-n", "-c", "[inputs]", p)
	if code != 0 || strings.TrimSpace(out) != "[1,2]" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, "-n", "--library-path", dir, "1")
	if code != 0 {
		t.Fatal(err)
	}

	code = Run([]string{"-c", "."}, Runtime{
		Stdin:  failReader{},
		Stdout: io.Discard,
		Stderr: io.Discard,
		IsTTY:  func() bool { return false },
	})
	_ = code
}

type failOnNUL struct{}

func (failOnNUL) Write(p []byte) (int, error) {
	if len(p) == 1 && p[0] == 0 {
		return 0, errors.New("nul")
	}
	return len(p), nil
}

func TestWriteResultDirect(t *testing.T) {
	var out bytes.Buffer
	rt := Runtime{Stdout: &out}
	opt := &options{outputFormat: format.YAML, rawOut: true}
	if err := writeResult(rt, opt, 0, libjq.Result{Text: "hi", Raw: true}); err != nil {
		t.Fatal(err)
	}
	opt = &options{outputFormat: format.YAML}
	if err := writeResult(rt, opt, 0, libjq.Result{Text: "not-json"}); err == nil {
		t.Fatal("expected unmarshal error")
	}
}

func TestCollectRawFilesAndNullToml(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "r.txt")
	_ = os.WriteFile(p, []byte("x\ny\n"), 0644)
	code, out, err := runTQ(t, ``, "-R", "-c", ".", p)
	if code != 0 || out != "\"x\"\n\"y\"\n" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "name = \"z\"\n", "-n", "-c", "--toml-input", ".")
	if code != 0 || strings.TrimSpace(out) != "null" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, "-n", "--yaml-input", "[inputs]")
	_ = code
	_ = err
}
