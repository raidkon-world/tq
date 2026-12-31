package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/raidkon-world/tq/internal/format"
	"github.com/raidkon-world/tq/internal/libjq"
)

const (
	exitOK      = 0
	exitFalsy   = 1
	exitUsage   = 2
	exitCompile = 3
	exitNoValue = 4
	exitUnknown = 5
)

type Runtime struct {
	Stdin   io.Reader
	Stdout  io.Writer
	Stderr  io.Writer
	Args0   string
	Environ func() []string
	IsTTY   func() bool
}

func Run(args []string, rt Runtime) int {
	if rt.Stdin == nil {
		rt.Stdin = os.Stdin
	}
	if rt.Stdout == nil {
		rt.Stdout = os.Stdout
	}
	if rt.Stderr == nil {
		rt.Stderr = os.Stderr
	}
	if rt.Args0 == "" {
		rt.Args0 = "tq"
	}
	if rt.Environ == nil {
		rt.Environ = os.Environ
	}
	if rt.IsTTY == nil {
		rt.IsTTY = func() bool { return isTerminal(rt.Stdout) }
	}

	opt, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
		fmt.Fprint(rt.Stderr, "Use tq --help for help with command-line options,\n")
		fmt.Fprint(rt.Stderr, "or see the jq manpage, or online docs  at https://jqlang.org\n")
		return exitUsage
	}
	if opt.help {
		fmt.Fprint(rt.Stdout, longHelp())
		return exitOK
	}
	if opt.version {
		fmt.Fprintf(rt.Stdout, "tq-%s (jq-%s)\n", version, jqVersion)
		return exitOK
	}
	if opt.buildConfig {
		fmt.Fprintf(rt.Stdout, "tq %s with libjq %s CGO\n", version, jqVersion)
		return exitOK
	}
	if opt.runTests {
		paths := opt.libPaths
		if len(paths) == 0 {
			paths = defaultLibPaths()
		}
		verbose := opt.dumpDisasm || opt.debugTrace || opt.debugTraceAll
		return libjq.RunTests(paths, verbose, opt.testArgs)
	}

	if opt.program == "" && !opt.fromFile {
		if stdinIsTTY(rt.Stdin) && rt.IsTTY() {
			fmt.Fprint(rt.Stderr, shortHelp())
			return exitUsage
		}
		opt.program = "."
	}

	eng, err := newEngine()
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
		return exitUsage
	}
	defer eng.Close()

	libjq.SetSideWriter(func(s string) { fmt.Fprint(rt.Stderr, s) })
	defer libjq.SetSideWriter(nil)

	origin := filepath.Dir(rt.Args0)
	eng.SetOrigin(origin)

	libPaths := opt.libPaths
	if len(libPaths) == 0 {
		libPaths = defaultLibPaths()
	}
	eng.SetLibraryPaths(libPaths)

	if colors := envValue(rt.Environ(), "JQ_COLORS"); colors != "" || true {
		if !libjq.SetColors(envValue(rt.Environ(), "JQ_COLORS")) && envValue(rt.Environ(), "JQ_COLORS") != "" {
			fmt.Fprint(rt.Stderr, "Failed to set $JQ_COLORS\n")
		}
	}

	program := opt.program
	programOrigin := "."
	if opt.fromFile {
		if program == "" {
			fmt.Fprint(rt.Stderr, "tq: expected a query file for flag `-f'\n")
			return exitUsage
		}
		data, err := os.ReadFile(program)
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: Could not open %s: %s\n", program, err)
			return exitUsage
		}
		programOrigin = filepath.Dir(program)
		program = string(data)
	}
	eng.SetProgramOrigin(programOrigin)

	argsJSON, err := buildArgs(opt)
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
		if strings.Contains(err.Error(), "invalid JSON") || strings.Contains(err.Error(), "--argjson") || strings.Contains(err.Error(), "--jsonargs") {
			fmt.Fprint(rt.Stderr, "Use tq --help for help with command-line options,\n")
			fmt.Fprint(rt.Stderr, "or see the jq manpage, or online docs  at https://jqlang.org\n")
			return exitUsage
		}
		return exitUsage
	}

	if err := eng.Compile(program, argsJSON); err != nil {
		fmt.Fprint(rt.Stderr, err.Error())
		if !strings.HasSuffix(err.Error(), "\n") {
			fmt.Fprintln(rt.Stderr)
		}
		return exitCompile
	}

	dumpopts := dumpOptions(opt, rt)
	jqFlags := 0
	if opt.debugTraceAll {
		jqFlags = libjq.DebugTraceAll
	} else if opt.debugTrace {
		jqFlags = libjq.DebugTrace
	}

	lastKind := -1 // -1 none, 0 falsy, 1 truthy
	produced := false
	final := exitOK

	process := func(inputJSON string) int {
		if err := eng.Start(inputJSON, jqFlags); err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return exitUnknown
		}
		for {
			res, ok, err := eng.Next(dumpopts, opt.rawOut && opt.outputFormat == format.JSON, opt.ascii, opt.rawOut0)
			if err != nil {
				pos := eng.ErrorPosition()
				fmt.Fprintf(rt.Stderr, "tq: error (at %s): %s\n", pos, err)
				return exitUnknown
			}
			if !ok {
				break
			}
			if err := writeResult(rt, opt, dumpopts, res); err != nil {
				fmt.Fprintf(rt.Stderr, "tq: error: writing output failed: %s\n", err)
				return exitUsage
			}
			produced = true
			if isFalsyJSON(res) {
				lastKind = 0
			} else {
				lastKind = 1
			}
			if opt.unbuf {
				flush(rt.Stdout)
			}
		}
		if eng.Halted() {
			if msg, ok := eng.HaltMessage(); ok {
				fmt.Fprint(rt.Stderr, msg)
			}
			return eng.HaltExitCode()
		}
		return exitOK
	}

	if opt.inPlace {
		code, prod, last := runInPlace(eng, opt, rt, dumpopts, jqFlags)
		produced = prod
		lastKind = last
		if code != exitOK {
			final = code
		}
	} else if canRewriteOutput(opt) {
		code, prod, last := runRewrite(eng, opt, rt, dumpopts, jqFlags)
		produced = prod
		lastKind = last
		if code != exitOK {
			final = code
		}
	} else if opt.nullIn {
		cleanup := bindNullInput(eng, opt, rt)
		defer cleanup()
		code := process("null")
		if code != exitOK {
			final = code
		}
	} else if useJSONCompat(opt) {
		jsonRT, bufErr := bufferJSONStdin(opt, rt)
		if bufErr != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", bufErr)
			return exitUsage
		}
		if handled, code := tryJSONCRewrite(eng, opt, jsonRT, dumpopts, jqFlags, &produced, &lastKind); handled {
			if code != exitOK {
				final = code
			}
		} else {
			code := processJSONCompat(eng, opt, jsonRT, process)
			if code != exitOK {
				final = code
			}
		}
	} else {
		values, ret := collectInputs(opt, rt)
		if ret != exitOK {
			return ret
		}
		jsonInputs := make([]string, len(values))
		copy(jsonInputs, values)
		for i, v := range values {
			eng.SetInputJSON(jsonInputs[i+1:])
			code := process(v)
			if code != exitOK {
				final = code
				if eng.Halted() || code == exitUnknown {
					break
				}
			}
		}
	}

	if opt.exitStatus {
		if final != exitOK && final != exitNoValue {
			return abs(final)
		}
		if !produced {
			return exitNoValue
		}
		if lastKind == 0 {
			return exitFalsy
		}
		return exitOK
	}
	return final
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func defaultLibPaths() []string {
	return []string{"~/.jq", "$ORIGIN/../lib/jq", "$ORIGIN/../lib"}
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for _, e := range env {
		if strings.HasPrefix(e, prefix) {
			return strings.TrimPrefix(e, prefix)
		}
	}
	return ""
}

