package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runTQ(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, Runtime{
		Stdin:  strings.NewReader(stdin),
		Stdout: &out,
		Stderr: &errb,
		Args0:  "tq",
		IsTTY:  func() bool { return false },
		Environ: func() []string {
			return []string{"JQ_COLORS=0;31:0;32:0;33:0;34:0;35:0;36:0;37"}
		},
	})
	return code, out.String(), errb.String()
}

func TestHelpVersionAndUsage(t *testing.T) {
	code, out, _ := runTQ(t, "", "--help")
	if code != 0 || !strings.Contains(out, "Usage:") {
		t.Fatalf("%d %s", code, out)
	}
	code, out, _ = runTQ(t, "", "-h")
	if code != 0 || !strings.Contains(out, "-h, --help") {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "", "-V")
	if code != 0 || !strings.Contains(out, "tq-") {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "", "--version")
	if code != 0 || !strings.Contains(out, "jq-") {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "", "--build-configuration")
	if code != 0 || !strings.Contains(out, "libjq") {
		t.Fatal(out)
	}
	code, _, err := runTQ(t, "", "--nope")
	if code != 2 || !strings.Contains(err, "Unknown option") {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, "", "-Q")
	if code != 2 || !strings.Contains(err, "Unknown option") {
		t.Fatalf("%d %s", code, err)
	}
}

