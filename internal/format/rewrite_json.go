package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

var parseJSONNodesFn = parseJSONNodes
var marshalJSONKey = json.Marshal

type jsonNode struct {
	start, end int
	kind       byte
	close      int
	members    []jsonMember
	elems      []*jsonNode
}

type jsonMember struct {
	key        string
	keyStart   int
	keyEnd     int
	val        *jsonNode
	commaStart int
	commaEnd   int
}

type jsonSplice struct {
	start, end int
	repl       []byte
}

func rewriteJSON(source []byte, values []any) ([]byte, error) {
	_, docs, err := decodeOne(JSON, source)
	if err != nil {
		return nil, err
	}
	if jsonIdentity(docs, values) {
		return append([]byte(nil), source...), nil
	}
	if len(values) == 0 {
		return nil, fmt.Errorf("JSON rewrite produced no values")
	}
	nodes, err := parseJSONNodesFn(source)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("JSON rewrite found no values")
	}
	var splices []jsonSplice
	switch {
	case len(nodes) == 1 && len(values) == 1:
		s, err := patchJSONNode(source, nodes[0], docs[0], values[0])
		if err != nil {
			return nil, err
		}
		splices = append(splices, s...)
	case len(nodes) == len(values):
		for i := range values {
			s, err := patchJSONNode(source, nodes[i], docs[i], values[i])
			if err != nil {
				return nil, err
			}
			splices = append(splices, s...)
		}
	default:
		return nil, fmt.Errorf("JSON rewrite cannot map %d result(s) onto %d document(s)", len(values), len(nodes))
	}
	out := applyJSONSplices(source, splices)
	if _, err := Decode(JSON, out, DefaultOptions()); err != nil {
		return nil, fmt.Errorf("JSON rewrite produced invalid document: %w", err)
	}
	return out, nil
}

func jsonIdentity(docs, values []any) bool {
	if len(docs) != len(values) {
		return false
	}
	for i := range docs {
		if !valuesEqual(docs[i], values[i]) {
			return false
		}
	}
	return true
}

func parseJSONNodes(source []byte) ([]*jsonNode, error) {
	p := &jsonParser{src: source}
	var nodes []*jsonNode
	for {
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.i >= len(p.src) {
			return nodes, nil
		}
		n, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
}

type jsonParser struct {
	src []byte
	i   int
}

func (p *jsonParser) skip() error {
	for p.i < len(p.src) {
		c := p.src[p.i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			p.i++
			continue
		}
		if c == '/' && p.i+1 < len(p.src) {
			if p.src[p.i+1] == '/' {
				p.i += 2
				for p.i < len(p.src) && p.src[p.i] != '\n' {
					p.i++
				}
				continue
			}
			if p.src[p.i+1] == '*' {
				p.i += 2
				closed := false
				for p.i < len(p.src) {
					if p.src[p.i] == '*' && p.i+1 < len(p.src) && p.src[p.i+1] == '/' {
						p.i += 2
						closed = true
						break
					}
					p.i++
				}
				if !closed {
					return fmt.Errorf("unterminated block comment")
				}
				continue
			}
		}
		return nil
	}
	return nil
}

func (p *jsonParser) parseValue() (*jsonNode, error) {
	if err := p.skip(); err != nil {
		return nil, err
	}
	if p.i >= len(p.src) {
		return nil, fmt.Errorf("unexpected end of JSON input")
	}
	start := p.i
	switch p.src[p.i] {
	case '{':
		return p.parseObject(start)
	case '[':
		return p.parseArray(start)
	case '"':
		end, err := skipJSONString(p.src, p.i)
		if err != nil {
			return nil, err
		}
		p.i = end
		return &jsonNode{start: start, end: end, kind: '"'}, nil
	case 't':
		return p.parseLiteral(start, "true", 't')
	case 'f':
		return p.parseLiteral(start, "false", 'f')
	case 'n':
		return p.parseLiteral(start, "null", 'n')
	case 'N':
		return p.parseLiteral(start, "NaN", 'N')
	case 'I':
		return p.parseLiteral(start, "Infinity", 'I')
	default:
		if p.src[p.i] == '-' || p.src[p.i] == '+' || (p.src[p.i] >= '0' && p.src[p.i] <= '9') {
			if _, n := jsonSpecialToken(p.src[p.i:]); n > 0 {
				p.i += n
				return &jsonNode{start: start, end: p.i, kind: 'N'}, nil
			}
			return p.parseNumber(start)
		}
		return nil, fmt.Errorf("invalid JSON value at byte %d", p.i)
	}
}

func (p *jsonParser) parseLiteral(start int, lit string, kind byte) (*jsonNode, error) {
	if p.i+len(lit) > len(p.src) || string(p.src[p.i:p.i+len(lit)]) != lit {
		return nil, fmt.Errorf("invalid JSON literal at byte %d", start)
	}
	p.i += len(lit)
	return &jsonNode{start: start, end: p.i, kind: kind}, nil
}

func (p *jsonParser) parseNumber(start int) (*jsonNode, error) {
	i := p.i
	if i < len(p.src) && (p.src[i] == '+' || p.src[i] == '-') {
		i++
	}
	if i >= len(p.src) || p.src[i] < '0' || p.src[i] > '9' {
		return nil, fmt.Errorf("invalid JSON number at byte %d", start)
	}
	for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
		i++
	}
	if i < len(p.src) && p.src[i] == '.' {
		i++
		for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
			i++
		}
	}
	if i < len(p.src) && (p.src[i] == 'e' || p.src[i] == 'E') {
		i++
		if i < len(p.src) && (p.src[i] == '+' || p.src[i] == '-') {
			i++
		}
		if i >= len(p.src) || p.src[i] < '0' || p.src[i] > '9' {
			return nil, fmt.Errorf("invalid JSON number at byte %d", start)
		}
		for i < len(p.src) && p.src[i] >= '0' && p.src[i] <= '9' {
			i++
		}
	}
	p.i = i
	return &jsonNode{start: start, end: i, kind: '0'}, nil
}