func dumpOptions(opt *options, rt Runtime) int {
	dump := libjq.IndentFlags(2)
	if opt.compact {
		dump &^= libjq.PrintTab | libjq.IndentFlags(7)
	}
	if opt.tab {
		dump &^= libjq.IndentFlags(7)
		dump |= libjq.PrintTab | libjq.PrintPretty
	}
	if opt.indent != nil {
		dump &^= libjq.PrintTab | libjq.IndentFlags(7)
		dump |= libjq.IndentFlags(*opt.indent)
	}
	if opt.sorted {
		dump |= libjq.PrintSorted
	}
	if opt.ascii {
		dump |= libjq.PrintASCII
	}
	color := false
	if rt.IsTTY() {
		dump |= libjq.PrintIsATTY | libjq.PrintColor
		color = true
		if envValue(rt.Environ(), "NO_COLOR") != "" {
			dump &^= libjq.PrintColor
			color = false
		}
	}
	if opt.color {
		dump |= libjq.PrintColor
		color = true
	}
	if opt.mono {
		dump &^= libjq.PrintColor
		color = false
	}
	_ = color
	return dump
}

func buildArgs(opt *options) (string, error) {
	named := map[string]any{}
	order := []namedArg{}
	seen := map[string]bool{}
	for _, a := range opt.named {
		if seen[a.name] {
			continue
		}
		seen[a.name] = true
		order = append(order, a)
	}
	for _, a := range order {
		switch a.kind {
		case "arg":
			named[a.name] = a.value
		case "argjson":
			parsed, err := libjq.ParseJSON(a.value)
			if err != nil {
				return "", fmt.Errorf("invalid JSON text passed to --argjson")
			}
			var v any
			_ = json.Unmarshal([]byte(parsed), &v)
			named[a.name] = v
		case "rawfile":
			s, err := libjq.LoadFile(a.value, true)
			if err != nil {
				return "", fmt.Errorf("Bad JSON in --rawfile %s %s: %s", a.name, a.value, err)
			}
			named[a.name] = s
		case "slurpfile":
			s, err := libjq.LoadFile(a.value, false)
			if err != nil {
				return "", fmt.Errorf("Bad JSON in --slurpfile %s %s: %s", a.name, a.value, err)
			}
			var v any
			_ = json.Unmarshal([]byte(s), &v)
			named[a.name] = v
		}
	}
	var positional []any
	for _, s := range opt.positional {
		positional = append(positional, s)
	}
	for _, s := range opt.jsonPositional {
		parsed, err := libjq.ParseJSON(s)
		if err != nil {
			return "", fmt.Errorf("invalid JSON text passed to --jsonargs")
		}
		var v any
		_ = json.Unmarshal([]byte(parsed), &v)
		positional = append(positional, v)
	}
	if positional == nil {
		positional = []any{}
	}
	args := map[string]any{}
	for k, v := range named {
		args[k] = v
	}
	args["ARGS"] = map[string]any{
		"positional": positional,
		"named":      named,
	}
	args["JQ_BUILD_CONFIGURATION"] = "tq " + version + " libjq " + jqVersion
	b, _ := json.Marshal(args)
	return string(b), nil
}

