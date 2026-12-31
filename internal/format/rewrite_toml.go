package format

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	indexTOMLFn   = indexTOML
	applyTOMLFn   = applyTOMLOps
	decodeTOMLDoc = func(b []byte) error { _, err := Decode(TOML, b, DefaultOptions()); return err }
)

func rewriteTOML(source []byte, values []any) ([]byte, error) {
	if len(values) != 1 {
		return nil, fmt.Errorf("TOML rewrite requires a single object result")
	}
	next, ok := restoreNumbers(normalize(values[0])).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("TOML output requires an object, got %T", values[0])
	}
	curAny, _, err := decodeOne(TOML, source)
	if err != nil {
		return nil, err
	}
	cur, _ := restoreNumbers(curAny).(map[string]any)
	if valuesEqual(cur, next) {
		return append([]byte(nil), source...), nil
	}
	idx, err := indexTOMLFn(source)
	if err != nil {
		return nil, err
	}
	ops := diffTOML(nil, cur, next)
	out, err := applyTOMLFn(source, idx, next, ops)
	if err != nil {
		return nil, err
	}
	if err := decodeTOMLDoc(out); err != nil {
		return nil, fmt.Errorf("TOML rewrite produced invalid document: %w", err)
	}
	return out, nil
}

type tomlOpKind int

const (
	tomlSet tomlOpKind = iota
	tomlDelete
	tomlInsert
)

type tomlOp struct {
	kind  tomlOpKind
	path  []string
	value any
}

func diffTOML(path []string, old, new any) []tomlOp {
	if valuesEqual(old, new) {
		return nil
	}
	oldMap, oldIsMap := old.(map[string]any)
	newMap, newIsMap := new.(map[string]any)
	if oldIsMap && newIsMap {
		var ops []tomlOp
		for k := range oldMap {
			if _, ok := newMap[k]; !ok {
				ops = append(ops, tomlOp{kind: tomlDelete, path: appendPath(path, k)})
			}
		}
		keys := sortedKeys(newMap)
		for _, k := range keys {
			child := appendPath(path, k)
			if oldVal, ok := oldMap[k]; ok {
				ops = append(ops, diffTOML(child, oldVal, newMap[k])...)
				continue
			}
			ops = append(ops, tomlOp{kind: tomlInsert, path: child, value: newMap[k]})
		}
		return ops
	}
	oldArr, oldIsArr := old.([]any)
	newArr, newIsArr := new.([]any)
	if oldIsArr && newIsArr && len(oldArr) == len(newArr) {
		var ops []tomlOp
		for i := range newArr {
			ops = append(ops, diffTOML(appendPath(path, strconv.Itoa(i)), oldArr[i], newArr[i])...)
		}
		return ops
	}
	return []tomlOp{{kind: tomlSet, path: append([]string(nil), path...), value: new}}
}

