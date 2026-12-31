package cli

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/raidkon-world/tq/internal/format"
)

type options struct {
	slurp, rawIn, nullIn, rawOut, rawOut0, joinOut bool
	compact, color, mono, ascii, unbuf, sorted     bool
	fromFile, exitStatus, seq, stream, streamErr   bool
	help, version, buildConfig, runTests, binary   bool
	debugTrace, debugTraceAll, dumpDisasm          bool
	tab                                            bool
	indent                                         *int
	libPaths                                       []string
	argsMode, jsonArgsMode                         bool
	named                                          []namedArg
	inputFormat                                    format.Kind
	outputFormat                                   format.Kind
	outputFormatSet                                bool
	csvHeader                                      bool
	inPlace                                        bool
	program                                        string
	files                                          []string
	positional                                     []string
	jsonPositional                                 []string
	testArgs                                       []string
}

type namedArg struct {
	kind  string
	name  string
	value string
}

func parseArgs(argv []string) (*options, error) {
	opt := &options{
		inputFormat:  format.Auto,
		outputFormat: format.JSON,
		csvHeader:    true,
	}
	argsDone := false
	programSet := false
	i := 0
	for i < len(argv) {
		a := argv[i]
		if argsDone || !isOptish(a) {
			if !programSet && !opt.fromFile {
				opt.program = a
				programSet = true
			} else if opt.fromFile && !programSet {
				opt.program = a
				programSet = true
			} else if opt.argsMode {
				opt.positional = append(opt.positional, a)
			} else if opt.jsonArgsMode {
				opt.jsonPositional = append(opt.jsonPositional, a)
			} else {
				opt.files = append(opt.files, a)
			}
			i++
			continue
		}
		if a == "--" {
			argsDone = true
			i++
			continue
		}
		if strings.HasPrefix(a, "--") {
			name := a[2:]
			next := func() (string, error) {
				if i+1 >= len(argv) {
					return "", fmt.Errorf("option --%s requires a parameter", name)
				}
				i++
				return argv[i], nil
			}
			if err := applyLong(opt, name, next); err != nil {
				return nil, err
			}
			if opt.runTests {
				opt.testArgs = append([]string{}, argv[i+1:]...)
				return opt, nil
			}
			i++
			continue
		}
		text := a[1:]
		for len(text) > 0 {
			ch := text[0]
			text = text[1:]
			switch ch {
			case 's':
				opt.slurp = true
			case 'r':
				opt.rawOut = true
			case 'j':
				opt.rawOut, opt.joinOut = true, true
			case 'c':
				opt.compact = true
			case 'C':
				opt.color = true
			case 'M':
				opt.mono = true
			case 'a':
				opt.ascii = true
			case 'S':
				opt.sorted = true
			case 'R':
				opt.rawIn = true
			case 'n':
				opt.nullIn = true
			case 'e':
				opt.exitStatus = true
			case 'i':
				opt.inPlace = true
			case 'b':
				opt.binary = true
			case 'f':
				opt.fromFile = true
			case 'h':
				opt.help = true
			case 'V':
				opt.version = true
			case 'L':
				var path string
				if text != "" {
					path = text
					text = ""
				} else {
					if i+1 >= len(argv) {
						return nil, fmt.Errorf("-L takes a parameter: (e.g. -L /search/path or -L/search/path)")
					}
					i++
					path = argv[i]
				}
				opt.libPaths = append(opt.libPaths, path)
			default:
				return nil, fmt.Errorf("Unknown option -%c", ch)
			}
		}
		i++
	}
	return opt, nil
}

func applyLong(opt *options, name string, next func() (string, error)) error {
	switch name {
	case "slurp":
		opt.slurp = true
	case "raw-output":
		opt.rawOut = true
	case "raw-output0":
		opt.rawOut, opt.joinOut, opt.rawOut0 = true, true, true
	case "join-output":
		opt.rawOut, opt.joinOut = true, true
	case "compact-output":
		opt.compact = true
	case "color-output":
		opt.color = true
	case "monochrome-output":
		opt.mono = true
	case "ascii-output":
		opt.ascii = true
	case "unbuffered":
		opt.unbuf = true
	case "sort-keys":
		opt.sorted = true
	case "raw-input":
		opt.rawIn = true
	case "null-input":
		opt.nullIn = true
	case "from-file":
		opt.fromFile = true
	case "library-path":
		p, err := next()
		if err != nil {
			return fmt.Errorf("-L takes a parameter: (e.g. -L /search/path or -L/search/path)")
		}
		opt.libPaths = append(opt.libPaths, p)
	case "binary":
		opt.binary = true
	case "tab":
		opt.tab = true
	case "indent":
		p, err := next()
		if err != nil {
			return fmt.Errorf("--indent takes one parameter")
		}
		if strings.TrimSpace(p) != p || p == "" {
			return fmt.Errorf("--indent takes a number between -1 and 7")
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < -1 || n > 7 {
			return fmt.Errorf("--indent takes a number between -1 and 7")
		}
		opt.indent = &n
	case "seq":
		opt.seq = true
	case "stream":
		opt.stream = true
	case "stream-errors":
		opt.stream = true
		opt.streamErr = true
	case "exit-status":
		opt.exitStatus = true
	case "args":
		opt.argsMode, opt.jsonArgsMode = true, false
	case "jsonargs":
		opt.argsMode, opt.jsonArgsMode = false, true
	case "arg", "argjson", "slurpfile", "rawfile":
		n, err := next()
		if err != nil {
			return fmt.Errorf("--%s takes two parameters (e.g. --%s varname value)", name, name)
		}
		v, err := next()
		if err != nil {
			return fmt.Errorf("--%s takes two parameters (e.g. --%s varname value)", name, name)
		}
		opt.named = append(opt.named, namedArg{kind: name, name: n, value: v})
	case "debug-dump-disasm":
		opt.dumpDisasm = true
	case "debug-trace":
		opt.debugTrace = true
	case "debug-trace=all":
		opt.debugTraceAll = true
	case "help":
		opt.help = true
	case "version":
		opt.version = true
	case "build-configuration":
		opt.buildConfig = true
	case "run-tests":
		opt.runTests = true
	case "input-format":
		p, err := next()
		if err != nil {
			return err
		}
		k, err := format.ParseKind(p)
		if err != nil {
			return err
		}
		opt.inputFormat = k
	case "output-format":
		p, err := next()
		if err != nil {
			return err
		}
		k, err := format.ParseKind(p)
		if err != nil {
			return err
		}
		if k == format.Auto {
			return fmt.Errorf("unknown format %q", p)
		}
		opt.outputFormat = k
		opt.outputFormatSet = true
	case "toml-input":
		opt.inputFormat = format.TOML
	case "yaml-input":
		opt.inputFormat = format.YAML
	case "csv-input":
		opt.inputFormat = format.CSV
	case "toml-output":
		opt.outputFormat = format.TOML
		opt.outputFormatSet = true
	case "yaml-output":
		opt.outputFormat = format.YAML
		opt.outputFormatSet = true
	case "csv-output":
		opt.outputFormat = format.CSV
		opt.outputFormatSet = true
	case "in-place":
		opt.inPlace = true
	case "csv-no-header":
		opt.csvHeader = false
	default:
		return fmt.Errorf("Unknown option --%s", name)
	}
	return nil
}

func isOptish(text string) bool {
	if len(text) < 2 || text[0] != '-' {
		return false
	}
	if text[1] == '-' {
		return true
	}
	return unicode.IsLetter(rune(text[1]))
}