func TestJQCompatCore(t *testing.T) {
	code, out, err := runTQ(t, `{"b":1,"a":2}`, "-c", ".")
	if code != 0 || strings.TrimSpace(out) != `{"b":1,"a":2}` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, _ = runTQ(t, `[3,1,4,1,5]`, "-c", `map(select(.>2))`)
	if code != 0 || strings.TrimSpace(out) != `[3,4,5]` {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, ``, "-n", "-c", `1+2`)
	if code != 0 || strings.TrimSpace(out) != "3" {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "NaN\n", "-c", ".")
	if code != 0 || strings.TrimSpace(out) != "null" {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, `"hi"`, "-r", ".")
	if code != 0 || strings.TrimSpace(out) != "hi" {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, `{"b":1,"a":2}`, "-cS", ".")
	if code != 0 || strings.TrimSpace(out) != `{"a":2,"b":1}` {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, `{"b":1,"a":2}`, "-c", "keys_unsorted")
	if code != 0 || strings.TrimSpace(out) != `["b","a"]` {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "1\n2\n", "-c", "-s", ".")
	if code != 0 || strings.TrimSpace(out) != "[1,2]" {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "a\nb\n", "-R", "-c", ".")
	if code != 0 || out != "\"a\"\n\"b\"\n" {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, "a\nb\n", "-R", "-s", "-c", ".")
	if code != 0 || strings.TrimSpace(out) != `"a\nb\n"` {
		t.Fatal(out)
	}
	code, _, err = runTQ(t, `{}`, "***")
	if code != 3 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, `{}`, `1+"a"`)
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, `{`, ".")
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestFlagsAndArgs(t *testing.T) {
	code, out, err := runTQ(t, ``, "-n", "-c", "--arg", "x", "1", `$x`)
	if code != 0 || strings.TrimSpace(out) != `"1"` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, _ = runTQ(t, ``, "-n", "-c", "--argjson", "x", "1", `$x`)
	if code != 0 || strings.TrimSpace(out) != "1" {
		t.Fatal(out)
	}
	code, _, err = runTQ(t, ``, "-n", "--argjson", "x", "nope", `$x`)
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	code, out, _ = runTQ(t, ``, "-n", "-c", "--args", `$ARGS.positional`, "a", "b")
	if code != 0 || strings.TrimSpace(out) != `["a","b"]` {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, ``, "-n", "-c", "--jsonargs", `$ARGS.positional`, "1", `"x"`)
	if code != 0 || strings.TrimSpace(out) != `[1,"x"]` {
		t.Fatal(out)
	}
	code, _, err = runTQ(t, ``, "-n", "--jsonargs", `$ARGS.positional`, "nope")
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	dir := t.TempDir()
	raw := filepath.Join(dir, "r.txt")
	_ = os.WriteFile(raw, []byte("hello\n"), 0644)
	code, out, err = runTQ(t, ``, "-n", "-c", "--rawfile", "t", raw, `$t`)
	if code != 0 || strings.TrimSpace(out) != `"hello\n"` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	js := filepath.Join(dir, "s.json")
	_ = os.WriteFile(js, []byte("{\"a\":1}\n{\"b\":2}\n"), 0644)
	code, out, err = runTQ(t, ``, "-n", "-c", "--slurpfile", "t", js, `$t`)
	if code != 0 || !strings.Contains(out, `"a"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, "-n", "--slurpfile", "t", filepath.Join(dir, "missing"), `$t`)
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, ``, "-n", "--rawfile", "t", filepath.Join(dir, "missing"), `$t`)
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	prog := filepath.Join(dir, "p.jq")
	_ = os.WriteFile(prog, []byte("."), 0644)
	code, out, err = runTQ(t, `{"a":1}`, "-c", "-f", prog)
	if code != 0 || strings.TrimSpace(out) != `{"a":1}` {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, "-f")
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, ``, "-f", filepath.Join(dir, "missing.jq"))
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	code, _, err = runTQ(t, ``, "--indent")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, `{}`, "--indent", "9", ".")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, `{}`, "--indent", "x", ".")
	if code != 2 {
		t.Fatal(err)
	}
	code, out, _ = runTQ(t, `{"a":1}`, "--indent", "0", ".")
	if code != 0 || !strings.Contains(out, "{\n\"a\"") {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, `{"a":1}`, "--tab", ".")
	if code != 0 || !strings.Contains(out, "\t") {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, `{"a":1}`, "--indent", "-1", ".")
	if code != 0 || !strings.Contains(out, "\t") {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, `"µ"`, "-a", "-c", ".")
	if code != 0 || !strings.Contains(out, `\u00b5`) {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, `"a"`, "--raw-output0", ".")
	if code != 0 || out != "a\x00" {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, "\"a\"\n\"b\"\n", "-j", ".")
	if code != 0 || out != "ab" {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, `{"a":[1]}`, "-c", "--stream", ".")
	if code != 0 || !strings.Contains(out, `["a",0]`) {
		t.Fatal(out)
	}
	code, _, err = runTQ(t, `[1,x]`, "-c", "--stream-errors", ".")
	if code != 0 && code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, out, _ = runTQ(t, "\x1e{\"a\":1}\n", "-c", "--seq", ".")
	if code != 0 || !strings.Contains(out, "\x1e") {
		t.Fatalf("%q", out)
	}
	code, _, _ = runTQ(t, `{"a":1}`, "-c", "--seq", ".")
	_ = code
	code, out, _ = runTQ(t, `{"a":1}`, "-C", "-c", ".")
	if code != 0 || !strings.Contains(out, "\033") {
		t.Fatalf("%q", out)
	}
	code, out, _ = runTQ(t, `{"a":1}`, "-C", "-M", "-c", ".")
	if code != 0 || strings.Contains(out, "\033") {
		t.Fatalf("%q", out)
	}
	code, _, _ = runTQ(t, `{"a":1}`, "--unbuffered", "-c", ".")
	code, _, _ = runTQ(t, `{"a":1}`, "-b", "-c", ".")
	code, out, _ = runTQ(t, ``, "-n", "-c", "--", ".")
	if strings.TrimSpace(out) != "null" && code != 0 {
		t.Fatal(out)
	}
}

func TestExitStatusHaltAndFiles(t *testing.T) {
	code, _, _ := runTQ(t, "true\n", "-e", ".")
	if code != 0 {
		t.Fatal(code)
	}
	code, _, _ = runTQ(t, "null\n", "-e", ".")
	if code != 1 {
		t.Fatal(code)
	}
	code, _, _ = runTQ(t, "false\n", "-e", ".")
	if code != 1 {
		t.Fatal(code)
	}
	code, _, _ = runTQ(t, ``, "-n", "-e", "empty")
	if code != 4 {
		t.Fatal(code)
	}
	code, _, _ = runTQ(t, ``, "-n", "halt")
	if code != 0 {
		t.Fatal(code)
	}
	code, _, err := runTQ(t, ``, "-n", `"x"|halt_error(7)`)
	if code != 7 || !strings.Contains(err, "x") {
		t.Fatalf("%d %s", code, err)
	}
	dir := t.TempDir()
	a := filepath.Join(dir, "a.json")
	b := filepath.Join(dir, "b.json")
	_ = os.WriteFile(a, []byte(`{"a":1}`), 0644)
	_ = os.WriteFile(b, []byte(`{"b":2}`), 0644)
	code, out, err := runTQ(t, ``, "-c", ".", a, b)
	if code != 0 || out != "{\"a\":1}\n{\"b\":2}\n" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, _ = runTQ(t, ``, "-c", "-s", ".", a, b)
	if code != 0 || !strings.Contains(out, `"a"`) {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, ``, "-c", "input_filename", a)
	if code != 0 || !strings.Contains(out, "a.json") {
		t.Fatal(out)
	}
	code, out, _ = runTQ(t, "1\n2\n", "-n", "-c", "[inputs]")
	if code != 0 || strings.TrimSpace(out) != "[1,2]" {
		t.Fatalf("%q", out)
	}
	code, _, err = runTQ(t, ``, ".", filepath.Join(dir, "missing.json"))
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
	lib := filepath.Join(dir, "lib")
	_ = os.Mkdir(lib, 0755)
	_ = os.WriteFile(filepath.Join(lib, "mymod.jq"), []byte("def foo: 42;\n"), 0644)
	code, out, err = runTQ(t, ``, "-n", "-c", "-L", lib, `include "mymod"; foo`)
	if code != 0 || strings.TrimSpace(out) != "42" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, ``, "-n", "-c", "-L"+lib, `include "mymod"; foo`)
	if code != 0 || strings.TrimSpace(out) != "42" {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, ``, "-L")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, ``, "--library-path")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, ``, "--arg", "x")
	if code != 2 {
		t.Fatal(err)
	}
}

func TestFormats(t *testing.T) {
	dir := t.TempDir()
	toml := filepath.Join(dir, "a.toml")
	yaml := filepath.Join(dir, "a.yaml")
	csv := filepath.Join(dir, "a.csv")
	_ = os.WriteFile(toml, []byte("name = \"tq\"\nvals = [1, 2]\n"), 0644)
	_ = os.WriteFile(yaml, []byte("name: tq\nvals: [1, 2]\n"), 0644)
	_ = os.WriteFile(csv, []byte("a,b\n1,2\n"), 0644)

	code, out, err := runTQ(t, ``, "-c", ".", toml)
	if code != 0 || !strings.Contains(out, `"name":"tq"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, ``, "-c", ".", yaml)
	if code != 0 || !strings.Contains(out, `"name":"tq"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, ``, "-c", ".", csv)
	if code != 0 || !strings.Contains(out, `"a":"1"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "name = \"x\"\n", "-c", "--toml-input", ".")
	if code != 0 || !strings.Contains(out, `"name":"x"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "name: x\n", "-c", "--yaml-input", ".")
	if code != 0 || !strings.Contains(out, `"name":"x"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "a,b\n1,2\n", "-c", "--csv-input", ".")
	if code != 0 || !strings.Contains(out, `"a":"1"`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, "1,2\n3,4\n", "-c", "--csv-input", "--csv-no-header", ".")
	if code != 0 || !strings.Contains(out, `["1","2"]`) {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, `{"a":1}`, "--yaml-output", ".")
	if code != 0 || !strings.Contains(out, "a:") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, `{"a":1}`, "--toml-output", ".")
	if code != 0 || !strings.Contains(out, "a") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, `[{"a":1}]`, "--csv-output", ".")
	if code != 0 || !strings.Contains(out, "a") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, out, err = runTQ(t, `{"a":1}`, "--output-format", "yaml", ".")
	if code != 0 || !strings.Contains(out, "a:") {
		t.Fatalf("%d %q %s", code, out, err)
	}
	code, _, err = runTQ(t, `{"a":1}`, "--output-format", "xml", ".")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, `{"a":1}`, "--input-format", "xml", ".")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, `{"a":1}`, "--output-format", "auto", ".")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, "=\n", "--toml-input", ".")
	if code != 5 {
		t.Fatalf("%d %s", code, err)
	}
	code, out, err = runTQ(t, "name: x\n", "-c", "--input-format", "yaml", "-s", ".")
	if code != 0 {
		t.Fatalf("%d %s", code, err)
	}
	code, out, err = runTQ(t, ``, "-c", "--input-format", "json", ".", toml)
	_ = code
	_ = out
	code, _, err = runTQ(t, ``, "--output-format")
	if code != 2 {
		t.Fatal(err)
	}
	code, _, err = runTQ(t, ``, "--input-format")
	if code != 2 {
		t.Fatal(err)
	}
	code, out, _ = runTQ(t, `"hi"`, "-r", "--yaml-output", ".")
	if code != 0 {
		t.Fatal(out)
	}
	code, _, err = runTQ(t, `1`, "--toml-output", ".")
	if code != 2 {
		t.Fatalf("%d %s", code, err)
	}
}

