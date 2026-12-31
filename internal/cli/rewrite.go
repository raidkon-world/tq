package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/raidkon-world/tq/internal/format"
	"github.com/raidkon-world/tq/internal/libjq"
)

var (
	readRewriteFile   = os.ReadFile
	writeInPlaceFile  = replaceFile
	statRewriteFile   = os.Stat
	inplaceCreateTemp = os.CreateTemp
	inplaceRename     = os.Rename
	inplaceRemove     = os.Remove
	inplaceWrite      = func(f *os.File, data []byte) (int, error) { return f.Write(data) }
	inplaceChmod      = func(f *os.File, mode os.FileMode) error { return f.Chmod(mode) }
	inplaceClose      = func(f *os.File) error { return f.Close() }
	engineStart       = func(eng *libjq.Engine, input string, flags int) error { return eng.Start(input, flags) }
	marshalResult     = json.Marshal
	unmarshalResult   = json.Unmarshal
)

func jsonRewriteWanted(opt *options) bool {
	if opt.inPlace || opt.rawIn || opt.nullIn || opt.slurp || opt.stream || opt.seq || opt.compact || opt.sorted {
		return false
	}
	if opt.outputFormat != format.JSON && opt.outputFormat != format.Auto && opt.outputFormat != "" {
		return false
	}
	if len(opt.files) > 1 {
		return false
	}
	return useJSONCompat(opt)
}

func bufferJSONStdin(opt *options, rt Runtime) (Runtime, error) {
	if len(opt.files) > 0 {
		return rt, nil
	}
	data, err := readAll(rt.Stdin)
	if err != nil {
		return rt, err
	}
	rt.Stdin = bytes.NewReader(data)
	return rt, nil
}

func tryJSONCRewrite(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int, produced *bool, lastKind *int) (bool, int) {
	if !jsonRewriteWanted(opt) {
		return false, exitOK
	}
	_, source, err := rewriteSource(opt, rt)
	if err != nil {
		rewindStdin(rt)
		return false, exitOK
	}
	found, err := format.HasJSONComments(source)
	if err != nil || !found {
		rewindStdin(rt)
		return false, exitOK
	}
	rewindStdin(rt)
	code, prod, last := runRewrite(eng, opt, rt, dumpopts, jqFlags)
	*produced = prod
	*lastKind = last
	return true, code
}

func rewindStdin(rt Runtime) {
	if s, ok := rt.Stdin.(io.Seeker); ok {
		_, _ = s.Seek(0, io.SeekStart)
	}
}

func stripJSONCommentsOrSame(data []byte) []byte {
	stripped, _, err := format.StripJSONComments(data)
	if err != nil {
		return data
	}
	return stripped
}

func addJSONCompatFile(in *libjq.Input, path string, temps *[]string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		in.Add(path)
		return nil
	}
	stripped, found, err := format.StripJSONComments(data)
	if err != nil {
		return err
	}
	if !found {
		in.Add(path)
		return nil
	}
	tmp, err := createTemp("", "tq-jsonc-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(stripped); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	tmp.Close()
	*temps = append(*temps, tmp.Name())
	in.Add(tmp.Name())
	return nil
}

func canRewriteOutput(opt *options) bool {
	if opt.inPlace || opt.rawIn || opt.nullIn || opt.slurp {
		return false
	}
	if opt.outputFormat != format.TOML && opt.outputFormat != format.YAML {
		return false
	}
	if len(opt.files) > 1 {
		return false
	}
	if len(opt.files) == 0 {
		return opt.inputFormat == opt.outputFormat
	}
	kind := opt.inputFormat
	if kind == format.Auto || kind == "" {
		kind = format.Detect(opt.files[0], format.Auto)
	}
	return kind == opt.outputFormat
}

func rewriteSource(opt *options, rt Runtime) (format.Kind, []byte, error) {
	if len(opt.files) == 0 {
		data, err := readAll(rt.Stdin)
		if err != nil {
			return "", nil, err
		}
		kind := opt.inputFormat
		if kind == format.Auto || kind == "" {
			kind = format.JSON
		}
		return kind, data, nil
	}
	path := opt.files[0]
	data, err := readRewriteFile(path)
	if err != nil {
		return "", nil, err
	}
	kind := opt.inputFormat
	if kind == format.Auto || kind == "" {
		kind = format.Detect(path, format.Auto)
	}
	return kind, data, nil
}