var jsonBytes = format.JSONBytes
var newEngine = libjq.New
var newInput = libjq.NewInput
var createTemp = os.CreateTemp
var readAll = io.ReadAll
var stdinIsTTY = stdinTTY

func collectInputs(opt *options, rt Runtime) ([]string, int) {
	fmtOpt := format.Options{CSVHeader: opt.csvHeader}

	readSource := func(name string, r io.Reader) ([]byte, error) {
		return readAll(r)
	}

	var sources []source
	if len(opt.files) == 0 {
		sources = append(sources, source{name: "<stdin>", reader: rt.Stdin, path: "-"})
	} else {
		for _, f := range opt.files {
			sources = append(sources, source{name: f, path: f})
		}
	}

	var values []string
	for _, src := range sources {
		var data []byte
		var err error
		if src.reader != nil {
			data, err = readSource(src.name, src.reader)
		} else {
			data, err = os.ReadFile(src.path)
		}
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s: %s\n", src.name, err)
			return nil, exitUsage
		}
		kind := opt.inputFormat
		if kind == format.Auto {
			kind = format.Detect(src.path, format.Auto)
			if src.path == "-" {
				kind = format.JSON
			}
		}
		if opt.rawIn {
			vals := rawLines(string(data), opt.slurp)
			values = append(values, vals...)
			continue
		}
		decoded, err := format.Decode(kind, data, fmtOpt)
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s parse error: %s\n", kind, err)
			return nil, exitUnknown
		}
		if opt.slurp {
			var all []any
			all = append(all, decoded...)
			b, err := jsonBytes(all)
			if err != nil {
				fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
				return nil, exitUnknown
			}
			values = append(values, string(b))
			continue
		}
		for _, v := range decoded {
			b, err := jsonBytes(v)
			if err != nil {
				fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
				return nil, exitUnknown
			}
			values = append(values, string(b))
		}
	}
	if opt.slurp && len(values) > 0 {
		if len(sources) > 1 || (len(values) > 1 && opt.inputFormat != format.CSV && opt.inputFormat != format.TOML) {
			var arr []any
			for _, v := range values {
				var item any
				_ = json.Unmarshal([]byte(v), &item)
				arr = append(arr, item)
			}
			b, _ := json.Marshal(arr)
			values = []string{string(b)}
		}
	}
	return values, exitOK
}

type source struct {
	name, path string
	reader     io.Reader
}

func allJSON(files []string) bool {
	if len(files) == 0 {
		return true
	}
	for _, f := range files {
		if format.Detect(f, format.Auto) != format.JSON {
			return false
		}
	}
	return true
}

func parserFlags(opt *options) int {
	flags := 0
	if opt.seq {
		flags |= libjq.ParseSeq
	}
	if opt.stream {
		flags |= libjq.ParseStreaming
	}
	if opt.streamErr {
		flags |= libjq.ParseStreamErrors
	}
	return flags
}

func rawLines(data string, slurp bool) []string {
	if slurp {
		b, _ := json.Marshal(data)
		return []string{string(b)}
	}
	if data == "" {
		return nil
	}
	parts := strings.Split(data, "\n")
	if strings.HasSuffix(data, "\n") {
		parts = parts[:len(parts)-1]
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		b, _ := json.Marshal(p)
		out = append(out, string(b))
	}
	return out
}