func TestRunTestsAndDefaults(t *testing.T) {
	dir := t.TempDir()
	tf := filepath.Join(dir, "t.test")
	_ = os.WriteFile(tf, []byte(".\n1\n1\n\n"), 0644)
	code, _, _ := runTQ(t, ``, "--run-tests", tf)
	if code != 0 {
		t.Fatal(code)
	}
	code, out, _ := runTQ(t, `{"z":1}`, "-c")
	if code != 0 || strings.TrimSpace(out) != `{"z":1}` {
		t.Fatal(out)
	}
	var errb bytes.Buffer
	tty, err := os.Open("/dev/tty")
	if err == nil {
		defer tty.Close()
		code = Run(nil, Runtime{
			Stdin:  tty,
			Stdout: tty,
			Stderr: &errb,
			IsTTY:  func() bool { return true },
			Environ: func() []string {
				return []string{"NO_COLOR=1"}
			},
		})
		if code != 2 {
			t.Fatalf("tty help %d %s", code, errb.String())
		}
	} else {
		_ = shortHelp()
		_ = stdinTTY(os.Stdin)
	}
	code, _, _ = runTQ(t, `1`, "-c", "--debug-trace", ".")
	_ = code
	code, _, _ = runTQ(t, `1`, "-c", "--debug-trace=all", ".")
	code, _, _ = runTQ(t, ``, "-n", "--debug-dump-disasm", "1")
	code, out, _ = runTQ(t, `"a"`, "-r", "-a", ".")
	_ = out
	code, _, _ = runTQ(t, "1\n", "-R", "-c", ".", )
}

func TestIsTerminalAndFlush(t *testing.T) {
	if isTerminal(&bytes.Buffer{}) {
		t.Fatal("buffer")
	}
	f, err := os.CreateTemp(t.TempDir(), "x")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_ = isTerminal(f)
	_ = stdinTTY(strings.NewReader(""))
	_ = stdinTTY(f)
	flush(&bytes.Buffer{})
	flush(f)
	if abs(-3) != 3 || abs(2) != 2 {
		t.Fatal("abs")
	}
	if envValue([]string{"A=1"}, "B") != "" {
		t.Fatal("env")
	}
}

func TestParseLongMissing(t *testing.T) {
	if _, err := parseArgs([]string{"--argjson", "x"}); err == nil {
		t.Fatal("argjson")
	}
	if _, err := parseArgs([]string{"--slurpfile"}); err == nil {
		t.Fatal("slurpfile")
	}
	opt, err := parseArgs([]string{"-rcn", "1"})
	if err != nil || !opt.rawOut || !opt.compact || !opt.nullIn {
		t.Fatalf("%+v %v", opt, err)
	}
	if isOptish("-") || isOptish("a") || !isOptish("--") || !isOptish("-c") {
		t.Fatal("optish")
	}
}
