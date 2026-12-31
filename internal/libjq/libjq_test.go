package libjq

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEngineLifecycleAndErrors(t *testing.T) {
	if _, err := New(); err != nil {
		t.Fatal(err)
	}
	restore := forceNilAllocs(true, false, false)
	if _, err := New(); err == nil {
		t.Fatal("expected init error")
	}
	restore()

	e, err := New()
	if err != nil {
		t.Fatal(err)
	}
	e.Close()
	e.Close()
	var nilEng *Engine
	nilEng.Close()

	e, _ = New()
	defer e.Close()
	e.SetOrigin("/tmp")
	e.SetProgramOrigin(".")
	e.SetLibraryPaths(nil)
	e.SetLibraryPaths([]string{"/tmp"})
	if err := e.Compile(".", `{"ARGS":{"named":{},"positional":[]}}`); err != nil {
		t.Fatal(err)
	}
	if err := e.Compile("(", `{}`); err == nil {
		t.Fatal("compile error")
	}
	if err := e.Compile(".", `not-json`); err == nil {
		t.Fatal("bad args")
	}
}

func TestRunFilter(t *testing.T) {
	e, _ := New()
	defer e.Close()
	if err := e.Compile(".[]", `{"ARGS":{"named":{},"positional":[]}}`); err != nil {
		t.Fatal(err)
	}
	e.SetInputJSON([]string{"9"})
	if err := e.Start(`[1,2]`, 0); err != nil {
		t.Fatal(err)
	}
	var got []string
	for {
		res, ok, err := e.Next(IndentFlags(2), false, false, false)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			break
		}
		got = append(got, res.Text)
	}
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
	if err := e.Start(`"x"`, 0); err == nil {
		// start with string is valid json
	}
	if err := e.Start(`{`, 0); err == nil {
		t.Fatal("bad start")
	}
}

func TestRawAndHaltAndRuntime(t *testing.T) {
	e, _ := New()
	defer e.Close()
	_ = e.Compile(`"hi"`, `{}`)
	_ = e.Start(`null`, 0)
	res, ok, err := e.Next(0, true, false, false)
	if err != nil || !ok || !res.Raw || res.Text != "hi" {
		t.Fatalf("%+v %v %v", res, ok, err)
	}
	_ = e.Compile(`"µ"`, `{}`)
	_ = e.Start(`null`, 0)
	res, ok, err = e.Next(0, true, true, false)
	if err != nil || !ok || res.Text == "" {
		t.Fatalf("%+v %v %v", res, ok, err)
	}
	_ = e.Compile(`"a\u0000b"`, `{}`)
	_ = e.Start(`null`, 0)
	_, _, err = e.Next(0, true, false, true)
	if err == nil {
		t.Fatal("nul raw0")
	}

	_ = e.Compile(`1+"a"`, `{}`)
	_ = e.Start(`null`, 0)
	_, _, err = e.Next(0, false, false, false)
	if err == nil {
		t.Fatal("runtime")
	}
	if e.ErrorPosition() == "" {
		t.Fatal("pos")
	}

	_ = e.Compile(`halt`, `{}`)
	_ = e.Start(`null`, 0)
	_, ok, err = e.Next(0, false, false, false)
	if err != nil || ok {
		t.Fatalf("halt %v %v", ok, err)
	}
	if !e.Halted() || e.HaltExitCode() != 0 {
		t.Fatal("halt code")
	}
	if _, msg := e.HaltMessage(); msg {
		t.Fatal("halt message")
	}

	_ = e.Compile(`"bye"|halt_error(7)`, `{}`)
	_ = e.Start(`null`, 0)
	_, _, _ = e.Next(0, false, false, false)
	if e.HaltExitCode() != 7 {
		t.Fatalf("code %d", e.HaltExitCode())
	}
	if msg, ok := e.HaltMessage(); !ok || msg == "" {
		t.Fatal("halt_error message")
	}

	_ = e.Compile(`{a:1}|halt_error`, `{}`)
	_ = e.Start(`null`, 0)
	_, _, _ = e.Next(0, false, false, false)
	_, _ = e.HaltMessage()

	_ = e.Compile(`debug`, `{}`)
	_ = e.Start(`1`, 0)
	var side string
	SetSideWriter(func(s string) { side += s })
	_, _, _ = e.Next(0, false, false, false)
	SetSideWriter(nil)
	if side == "" {
		t.Fatal("debug")
	}
	_ = e.Compile(`stderr`, `{}`)
	_ = e.Start(`"z"`, 0)
	SetSideWriter(func(s string) { side += s })
	_, _, _ = e.Next(0, false, false, false)
	_ = e.Compile(`stderr`, `{}`)
	_ = e.Start(`{"a":1}`, 0)
	_, _, _ = e.Next(0, false, false, false)
	SetSideWriter(nil)

	_ = e.Compile(`[inputs]`, `{}`)
	e.SetInputJSON([]string{"1", "2"})
	_ = e.Start(`0`, 0)
	res, ok, err = e.Next(0, false, false, false)
	if err != nil || !ok {
		t.Fatal(err)
	}

	e.BindInput(nil)
	e.SetInputJSON(nil)
}