func (p *jsonParser) parseObject(start int) (*jsonNode, error) {
	p.i++
	n := &jsonNode{start: start, kind: '{'}
	if err := p.skip(); err != nil {
		return nil, err
	}
	if p.i < len(p.src) && p.src[p.i] == '}' {
		n.close = p.i
		p.i++
		n.end = p.i
		return n, nil
	}
	for {
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.i >= len(p.src) || p.src[p.i] != '"' {
			return nil, fmt.Errorf("expected object key at byte %d", p.i)
		}
		keyStart := p.i
		keyEnd, err := skipJSONString(p.src, p.i)
		if err != nil {
			return nil, err
		}
		var key string
		if err := json.Unmarshal(p.src[keyStart:keyEnd], &key); err != nil {
			return nil, err
		}
		p.i = keyEnd
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.i >= len(p.src) || p.src[p.i] != ':' {
			return nil, fmt.Errorf("expected ':' at byte %d", p.i)
		}
		p.i++
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		m := jsonMember{key: key, keyStart: keyStart, keyEnd: keyEnd, val: val, commaStart: -1, commaEnd: -1}
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.i < len(p.src) && p.src[p.i] == ',' {
			m.commaStart = p.i
			p.i++
			m.commaEnd = p.i
			n.members = append(n.members, m)
			if err := p.skip(); err != nil {
				return nil, err
			}
			if p.i < len(p.src) && p.src[p.i] == '}' {
				n.close = p.i
				p.i++
				n.end = p.i
				return n, nil
			}
			continue
		}
		n.members = append(n.members, m)
		if p.i < len(p.src) && p.src[p.i] == '}' {
			n.close = p.i
			p.i++
			n.end = p.i
			return n, nil
		}
		return nil, fmt.Errorf("expected ',' or '}' at byte %d", p.i)
	}
}

func (p *jsonParser) parseArray(start int) (*jsonNode, error) {
	p.i++
	n := &jsonNode{start: start, kind: '['}
	if err := p.skip(); err != nil {
		return nil, err
	}
	if p.i < len(p.src) && p.src[p.i] == ']' {
		n.close = p.i
		p.i++
		n.end = p.i
		return n, nil
	}
	for {
		val, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		n.elems = append(n.elems, val)
		if err := p.skip(); err != nil {
			return nil, err
		}
		if p.i < len(p.src) && p.src[p.i] == ',' {
			p.i++
			if err := p.skip(); err != nil {
				return nil, err
			}
			if p.i < len(p.src) && p.src[p.i] == ']' {
				n.close = p.i
				p.i++
				n.end = p.i
				return n, nil
			}
			continue
		}
		if p.i < len(p.src) && p.src[p.i] == ']' {
			n.close = p.i
			p.i++
			n.end = p.i
			return n, nil
		}
		return nil, fmt.Errorf("expected ',' or ']' at byte %d", p.i)
	}
}

