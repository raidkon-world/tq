package libjq

/*
#cgo CFLAGS: -I${SRCDIR}
#cgo LDFLAGS: -lm
#cgo windows LDFLAGS: -lshlwapi
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"errors"
	"unsafe"
)

const (
	ParseSeq          = C.JV_PARSE_SEQ
	ParseStreaming    = C.JV_PARSE_STREAMING
	ParseStreamErrors = C.JV_PARSE_STREAM_ERRORS

	PrintPretty  = C.JV_PRINT_PRETTY
	PrintASCII   = C.JV_PRINT_ASCII
	PrintColor   = C.JV_PRINT_COLOR
	PrintSorted  = C.JV_PRINT_SORTED
	PrintTab     = C.JV_PRINT_TAB
	PrintIsATTY  = C.JV_PRINT_ISATTY
	PrintSpace0  = C.JV_PRINT_SPACE0
	PrintSpace1  = C.JV_PRINT_SPACE1
	PrintSpace2  = C.JV_PRINT_SPACE2
	DebugTrace   = C.JQ_DEBUG_TRACE
	DebugTraceAll = C.JQ_DEBUG_TRACE_ALL
)

func IndentFlags(n int) int {
	if n < 0 || n > 7 {
		return PrintTab | PrintPretty
	}
	return (n << 8) | PrintPretty
}

type Engine struct {
	ptr *C.tq_engine
}

var allocEngine = func() *C.tq_engine { return C.tq_engine_new() }
var allocParser = func(flags C.int) *C.tq_parser { return C.tq_parser_create(flags) }
var allocInput = func() *C.tq_input { return C.tq_input_new() }

func forceNilAllocs(engine, parser, input bool) func() {
	oldE, oldP, oldI := allocEngine, allocParser, allocInput
	if engine {
		allocEngine = func() *C.tq_engine { return nil }
	}
	if parser {
		allocParser = func(flags C.int) *C.tq_parser { return nil }
	}
	if input {
		allocInput = func() *C.tq_input { return nil }
	}
	return func() {
		allocEngine, allocParser, allocInput = oldE, oldP, oldI
	}
}

func New() (*Engine, error) {
	p := allocEngine()
	if p == nil {
		return nil, errors.New("jq_init failed")
	}
	return &Engine{ptr: p}, nil
}

func (e *Engine) Close() {
	if e == nil || e.ptr == nil {
		return
	}
	C.tq_engine_free(e.ptr)
	e.ptr = nil
}

func (e *Engine) SetOrigin(origin string) {
	c := C.CString(origin)
	defer C.free(unsafe.Pointer(c))
	C.tq_engine_set_origin(e.ptr, c)
}

func (e *Engine) SetProgramOrigin(origin string) {
	c := C.CString(origin)
	defer C.free(unsafe.Pointer(c))
	C.tq_engine_set_program_origin(e.ptr, c)
}

func cStringArray(ss []string) (**C.char, func()) {
	if len(ss) == 0 {
		return nil, func() {}
	}
	arr := C.malloc(C.size_t(len(ss)) * C.size_t(unsafe.Sizeof(uintptr(0))))
	slice := unsafe.Slice((**C.char)(arr), len(ss))
	for i, s := range ss {
		slice[i] = C.CString(s)
	}
	return (**C.char)(arr), func() {
		for i := range ss {
			C.free(unsafe.Pointer(slice[i]))
		}
		C.free(arr)
	}
}

func (e *Engine) SetLibraryPaths(paths []string) {
	arr, free := cStringArray(paths)
	defer free()
	C.tq_engine_set_library_paths(e.ptr, arr, C.int(len(paths)))
}

func SetColors(colors string) bool {
	if colors == "" {
		return C.tq_engine_set_colors(nil) != 0
	}
	c := C.CString(colors)
	defer C.free(unsafe.Pointer(c))
	return C.tq_engine_set_colors(c) != 0
}

func (e *Engine) Compile(program, argsJSON string) error {
	cp := C.CString(program)
	defer C.free(unsafe.Pointer(cp))
	ca := C.CString(argsJSON)
	defer C.free(unsafe.Pointer(ca))
	errp := C.tq_engine_compile(e.ptr, cp, ca)
	if errp == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(errp))
	return errors.New(C.GoString(errp))
}

func (e *Engine) SetInputJSON(values []string) {
	arr, free := cStringArray(values)
	defer free()
	C.tq_engine_set_input_json(e.ptr, arr, C.int(len(values)))
}

func (e *Engine) BindInput(in *Input) {
	if in == nil {
		C.tq_engine_bind_input(e.ptr, nil)
		return
	}
	C.tq_engine_bind_input(e.ptr, in.ptr)
}

func (e *Engine) Start(inputJSON string, flags int) error {
	c := C.CString(inputJSON)
	defer C.free(unsafe.Pointer(c))
	if C.tq_engine_start(e.ptr, c, C.int(flags)) == 0 {
		return errors.New(e.takeError())
	}
	return nil
}

type Result struct {
	Text   string
	Raw    bool
	Length int
}

func (e *Engine) Next(dumpopts int, raw, ascii, raw0 bool) (Result, bool, error) {
	e.flushSide()
	var out *C.char
	var outLen C.int
	var kind C.int
	rc := C.tq_engine_next(e.ptr, &out, &outLen, &kind, C.int(dumpopts), boolToC(raw), boolToC(ascii), boolToC(raw0))
	e.flushSide()
	if rc == 0 {
		return Result{}, false, nil
	}
	if rc < 0 {
		return Result{}, false, errors.New(e.takeError())
	}
	defer C.free(unsafe.Pointer(out))
	text := C.GoStringN(out, outLen)
	return Result{Text: text, Raw: kind == 1, Length: int(outLen)}, true, nil
}

func (e *Engine) Halted() bool {
	return C.tq_engine_halted(e.ptr) != 0
}

func (e *Engine) HaltExitCode() int {
	return int(C.tq_engine_halt_exit_code(e.ptr))
}

func (e *Engine) HaltMessage() (string, bool) {
	p := C.tq_engine_halt_message(e.ptr)
	if p == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), true
}

func (e *Engine) ErrorPosition() string {
	p := C.tq_engine_error_position(e.ptr)
	if p == nil {
		return "<unknown>"
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

func (e *Engine) takeError() string {
	p := C.tq_engine_error(e.ptr)
	if p == nil {
		return "unknown jq error"
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

var sideWriter func(string)

func SetSideWriter(fn func(string)) {
	sideWriter = fn
}

func (e *Engine) flushSide() {
	p := C.tq_engine_take_side_output(e.ptr)
	if p == nil {
		return
	}
	defer C.free(unsafe.Pointer(p))
	if sideWriter != nil {
		sideWriter(C.GoString(p))
	}
}

func boolToC(v bool) C.int {
	if v {
		return 1
	}
	return 0
}

func ParseJSON(text string) (string, error) {
	c := C.CString(text)
	defer C.free(unsafe.Pointer(c))
	p := C.tq_parse_json(c, C.int(len(text)))
	if p == nil {
		return "", errors.New("invalid JSON")
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), nil
}

func DumpJSON(text string, dumpopts int) (string, error) {
	c := C.CString(text)
	defer C.free(unsafe.Pointer(c))
	p := C.tq_dump_json(c, C.int(dumpopts))
	if p == nil {
		return "", errors.New("invalid JSON")
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p), nil
}

type Parser struct {
	ptr *C.tq_parser
}

func NewParser(flags int) (*Parser, error) {
	p := allocParser(C.int(flags))
	if p == nil {
		return nil, errors.New("parser init failed")
	}
	return &Parser{ptr: p}, nil
}

func (p *Parser) Close() {
	if p == nil || p.ptr == nil {
		return
	}
	C.tq_parser_destroy(p.ptr)
	p.ptr = nil
}

func (p *Parser) Feed(buf []byte, last bool) {
	if len(buf) == 0 {
		empty := C.CString("")
		defer C.free(unsafe.Pointer(empty))
		C.tq_parser_feed(p.ptr, empty, 0, boolToC(last))
		return
	}
	C.tq_parser_feed(p.ptr, (*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf)), boolToC(last))
}

func (p *Parser) Next() (string, error, bool) {
	var out *C.char
	var errp *C.char
	rc := C.tq_parser_next(p.ptr, &out, &errp)
	if rc == 1 {
		defer C.free(unsafe.Pointer(out))
		return C.GoString(out), nil, true
	}
	if rc < 0 {
		defer C.free(unsafe.Pointer(errp))
		return "", errors.New(C.GoString(errp)), true
	}
	return "", nil, false
}

type Input struct {
	ptr *C.tq_input
}

func NewInput() (*Input, error) {
	p := allocInput()
	if p == nil {
		return nil, errors.New("input init failed")
	}
	return &Input{ptr: p}, nil
}

func (in *Input) Close() {
	if in == nil || in.ptr == nil {
		return
	}
	C.tq_input_free(in.ptr)
	in.ptr = nil
}

func (in *Input) Add(path string) {
	c := C.CString(path)
	defer C.free(unsafe.Pointer(c))
	C.tq_input_add(in.ptr, c)
}

func (in *Input) SetParser(flags int, raw, slurp bool) {
	C.tq_input_set_parser(in.ptr, C.int(flags), boolToC(raw), boolToC(slurp))
}

func (in *Input) Errors() int {
	return int(C.tq_input_errors(in.ptr))
}

func (in *Input) Next() (string, error, bool) {
	var out *C.char
	var errp *C.char
	rc := C.tq_input_next(in.ptr, &out, &errp)
	if rc == 1 {
		defer C.free(unsafe.Pointer(out))
		return C.GoString(out), nil, true
	}
	if rc < 0 {
		defer C.free(unsafe.Pointer(errp))
		return "", errors.New(C.GoString(errp)), true
	}
	return "", nil, false
}

var loadFileFn = func(path *C.char, raw C.int) *C.char { return C.tq_load_file(path, raw) }
var realpathFn = func(path *C.char) *C.char { return C.tq_realpath(path) }

func forceNilFileFns() func() {
	oldL, oldR := loadFileFn, realpathFn
	loadFileFn = func(path *C.char, raw C.int) *C.char { return nil }
	realpathFn = func(path *C.char) *C.char { return nil }
	return func() { loadFileFn, realpathFn = oldL, oldR }
}

func LoadFile(path string, raw bool) (string, error) {
	c := C.CString(path)
	defer C.free(unsafe.Pointer(c))
	p := loadFileFn(c, boolToC(raw))
	if p == nil {
		return "", errors.New("could not load file")
	}
	defer C.free(unsafe.Pointer(p))
	s := C.GoString(p)
	if len(s) >= 4 && s[:4] == "ERR:" {
		return "", errors.New(s[4:])
	}
	return s, nil
}

func Realpath(path string) string {
	c := C.CString(path)
	defer C.free(unsafe.Pointer(c))
	p := realpathFn(c)
	if p == nil {
		return path
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

func RunTests(libPaths []string, verbose bool, args []string) int {
	arr, free := cStringArray(libPaths)
	defer free()
	cargs := make([]*C.char, len(args))
	for i, a := range args {
		cargs[i] = C.CString(a)
	}
	defer func() {
		for _, p := range cargs {
			C.free(unsafe.Pointer(p))
		}
	}()
	var argv **C.char
	if len(cargs) > 0 {
		argv = (**C.char)(unsafe.Pointer(&cargs[0]))
	}
	v := 0
	if verbose {
		v = 1
	}
	return int(C.tq_run_tests(arr, C.int(len(libPaths)), C.int(v), C.int(len(args)), argv))
}

func Version() string { return "1.8.1" }