func TestParserAndJSON(t *testing.T) {
	restore := forceNilAllocs(false, true, false)
	if _, err := NewParser(0); err == nil {
		t.Fatal("parser nil")
	}
	restore()

	p, err := NewParser(0)
	if err != nil {
		t.Fatal(err)
	}
	p.Feed([]byte(`{"a":1} 2`), true)
	v, err, ok := p.Next()
	if err != nil || !ok || v == "" {
		t.Fatal(v, err, ok)
	}
	v, err, ok = p.Next()
	if err != nil || !ok {
		t.Fatal(v, err, ok)
	}
	_, _, ok = p.Next()
	if ok {
		t.Fatal("eof")
	}
	p.Close()
	p.Close()
	var np *Parser
	np.Close()

	p, _ = NewParser(0)
	p.Feed(nil, true)
	_, _, _ = p.Next()
	p.Close()

	p, _ = NewParser(0)
	p.Feed([]byte(`{`), true)
	_, err, ok = p.Next()
	if err == nil || !ok {
		t.Fatal("parse error")
	}
	p.Close()

	if _, err := ParseJSON(`{"a":1}`); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseJSON(`{`); err == nil {
		t.Fatal("bad parse")
	}
	if _, err := DumpJSON(`{"b":1,"a":2}`, PrintSorted|IndentFlags(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := DumpJSON(`{`, 0); err == nil {
		t.Fatal("bad dump")
	}
	if IndentFlags(-1)&PrintTab == 0 || IndentFlags(9)&PrintTab == 0 {
		t.Fatal("indent")
	}
	if Version() != "1.8.1" {
		t.Fatal(Version())
	}
	_ = SetColors("")
	_ = SetColors("0;31:0;32:0;33:0;34:0;35:0;36:0;37")
}

func TestInputAndFiles(t *testing.T) {
	restore := forceNilAllocs(false, false, true)
	if _, err := NewInput(); err == nil {
		t.Fatal("input nil")
	}
	restore()

	dir := t.TempDir()
	path := filepath.Join(dir, "a.json")
	if err := os.WriteFile(path, []byte("{\"a\":1}\n{\"b\":2}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	in, err := NewInput()
	if err != nil {
		t.Fatal(err)
	}
	in.SetParser(0, false, false)
	in.Add(path)
	n := 0
	for {
		_, err, ok := in.Next()
		if !ok {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		n++
	}
	if n != 2 {
		t.Fatalf("n=%d", n)
	}
	_ = in.Errors()
	in.Close()
	in.Close()
	var ni *Input
	ni.Close()

	in, _ = NewInput()
	in.SetParser(0, true, true)
	in.Add(path)
	_, err, ok := in.Next()
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
	in.Close()

	bad := filepath.Join(dir, "bad.json")
	_ = os.WriteFile(bad, []byte("{"), 0644)
	in, _ = NewInput()
	in.SetParser(0, false, false)
	in.Add(bad)
	_, err, ok = in.Next()
	if err == nil || !ok {
		t.Fatal("expected parse error")
	}
	in.Close()

	s, err := LoadFile(path, false)
	if err != nil || s == "" {
		t.Fatal(s, err)
	}
	s, err = LoadFile(path, true)
	if err != nil || s == "" {
		t.Fatal(s, err)
	}
	if _, err := LoadFile(filepath.Join(dir, "missing"), false); err == nil {
		t.Fatal("missing")
	}
	if Realpath(dir) == "" {
		t.Fatal("realpath")
	}
	restoreFiles := forceNilFileFns()
	if _, err := LoadFile(path, false); err == nil {
		t.Fatal("nil load")
	}
	if Realpath(dir) != dir {
		t.Fatal("nil realpath")
	}
	restoreFiles()

	e2, _ := New()
	if e2.ErrorPosition() != "<unknown>" {
		t.Fatal(e2.ErrorPosition())
	}
	if e2.takeError() != "unknown jq error" {
		t.Fatal(e2.takeError())
	}
	in2, _ := NewInput()
	e2.BindInput(in2)
	e2.BindInput(nil)
	in2.Close()
	e2.Close()

	tests := filepath.Join(dir, "t.test")
	_ = os.WriteFile(tests, []byte(".\n1\n1\n\n"), 0644)
	if rc := RunTests(nil, false, []string{tests}); rc != 0 {
		t.Fatalf("tests rc=%d", rc)
	}
	if rc := RunTests([]string{dir}, true, []string{tests}); rc != 0 {
		t.Fatalf("tests verbose rc=%d", rc)
	}
}