func writeResult(rt Runtime, opt *options, dumpopts int, res libjq.Result) error {
	if opt.outputFormat != format.JSON && opt.outputFormat != format.Auto && opt.outputFormat != "" {
		var v any
		text := res.Text
		if res.Raw {
			b, _ := json.Marshal(res.Text)
			text = string(b)
		}
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			return err
		}
		out, err := format.Encode(opt.outputFormat, []any{v}, format.Options{CSVHeader: opt.csvHeader})
		if err != nil {
			return err
		}
		_, err = rt.Stdout.Write(out)
		return err
	}
	if opt.seq {
		if _, err := io.WriteString(rt.Stdout, "\x1e"); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(rt.Stdout, res.Text); err != nil {
		return err
	}
	if opt.rawOut0 {
		if _, err := rt.Stdout.Write([]byte{0}); err != nil {
			return err
		}
		return nil
	}
	if !opt.joinOut {
		if _, err := io.WriteString(rt.Stdout, "\n"); err != nil {
			return err
		}
	}
	return nil
}

func isFalsyJSON(res libjq.Result) bool {
	if res.Raw {
		return false
	}
	s := strings.TrimSpace(res.Text)
	return s == "null" || s == "false"
}

func flush(w io.Writer) {
	if f, ok := w.(interface{ Sync() error }); ok {
		_ = f.Sync()
	}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func stdinTTY(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func useJSONCompat(opt *options) bool {
	if opt.rawIn || opt.nullIn {
		return false
	}
	if opt.inputFormat == format.JSON {
		return true
	}
	if opt.inputFormat != format.Auto {
		return false
	}
	return allJSON(opt.files)
}

func bindNullInput(eng *libjq.Engine, opt *options, rt Runtime) func() {
	if !opt.rawIn && (opt.inputFormat == format.JSON || (opt.inputFormat == format.Auto && allJSON(opt.files))) {
		in, err := newInput()
		if err != nil {
			eng.SetInputJSON(nil)
			return func() {}
		}
		in.SetParser(parserFlags(opt), opt.rawIn, false)
		eng.BindInput(in)
		var temps []string
		if len(opt.files) == 0 {
			data, _ := readAll(rt.Stdin)
			data = stripJSONCommentsOrSame(data)
			tmp, err := createTemp("", "tq-stdin-*")
			if err == nil {
				_, _ = tmp.Write(data)
				tmp.Close()
				temps = append(temps, tmp.Name())
				in.Add(tmp.Name())
			}
		} else {
			for _, f := range opt.files {
				_ = addJSONCompatFile(in, f, &temps)
			}
		}
		return func() {
			eng.BindInput(nil)
			in.Close()
			for _, t := range temps {
				os.Remove(t)
			}
		}
	}
	values, _ := collectInputs(opt, rt)
	eng.SetInputJSON(values)
	return func() {}
}

func processJSONCompat(eng *libjq.Engine, opt *options, rt Runtime, process func(string) int) int {
	in, err := newInput()
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
		return exitUsage
	}
	defer in.Close()
	in.SetParser(parserFlags(opt), false, opt.slurp)
	eng.BindInput(in)
	defer eng.BindInput(nil)

	var temps []string
	defer func() {
		for _, t := range temps {
			os.Remove(t)
		}
	}()

	if len(opt.files) == 0 {
		data, err := readAll(rt.Stdin)
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return exitUsage
		}
		stripped, _, stripErr := format.StripJSONComments(data)
		if stripErr != nil {
			fmt.Fprintf(rt.Stderr, "tq: parse error: %s\n", stripErr)
			return exitUnknown
		}
		tmp, err := createTemp("", "tq-stdin-*")
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return exitUsage
		}
		if _, err := tmp.Write(stripped); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return exitUsage
		}
		tmp.Close()
		temps = append(temps, tmp.Name())
		in.Add(tmp.Name())
	} else {
		for _, f := range opt.files {
			if err := addJSONCompatFile(in, f, &temps); err != nil {
				fmt.Fprintf(rt.Stderr, "tq: parse error: %s\n", err)
				return exitUnknown
			}
		}
	}

	final := exitOK
	for {
		v, err, ok := in.Next()
		if !ok {
			break
		}
		if err != nil {
			if opt.seq {
				fmt.Fprintf(rt.Stderr, "tq: ignoring parse error: %s\n", err)
				continue
			}
			fmt.Fprintf(rt.Stderr, "tq: parse error: %s\n", err)
			return exitUnknown
		}
		code := process(v)
		if code != exitOK {
			final = code
			if eng.Halted() || code == exitUnknown {
				break
			}
		}
	}
	if in.Errors() != 0 {
		return exitUsage
	}
	return final
}