func appendPath(path []string, key string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = key
	return out
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type tomlSpan struct {
	path         []string
	kind         string // kv, table, arraytable
	keyStart     int
	valStart     int
	valEnd       int
	stmtStart    int
	stmtEnd      int
	commentStart int
}

type tomlIndex struct {
	spans []tomlSpan
	byKey map[string]int
}

func pathKey(path []string) string {
	return strings.Join(path, "\x00")
}

func indexTOML(source []byte) (*tomlIndex, error) {
	sc := &tomlScanner{s: source}
	idx := &tomlIndex{byKey: map[string]int{}}
	table := []string{}
	arrayCount := map[string]int{}
	commentStart := -1
	for {
		sc.skipSpaceTab()
		if sc.eof() {
			break
		}
		if sc.peek() == '\n' || sc.peek() == '\r' {
			sc.skipNewline()
			commentStart = -1
			continue
		}
		if sc.peek() == '#' {
			if commentStart < 0 {
				commentStart = sc.lineStart()
			}
			sc.skipCommentLine()
			continue
		}
		stmtStart := sc.i
		cstart := commentStart
		commentStart = -1
		if sc.peek() == '[' {
			span, nextTable, err := sc.parseTableHeader(table, arrayCount)
			if err != nil {
				return nil, err
			}
			span.stmtStart = stmtStart
			span.commentStart = cstart
			span.stmtEnd = sc.i
			idx.add(span)
			table = nextTable
			continue
		}
		span, err := sc.parseKeyValue(table)
		if err != nil {
			return nil, err
		}
		span.stmtStart = stmtStart
		span.commentStart = cstart
		span.stmtEnd = sc.i
		idx.add(span)
		if err := idx.indexValueChildren(source, span); err != nil {
			return nil, err
		}
	}
	return idx, nil
}

func (idx *tomlIndex) add(span tomlSpan) {
	idx.byKey[pathKey(span.path)] = len(idx.spans)
	idx.spans = append(idx.spans, span)
}

func (idx *tomlIndex) lookup(path []string) (tomlSpan, bool) {
	i, ok := idx.byKey[pathKey(path)]
	if !ok {
		return tomlSpan{}, false
	}
	return idx.spans[i], true
}

type tomlScanner struct {
	s []byte
	i int
}

func (sc *tomlScanner) eof() bool { return sc.i >= len(sc.s) }

func (sc *tomlScanner) peek() byte {
	if sc.eof() {
		return 0
	}
	return sc.s[sc.i]
}

func (sc *tomlScanner) skipSpaceTab() {
	for !sc.eof() && (sc.s[sc.i] == ' ' || sc.s[sc.i] == '\t') {
		sc.i++
	}
}

func (sc *tomlScanner) skipNewline() {
	if sc.peek() == '\r' {
		sc.i++
	}
	if sc.peek() == '\n' {
		sc.i++
	}
}

func (sc *tomlScanner) lineStart() int {
	i := sc.i
	if i > len(sc.s) {
		i = len(sc.s)
	}
	for i > 0 && sc.s[i-1] != '\n' {
		i--
	}
	return i
}

func (sc *tomlScanner) skipCommentLine() {
	for !sc.eof() && sc.s[sc.i] != '\n' {
		sc.i++
	}
	sc.skipNewline()
}

func (sc *tomlScanner) parseTableHeader(current []string, arrayCount map[string]int) (tomlSpan, []string, error) {
	kind := "table"
	sc.i++
	if sc.peek() == '[' {
		kind = "arraytable"
		sc.i++
	}
	sc.skipSpaceTab()
	keys, err := sc.parseKeyPath()
	if err != nil {
		return tomlSpan{}, nil, err
	}
	sc.skipSpaceTab()
	if kind == "arraytable" {
		if sc.peek() != ']' {
			return tomlSpan{}, nil, fmt.Errorf("unterminated array table")
		}
		sc.i++
	}
	if sc.peek() != ']' {
		return tomlSpan{}, nil, fmt.Errorf("unterminated table")
	}
	sc.i++
	sc.skipRestOfLine()
	path := append([]string(nil), keys...)
	if kind == "arraytable" {
		base := pathKey(keys)
		n := arrayCount[base]
		arrayCount[base] = n + 1
		path = append(path, strconv.Itoa(n))
	}
	return tomlSpan{path: path, kind: kind, keyStart: stmtStart(sc), valStart: sc.i, valEnd: sc.i}, path, nil
}

func stmtStart(sc *tomlScanner) int {
	return sc.lineStart()
}

func (sc *tomlScanner) parseKeyValue(table []string) (tomlSpan, error) {
	keyStart := sc.i
	keys, err := sc.parseKeyPath()
	if err != nil {
		return tomlSpan{}, err
	}
	sc.skipSpaceTab()
	if sc.peek() != '=' {
		return tomlSpan{}, fmt.Errorf("expected '=' after key")
	}
	sc.i++
	sc.skipSpaceTab()
	valStart := sc.i
	if err := sc.scanValue(); err != nil {
		return tomlSpan{}, err
	}
	valEnd := sc.i
	sc.skipRestOfLine()
	path := append(append([]string(nil), table...), keys...)
	return tomlSpan{path: path, kind: "kv", keyStart: keyStart, valStart: valStart, valEnd: valEnd}, nil
}

func (sc *tomlScanner) skipRestOfLine() {
	sc.skipSpaceTab()
	if sc.peek() == '#' {
		sc.skipCommentLine()
		return
	}
	if sc.peek() == '\r' || sc.peek() == '\n' || sc.eof() {
		sc.skipNewline()
	}
}

func (sc *tomlScanner) parseKeyPath() ([]string, error) {
	var keys []string
	for {
		sc.skipSpaceTab()
		key, err := sc.parseKey()
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
		sc.skipSpaceTab()
		if sc.peek() != '.' {
			return keys, nil
		}
		sc.i++
	}
}

func (sc *tomlScanner) parseKey() (string, error) {
	if sc.eof() {
		return "", fmt.Errorf("expected key")
	}
	switch sc.peek() {
	case '"':
		return sc.parseBasicString()
	case '\'':
		return sc.parseLiteralString()
	}
	start := sc.i
	for !sc.eof() {
		r, size := utf8.DecodeRune(sc.s[sc.i:])
		if r == utf8.RuneError && size == 1 {
			break
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			sc.i += size
			continue
		}
		break
	}
	if sc.i == start {
		return "", fmt.Errorf("expected key")
	}
	return string(sc.s[start:sc.i]), nil
}

func (sc *tomlScanner) parseBasicString() (string, error) {
	if sc.peek() != '"' {
		return "", fmt.Errorf("expected string")
	}
	if sc.i+2 < len(sc.s) && sc.s[sc.i+1] == '"' && sc.s[sc.i+2] == '"' {
		return sc.parseMultilineBasic()
	}
	sc.i++
	var b strings.Builder
	for !sc.eof() {
		c := sc.s[sc.i]
		sc.i++
		if c == '"' {
			return b.String(), nil
		}
		if c == '\\' {
			if sc.eof() {
				return "", fmt.Errorf("unterminated string")
			}
			esc := sc.s[sc.i]
			sc.i++
			b.WriteByte(esc)
			continue
		}
		if c == '\n' {
			return "", fmt.Errorf("unterminated string")
		}
		b.WriteByte(c)
	}
	return "", fmt.Errorf("unterminated string")
}

func (sc *tomlScanner) parseLiteralString() (string, error) {
	if sc.peek() != '\'' {
		return "", fmt.Errorf("expected string")
	}
	if sc.i+2 < len(sc.s) && sc.s[sc.i+1] == '\'' && sc.s[sc.i+2] == '\'' {
		return sc.parseMultilineLiteral()
	}
	sc.i++
	start := sc.i
	for !sc.eof() {
		if sc.s[sc.i] == '\'' {
			s := string(sc.s[start:sc.i])
			sc.i++
			return s, nil
		}
		if sc.s[sc.i] == '\n' {
			return "", fmt.Errorf("unterminated string")
		}
		sc.i++
	}
	return "", fmt.Errorf("unterminated string")
}

func (sc *tomlScanner) parseMultilineBasic() (string, error) {
	sc.i += 3
	start := sc.i
	for sc.i+2 < len(sc.s) {
		if sc.s[sc.i] == '"' && sc.s[sc.i+1] == '"' && sc.s[sc.i+2] == '"' {
			s := string(sc.s[start:sc.i])
			sc.i += 3
			return s, nil
		}
		sc.i++
	}
	return "", fmt.Errorf("unterminated multiline string")
}

func (sc *tomlScanner) parseMultilineLiteral() (string, error) {
	sc.i += 3
	start := sc.i
	for sc.i+2 < len(sc.s) {
		if sc.s[sc.i] == '\'' && sc.s[sc.i+1] == '\'' && sc.s[sc.i+2] == '\'' {
			s := string(sc.s[start:sc.i])
			sc.i += 3
			return s, nil
		}
		sc.i++
	}
	return "", fmt.Errorf("unterminated multiline string")
}

func (sc *tomlScanner) scanValue() error {
	if sc.eof() {
		return fmt.Errorf("expected value")
	}
	switch sc.peek() {
	case '"':
		_, err := sc.parseBasicString()
		return err
	case '\'':
		_, err := sc.parseLiteralString()
		return err
	case '[':
		return sc.scanBalanced('[', ']')
	case '{':
		return sc.scanBalanced('{', '}')
	default:
		return sc.scanBare()
	}
}

func (sc *tomlScanner) scanBalanced(open, close byte) error {
	if sc.peek() != open {
		return fmt.Errorf("expected %q", open)
	}
	depth := 0
	for !sc.eof() {
		c := sc.peek()
		switch c {
		case '"':
			if _, err := sc.parseBasicString(); err != nil {
				return err
			}
			continue
		case '\'':
			if _, err := sc.parseLiteralString(); err != nil {
				return err
			}
			continue
		case '#':
			sc.skipCommentOnly()
			continue
		case open:
			depth++
			sc.i++
		case close:
			depth--
			sc.i++
			if depth == 0 {
				return nil
			}
		default:
			sc.i++
		}
	}
	return fmt.Errorf("unterminated value")
}

func (sc *tomlScanner) skipCommentOnly() {
	for !sc.eof() && sc.s[sc.i] != '\n' {
		sc.i++
	}
}

func (sc *tomlScanner) scanBare() error {
	start := sc.i
	for !sc.eof() {
		c := sc.peek()
		if c == '#' || c == '\n' || c == '\r' || c == ',' || c == ']' || c == '}' {
			break
		}
		sc.i++
	}
	for sc.i > start && (sc.s[sc.i-1] == ' ' || sc.s[sc.i-1] == '\t') {
		sc.i--
	}
	if sc.i == start {
		return fmt.Errorf("expected value")
	}
	return nil
}

type splice struct {
	start, end int
	text       []byte
}

func applyTOMLOps(source []byte, idx *tomlIndex, next map[string]any, ops []tomlOp) ([]byte, error) {
	var splices []splice
	inserts := map[string][]tomlOp{}
	for _, op := range ops {
		switch op.kind {
		case tomlSet:
			span, ok := idx.lookup(op.path)
			if !ok || span.kind != "kv" {
				if replaced, err := replaceNearestValue(idx, next, op); err != nil {
					return nil, err
				} else if replaced != nil {
					splices = append(splices, replaced...)
					continue
				}
				return nil, fmt.Errorf("cannot rewrite TOML path %s", strings.Join(op.path, "."))
			}
			text, err := formatTOMLValue(op.value)
			if err != nil {
				return nil, err
			}
			splices = append(splices, splice{start: span.valStart, end: span.valEnd, text: []byte(text)})
		case tomlDelete:
			ss, err := deleteTOMLPath(source, idx, op.path)
			if err != nil {
				return nil, err
			}
			splices = append(splices, ss...)
		case tomlInsert:
			parent := ""
			if len(op.path) > 1 {
				parent = pathKey(op.path[:len(op.path)-1])
			}
			inserts[parent] = append(inserts[parent], op)
		}
	}
	for parent, group := range inserts {
		sp, err := insertTOMLKeys(source, idx, parent, group)
		if err != nil {
			return nil, err
		}
		splices = append(splices, sp)
	}
	return applySplices(source, splices), nil
}

func replaceNearestValue(idx *tomlIndex, next map[string]any, op tomlOp) ([]splice, error) {
	for i := len(op.path) - 1; i >= 0; i-- {
		prefix := op.path[:i+1]
		span, ok := idx.lookup(prefix)
		if !ok || span.kind != "kv" {
			continue
		}
		val, ok := valueAt(next, prefix)
		if !ok {
			return nil, fmt.Errorf("missing rewritten value for %s", strings.Join(prefix, "."))
		}
		text, err := formatTOMLValue(val)
		if err != nil {
			return nil, err
		}
		return []splice{{start: span.valStart, end: span.valEnd, text: []byte(text)}}, nil
	}
	return nil, nil
}

func valueAt(root any, path []string) (any, bool) {
	cur := root
	for _, key := range path {
		switch node := cur.(type) {
		case map[string]any:
			next, ok := node[key]
			if !ok {
				return nil, false
			}
			cur = next
		case []any:
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(node) {
				return nil, false
			}
			cur = node[i]
		default:
			return nil, false
		}
	}
	return cur, true
}

func (idx *tomlIndex) indexValueChildren(source []byte, span tomlSpan) error {
	if span.kind != "kv" || span.valStart >= span.valEnd {
		return nil
	}
	raw := source[span.valStart:span.valEnd]
	switch raw[0] {
	case '[':
		return idx.indexArray(source, span.path, span.valStart, span.valEnd)
	case '{':
		return idx.indexInline(source, span.path, span.valStart, span.valEnd)
	default:
		return nil
	}
}

func (idx *tomlIndex) indexArray(source []byte, path []string, start, end int) error {
	sc := &tomlScanner{s: source, i: start}
	if sc.peek() != '[' {
		return nil
	}
	sc.i++
	n := 0
	for {
		sc.skipArraySpace()
		if sc.eof() || sc.i >= end {
			return fmt.Errorf("unterminated array")
		}
		if sc.peek() == ']' {
			return nil
		}
		valStart := sc.i
		if err := sc.scanValue(); err != nil {
			return err
		}
		valEnd := sc.i
		child := tomlSpan{path: appendPath(path, strconv.Itoa(n)), kind: "kv", valStart: valStart, valEnd: valEnd, stmtStart: valStart, stmtEnd: valEnd, commentStart: -1}
		idx.add(child)
		if err := idx.indexValueChildren(source, child); err != nil {
			return err
		}
		n++
		sc.skipArraySpace()
		if sc.peek() == ',' {
			sc.i++
			continue
		}
		if sc.peek() == ']' {
			return nil
		}
		return fmt.Errorf("expected ',' or ']' in array")
	}
}

func (idx *tomlIndex) indexInline(source []byte, path []string, start, end int) error {
	sc := &tomlScanner{s: source, i: start}
	if sc.peek() != '{' {
		return nil
	}
	sc.i++
	for {
		sc.skipArraySpace()
		if sc.eof() || sc.i >= end {
			return fmt.Errorf("unterminated inline table")
		}
		if sc.peek() == '}' {
			return nil
		}
		keyStart := sc.i
		keys, err := sc.parseKeyPath()
		if err != nil {
			return err
		}
		sc.skipSpaceTab()
		if sc.peek() != '=' {
			return fmt.Errorf("expected '=' in inline table")
		}
		sc.i++
		sc.skipSpaceTab()
		valStart := sc.i
		if err := sc.scanValue(); err != nil {
			return err
		}
		valEnd := sc.i
		childPath := append(append([]string(nil), path...), keys...)
		child := tomlSpan{path: childPath, kind: "kv", keyStart: keyStart, valStart: valStart, valEnd: valEnd, stmtStart: keyStart, stmtEnd: valEnd, commentStart: -1}
		idx.add(child)
		if err := idx.indexValueChildren(source, child); err != nil {
			return err
		}
		sc.skipArraySpace()
		if sc.peek() == ',' {
			sc.i++
			continue
		}
		if sc.peek() == '}' {
			return nil
		}
		return fmt.Errorf("expected ',' or '}' in inline table")
	}
}

func (sc *tomlScanner) skipArraySpace() {
	for !sc.eof() {
		switch sc.peek() {
		case ' ', '\t', '\n', '\r':
			sc.i++
		case '#':
			sc.skipCommentOnly()
		default:
			return
		}
	}
}

func deleteTOMLPath(source []byte, idx *tomlIndex, path []string) ([]splice, error) {
	_ = source
	if span, ok := idx.lookup(path); ok {
		start := span.stmtStart
		if span.commentStart >= 0 {
			start = span.commentStart
		}
		return []splice{{start: start, end: span.stmtEnd}}, nil
	}
	var out []splice
	prefix := pathKey(path)
	for _, span := range idx.spans {
		key := pathKey(span.path)
		if key == prefix || strings.HasPrefix(key, prefix+"\x00") {
			start := span.stmtStart
			if span.commentStart >= 0 {
				start = span.commentStart
			}
			out = append(out, splice{start: start, end: span.stmtEnd})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("cannot delete missing TOML path %s", strings.Join(path, "."))
	}
	return out, nil
}

func insertTOMLKeys(source []byte, idx *tomlIndex, parent string, ops []tomlOp) (splice, error) {
	parentPath := []string{}
	if parent != "" {
		parentPath = strings.Split(parent, "\x00")
	}
	if span, ok := idx.lookup(parentPath); ok && span.kind == "kv" {
		return splice{}, fmt.Errorf("cannot insert into inline TOML value %s", strings.Join(parentPath, "."))
	}
	at := idx.insertOffset(source, parentPath)
	var buf bytes.Buffer
	if at > 0 && source[at-1] != '\n' {
		buf.WriteByte('\n')
	}
	needHeader := parent != "" && !idx.hasTable(parentPath)
	if needHeader {
		if _, isIndex := parentAsArrayIndex(parentPath); !isIndex {
			if at > 0 {
				buf.WriteByte('\n')
			}
			buf.WriteString("[" + joinTOMLKeys(parentPath) + "]\n")
		}
	}
	for _, op := range ops {
		key := op.path[len(op.path)-1]
		text, err := formatTOMLValue(op.value)
		if err != nil {
			return splice{}, err
		}
		buf.WriteString(formatTOMLKey(key) + " = " + text + "\n")
	}
	return splice{start: at, end: at, text: buf.Bytes()}, nil
}

func (idx *tomlIndex) insertOffset(source []byte, parent []string) int {
	if len(parent) == 0 {
		for _, span := range idx.spans {
			if span.kind == "table" || span.kind == "arraytable" {
				return span.stmtStart
			}
		}
		return len(source)
	}
	last := -1
	prefix := pathKey(parent)
	for _, span := range idx.spans {
		key := pathKey(span.path)
		if key == prefix || strings.HasPrefix(key, prefix+"\x00") {
			if span.stmtEnd > last {
				last = span.stmtEnd
			}
		}
	}
	if last >= 0 {
		return last
	}
	return len(source)
}

func parentAsArrayIndex(path []string) (int, bool) {
	if len(path) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(path[len(path)-1])
	return n, err == nil
}

func (idx *tomlIndex) hasTable(path []string) bool {
	if span, ok := idx.lookup(path); ok && (span.kind == "table" || span.kind == "arraytable") {
		return true
	}
	prefix := pathKey(path)
	for _, span := range idx.spans {
		if strings.HasPrefix(pathKey(span.path), prefix+"\x00") {
			return true
		}
	}
	return false
}

func applySplices(source []byte, splices []splice) []byte {
	sort.Slice(splices, func(i, j int) bool {
		if splices[i].start == splices[j].start {
			return splices[i].end > splices[j].end
		}
		return splices[i].start > splices[j].start
	})
	out := append([]byte(nil), source...)
	for _, sp := range splices {
		if sp.start < 0 {
			sp.start = 0
		}
		if sp.end > len(out) {
			sp.end = len(out)
		}
		next := make([]byte, 0, len(out)-(sp.end-sp.start)+len(sp.text))
		next = append(next, out[:sp.start]...)
		next = append(next, sp.text...)
		next = append(next, out[sp.end:]...)
		out = next
	}
	return out
}

func formatTOMLValue(v any) (string, error) {
	v = restoreNumbers(normalize(v))
	switch t := v.(type) {
	case nil:
		return "", fmt.Errorf("TOML cannot encode null")
	case bool:
		if t {
			return "true", nil
		}
		return "false", nil
	case int64:
		return strconv.FormatInt(t, 10), nil
	case float64:
		return formatJSONNumber(t), nil
	case string:
		return strconv.Quote(t), nil
	case []any:
		parts := make([]string, len(t))
		for i, item := range t {
			s, err := formatTOMLValue(item)
			if err != nil {
				return "", err
			}
			parts[i] = s
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case map[string]any:
		keys := sortedKeys(t)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			s, err := formatTOMLValue(t[k])
			if err != nil {
				return "", err
			}
			parts = append(parts, formatTOMLKey(k)+" = "+s)
		}
		return "{ " + strings.Join(parts, ", ") + " }", nil
	default:
		return "", fmt.Errorf("cannot encode %T as TOML", t)
	}
}

func formatTOMLKey(k string) string {
	if k == "" {
		return strconv.Quote(k)
	}
	for _, r := range k {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			continue
		}
		return strconv.Quote(k)
	}
	return k
}

func joinTOMLKeys(path []string) string {
	parts := make([]string, len(path))
	for i, p := range path {
		parts[i] = formatTOMLKey(p)
	}
	return strings.Join(parts, ".")
}