func patchJSONNode(source []byte, node *jsonNode, cur, next any) ([]jsonSplice, error) {
	cur = canonicalize(cur)
	next = canonicalize(restoreNumbers(next))
	if valuesEqual(cur, next) {
		return nil, nil
	}
	curMap, curIsMap := cur.(map[string]any)
	nextMap, nextIsMap := next.(map[string]any)
	if node.kind == '{' && curIsMap && nextIsMap {
		return patchJSONObject(source, node, curMap, nextMap)
	}
	curArr, curIsArr := cur.([]any)
	nextArr, nextIsArr := next.([]any)
	if node.kind == '[' && curIsArr && nextIsArr && len(curArr) == len(nextArr) && len(node.elems) == len(curArr) {
		var splices []jsonSplice
		for i := range nextArr {
			s, err := patchJSONNode(source, node.elems[i], curArr[i], nextArr[i])
			if err != nil {
				return nil, err
			}
			splices = append(splices, s...)
		}
		return splices, nil
	}
	repl, err := marshalJSONValue(next)
	if err != nil {
		return nil, err
	}
	return []jsonSplice{{start: node.start, end: node.end, repl: repl}}, nil
}

func patchJSONObject(source []byte, node *jsonNode, cur, next map[string]any) ([]jsonSplice, error) {
	var splices []jsonSplice
	seen := map[string]bool{}
	for i, m := range node.members {
		seen[m.key] = true
		nv, ok := next[m.key]
		if !ok {
			splices = append(splices, deleteJSONMember(node, i))
			continue
		}
		s, err := patchJSONNode(source, m.val, cur[m.key], nv)
		if err != nil {
			return nil, err
		}
		splices = append(splices, s...)
	}
	var added []string
	for k := range next {
		if !seen[k] {
			added = append(added, k)
		}
	}
	sort.Strings(added)
	if len(added) > 0 {
		ins, err := insertJSONMembers(source, node, next, added)
		if err != nil {
			return nil, err
		}
		splices = append(splices, ins)
	}
	return splices, nil
}

func deleteJSONMember(node *jsonNode, i int) jsonSplice {
	m := node.members[i]
	start := m.keyStart
	end := m.val.end
	if m.commaStart >= 0 {
		end = m.commaEnd
		return jsonSplice{start: start, end: end}
	}
	if i > 0 {
		prev := node.members[i-1]
		if prev.commaStart >= 0 {
			start = prev.commaStart
		}
	}
	return jsonSplice{start: start, end: end}
}

func insertJSONMembers(source []byte, node *jsonNode, next map[string]any, keys []string) (jsonSplice, error) {
	var buf bytes.Buffer
	multiline := bytes.Contains(source[node.start:node.end], []byte{'\n'})
	needComma := len(node.members) > 0
	if needComma && node.members[len(node.members)-1].commaStart >= 0 {
		needComma = false
	}
	if needComma {
		buf.WriteByte(',')
	}
	for i, k := range keys {
		if multiline {
			buf.WriteByte('\n')
			buf.WriteString("  ")
		} else if i > 0 || needComma || len(node.members) > 0 {
			buf.WriteByte(' ')
		}
		kb, err := marshalJSONKey(k)
		if err != nil {
			return jsonSplice{}, err
		}
		vb, err := marshalJSONValue(next[k])
		if err != nil {
			return jsonSplice{}, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		if !multiline {
			buf.WriteByte(' ')
		} else {
			buf.WriteByte(' ')
		}
		buf.Write(vb)
		if i < len(keys)-1 {
			buf.WriteByte(',')
		}
	}
	if multiline {
		buf.WriteByte('\n')
	}
	return jsonSplice{start: node.close, end: node.close, repl: buf.Bytes()}, nil
}

func marshalJSONValue(v any) ([]byte, error) {
	return json.Marshal(restoreNumbers(normalize(v)))
}

func applyJSONSplices(source []byte, splices []jsonSplice) []byte {
	sort.Slice(splices, func(i, j int) bool {
		if splices[i].start == splices[j].start {
			return splices[i].end > splices[j].end
		}
		return splices[i].start > splices[j].start
	})
	out := append([]byte(nil), source...)
	for _, s := range splices {
		if s.start < 0 || s.end > len(out) || s.start > s.end {
			continue
		}
		next := make([]byte, 0, len(out)-(s.end-s.start)+len(s.repl))
		next = append(next, out[:s.start]...)
		next = append(next, s.repl...)
		next = append(next, out[s.end:]...)
		out = next
	}
	return out
}
