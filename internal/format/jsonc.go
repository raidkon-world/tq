package format

import (
	"bytes"
	"fmt"
	"unicode"
	"unicode/utf8"
)

// StripJSONComments replaces JSONC comments with spaces so that jq and
// encoding/json can parse the document. Newlines inside comments are kept so
// line numbers stay aligned with the original source.
func StripJSONComments(src []byte) ([]byte, bool, error) {
	out := make([]byte, len(src))
	copy(out, src)
	found := false
	i := 0
	for i < len(src) {
		c := src[i]
		if c == '"' {
			next, err := skipJSONString(src, i)
			if err != nil {
				return nil, false, err
			}
			i = next
			continue
		}
		if c == '/' && i+1 < len(src) {
			switch src[i+1] {
			case '/':
				found = true
				out[i] = ' '
				out[i+1] = ' '
				i += 2
				for i < len(src) && src[i] != '\n' {
					if src[i] != '\r' {
						out[i] = ' '
					}
					i++
				}
				continue
			case '*':
				found = true
				out[i] = ' '
				out[i+1] = ' '
				i += 2
				closed := false
				for i < len(src) {
					if src[i] == '*' && i+1 < len(src) && src[i+1] == '/' {
						out[i] = ' '
						out[i+1] = ' '
						i += 2
						closed = true
						break
					}
					if src[i] != '\n' && src[i] != '\r' {
						out[i] = ' '
					}
					i++
				}
				if !closed {
					return nil, false, fmt.Errorf("unterminated block comment")
				}
				continue
			}
		}
		i++
	}
	return out, found, nil
}

// HasJSONComments reports whether src contains JSONC // or /* */ comments.
func HasJSONComments(src []byte) (bool, error) {
	_, found, err := StripJSONComments(src)
	return found, err
}

func skipJSONString(src []byte, i int) (int, error) {
	if i >= len(src) || src[i] != '"' {
		return i, fmt.Errorf("expected string")
	}
	i++
	for i < len(src) {
		c := src[i]
		if c == '\\' {
			if i+1 >= len(src) {
				return len(src), fmt.Errorf("unterminated string")
			}
			i += 2
			continue
		}
		if c == '"' {
			return i + 1, nil
		}
		i++
	}
	return i, fmt.Errorf("unterminated string")
}

func prepareJSONForDecode(src []byte) ([]byte, error) {
	stripped, _, err := StripJSONComments(src)
	if err != nil {
		return nil, err
	}
	return replaceJSONSpecials(stripped), nil
}

func replaceJSONSpecials(src []byte) []byte {
	var buf bytes.Buffer
	buf.Grow(len(src))
	i := 0
	for i < len(src) {
		if src[i] == '"' {
			next, err := skipJSONString(src, i)
			if err != nil {
				buf.Write(src[i:])
				break
			}
			buf.Write(src[i:next])
			i = next
			continue
		}
		if _, n := jsonSpecialToken(src[i:]); n > 0 {
			buf.WriteString("null")
			i += n
			continue
		}
		buf.WriteByte(src[i])
		i++
	}
	return buf.Bytes()
}

func jsonSpecialToken(src []byte) (string, int) {
	tokens := []string{"-Infinity", "+Infinity", "Infinity", "-NaN", "+NaN", "NaN"}
	for _, tok := range tokens {
		if len(src) >= len(tok) && string(src[:len(tok)]) == tok {
			if len(src) > len(tok) {
				r, _ := utf8.DecodeRune(src[len(tok):])
				if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
					continue
				}
			}
			return tok, len(tok)
		}
	}
	return "", 0
}