func runRewrite(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int) (int, bool, int) {
	kind, source, err := rewriteSource(opt, rt)
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
		return exitUsage, false, -1
	}
	decoded, err := format.Decode(kind, source, format.Options{CSVHeader: opt.csvHeader})
	if err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s parse error: %s\n", kind, err)
		return exitUnknown, false, -1
	}
	jsonInputs := make([]string, 0, len(decoded))
	for _, v := range decoded {
		b, err := jsonBytes(v)
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return exitUnknown, false, -1
		}
		jsonInputs = append(jsonInputs, string(b))
	}
	results, lastKind, produced, code := evalAll(eng, opt, rt, dumpopts, jqFlags, jsonInputs)
	if code != exitOK {
		return code, produced, lastKind
	}
	values := make([]any, 0, len(results))
	for _, res := range results {
		v, err := resultValue(res)
		if err != nil {
			fmt.Fprintf(rt.Stderr, "tq: error: writing output failed: %s\n", err)
			return exitUsage, produced, lastKind
		}
		values = append(values, v)
	}
	out, err := format.Rewrite(kind, source, values)
	if err != nil {
		encoded, encErr := format.Encode(opt.outputFormat, values, format.Options{CSVHeader: opt.csvHeader})
		if encErr != nil {
			fmt.Fprintf(rt.Stderr, "tq: error: writing output failed: %s\n", err)
			return exitUsage, produced, lastKind
		}
		out = encoded
	}
	if _, err := rt.Stdout.Write(out); err != nil {
		fmt.Fprintf(rt.Stderr, "tq: error: writing output failed: %s\n", err)
		return exitUsage, produced, lastKind
	}
	return exitOK, produced, lastKind
}

func runInPlace(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int) (int, bool, int) {
	if opt.nullIn {
		fmt.Fprint(rt.Stderr, "tq: --in-place cannot be used with --null-input\n")
		return exitUsage, false, -1
	}
	if len(opt.files) == 0 {
		fmt.Fprint(rt.Stderr, "tq: --in-place requires at least one file\n")
		return exitUsage, false, -1
	}
	produced := false
	lastKind := -1
	final := exitOK
	for _, path := range opt.files {
		if path == "-" {
			fmt.Fprint(rt.Stderr, "tq: --in-place cannot edit standard input\n")
			return exitUsage, produced, lastKind
		}
		code, fileProduced, fileLast := rewriteOneFile(eng, opt, rt, dumpopts, jqFlags, path)
		if fileProduced {
			produced = true
			lastKind = fileLast
		}
		if code != exitOK {
			final = code
			if code == exitUnknown || code == exitUsage {
				return code, produced, lastKind
			}
		}
	}
	return final, produced, lastKind
}

func rewriteOneFile(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int, path string) (int, bool, int) {
	if _, err := readRewriteFile(path); err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s: %s\n", path, err)
		return exitUsage, false, -1
	}
	inKind := opt.inputFormat
	if inKind == format.Auto || inKind == "" {
		inKind = format.Detect(path, format.Auto)
	}
	outKind := opt.outputFormat
	if !opt.outputFormatSet {
		outKind = inKind
	}
	fileOpt := *opt
	fileOpt.files = []string{path}
	fileOpt.inputFormat = inKind
	fileOpt.outputFormat = outKind
	fileOpt.inPlace = false

	var buf bytes.Buffer
	fileRT := rt
	fileRT.Stdout = &buf
	fileRT.IsTTY = func() bool { return false }
	dumpopts = dumpOptions(&fileOpt, fileRT)

	var code int
	var produced bool
	var lastKind int
	if inKind == outKind && (inKind == format.TOML || inKind == format.YAML) && !opt.rawIn && !opt.slurp {
		code, produced, lastKind = runRewrite(eng, &fileOpt, fileRT, dumpopts, jqFlags)
	} else if inKind == format.JSON && outKind == format.JSON && jsonRewriteWanted(&fileOpt) {
		data, readErr := readRewriteFile(path)
		found := false
		if readErr == nil {
			found, readErr = format.HasJSONComments(data)
		}
		if readErr == nil && found {
			code, produced, lastKind = runRewrite(eng, &fileOpt, fileRT, dumpopts, jqFlags)
		} else {
			code = processJSONCompat(eng, &fileOpt, fileRT, writingProcess(eng, &fileOpt, fileRT, dumpopts, jqFlags, &produced, &lastKind))
		}
	} else if useJSONCompat(&fileOpt) {
		code = processJSONCompat(eng, &fileOpt, fileRT, writingProcess(eng, &fileOpt, fileRT, dumpopts, jqFlags, &produced, &lastKind))
	} else {
		values, ret := collectInputs(&fileOpt, fileRT)
		if ret != exitOK {
			return ret, false, -1
		}
		results, lk, prod, evalCode := evalAll(eng, &fileOpt, fileRT, dumpopts, jqFlags, values)
		produced, lastKind, code = prod, lk, evalCode
		if code == exitOK {
			for _, res := range results {
				if err := writeResult(fileRT, &fileOpt, dumpopts, res); err != nil {
					fmt.Fprintf(rt.Stderr, "tq: error: writing output failed: %s\n", err)
					return exitUsage, produced, lastKind
				}
			}
		}
	}
	if code != exitOK {
		return code, produced, lastKind
	}
	if !produced {
		fmt.Fprintf(rt.Stderr, "tq: %s: filter produced no output; file left unchanged\n", path)
		return exitOK, false, lastKind
	}
	info, err := statRewriteFile(path)
	mode := os.FileMode(0644)
	if err == nil {
		mode = info.Mode()
	}
	if err := writeInPlaceFile(path, buf.Bytes(), mode); err != nil {
		fmt.Fprintf(rt.Stderr, "tq: %s: %s\n", path, err)
		return exitUsage, produced, lastKind
	}
	return exitOK, produced, lastKind
}

func writingProcess(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int, produced *bool, lastKind *int) func(string) int {
	return func(inputJSON string) int {
		if err := engineStart(eng, inputJSON, jqFlags); err != nil {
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
			*produced = true
			if isFalsyJSON(res) {
				*lastKind = 0
			} else {
				*lastKind = 1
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
}

func evalAll(eng *libjq.Engine, opt *options, rt Runtime, dumpopts, jqFlags int, inputs []string) ([]libjq.Result, int, bool, int) {
	lastKind := -1
	produced := false
	var results []libjq.Result
	for i, input := range inputs {
		eng.SetInputJSON(inputs[i+1:])
		if err := engineStart(eng, input, jqFlags); err != nil {
			fmt.Fprintf(rt.Stderr, "tq: %s\n", err)
			return results, lastKind, produced, exitUnknown
		}
		for {
			res, ok, err := eng.Next(dumpopts, opt.rawOut && opt.outputFormat == format.JSON, opt.ascii, opt.rawOut0)
			if err != nil {
				pos := eng.ErrorPosition()
				fmt.Fprintf(rt.Stderr, "tq: error (at %s): %s\n", pos, err)
				return results, lastKind, produced, exitUnknown
			}
			if !ok {
				break
			}
			results = append(results, res)
			produced = true
			if isFalsyJSON(res) {
				lastKind = 0
			} else {
				lastKind = 1
			}
		}
		if eng.Halted() {
			if msg, ok := eng.HaltMessage(); ok {
				fmt.Fprint(rt.Stderr, msg)
			}
			return results, lastKind, produced, eng.HaltExitCode()
		}
	}
	return results, lastKind, produced, exitOK
}

func resultValue(res libjq.Result) (any, error) {
	text := res.Text
	if res.Raw {
		b, err := marshalResult(res.Text)
		if err != nil {
			return nil, err
		}
		text = string(b)
	}
	var v any
	if err := unmarshalResult([]byte(text), &v); err != nil {
		return nil, err
	}
	return v, nil
}

func replaceFile(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := inplaceCreateTemp(dir, ".tq-inplace-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = inplaceRemove(tmpName)
		}
	}()
	if _, err := inplaceWrite(tmp, data); err != nil {
		_ = inplaceClose(tmp)
		return err
	}
	if err := inplaceChmod(tmp, mode); err != nil {
		_ = inplaceClose(tmp)
		return err
	}
	if err := inplaceClose(tmp); err != nil {
		return err
	}
	if err := inplaceRename(tmpName, path); err != nil {
		if removeErr := inplaceRemove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			return err
		}
		if err := inplaceRename(tmpName, path); err != nil {
			return err
		}
	}
	ok = true
	return nil
}
