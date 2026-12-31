package format

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

type Kind string

const (
	JSON Kind = "json"
	TOML Kind = "toml"
	YAML Kind = "yaml"
	CSV  Kind = "csv"
	Auto Kind = "auto"
)

func ParseKind(s string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return Auto, nil
	case "json":
		return JSON, nil
	case "toml":
		return TOML, nil
	case "yaml", "yml":
		return YAML, nil
	case "csv":
		return CSV, nil
	default:
		return "", fmt.Errorf("unknown format %q", s)
	}
}

func Detect(path string, fallback Kind) Kind {
	if fallback != Auto && fallback != "" {
		return fallback
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".toml":
		return TOML
	case ".yaml", ".yml":
		return YAML
	case ".csv":
		return CSV
	default:
		return JSON
	}
}

type Options struct {
	CSVHeader bool
}

func DefaultOptions() Options {
	return Options{CSVHeader: true}
}

func Decode(kind Kind, data []byte, opt Options) ([]any, error) {
	switch kind {
	case JSON, Auto, "":
		return decodeJSON(data)
	case TOML:
		return decodeTOML(data)
	case YAML:
		return decodeYAML(data)
	case CSV:
		return decodeCSV(data, opt.CSVHeader)
	default:
		return nil, fmt.Errorf("unknown format %q", kind)
	}
}

func Encode(kind Kind, values []any, opt Options) ([]byte, error) {
	switch kind {
	case JSON, Auto, "":
		return encodeJSON(values)
	case TOML:
		return encodeTOML(values)
	case YAML:
		return encodeYAML(values)
	case CSV:
		return encodeCSV(values, opt.CSVHeader)
	default:
		return nil, fmt.Errorf("unknown format %q", kind)
	}
}

func decodeJSON(data []byte) ([]any, error) {
	prepared, err := prepareJSONForDecode(data)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(prepared))
	dec.UseNumber()
	var out []any
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			if err == io.EOF {
				return out, nil
			}
			return nil, err
		}
		out = append(out, v)
	}
}

func decodeTOML(data []byte) ([]any, error) {
	var v any
	if err := toml.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	return []any{normalize(v)}, nil
}

func decodeYAML(data []byte) ([]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var out []any
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			if err == io.EOF {
				return out, nil
			}
			return nil, err
		}
		out = append(out, normalize(v))
	}
}

func decodeCSV(data []byte, header bool) ([]any, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if !header {
		rows := make([]any, len(records))
		for i, rec := range records {
			row := make([]any, len(rec))
			for j, cell := range rec {
				row[j] = cell
			}
			rows[i] = row
		}
		return []any{rows}, nil
	}
	if len(records) == 0 {
		return []any{[]any{}}, nil
	}
	head := records[0]
	rows := make([]any, 0, len(records)-1)
	for _, rec := range records[1:] {
		obj := make(map[string]any, len(head))
		for i, key := range head {
			if i < len(rec) {
				obj[key] = rec[i]
			} else {
				obj[key] = ""
			}
		}
		rows = append(rows, obj)
	}
	return []any{rows}, nil
}

func encodeJSON(values []any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	for _, v := range values {
		if err := enc.Encode(v); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func encodeTOML(values []any) ([]byte, error) {
	if len(values) == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	for i, v := range values {
		restored := restoreNumbers(v)
		m, ok := restored.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("TOML output requires an object, got %T", v)
		}
		if i > 0 {
			buf.WriteByte('\n')
		}
		if err := enc.Encode(m); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

var yamlEncode = func(enc *yaml.Encoder, v any) error { return enc.Encode(v) }
var yamlClose = func(enc *yaml.Encoder) error { return enc.Close() }
var csvWriteAll = func(w *csv.Writer, rows [][]string) error { return w.WriteAll(rows) }

func encodeYAML(values []any) (out []byte, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("yaml encode: %v", rec)
		}
	}()
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	for _, v := range values {
		if err := yamlEncode(enc, restoreNumbers(v)); err != nil {
			return nil, err
		}
	}
	if err := yamlClose(enc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeCSV(values []any, header bool) ([]byte, error) {
	if len(values) == 0 {
		return nil, nil
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	for _, v := range values {
		rows, err := csvRows(v, header)
		if err != nil {
			return nil, err
		}
		if err := csvWriteAll(w, rows); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func csvRows(v any, header bool) ([][]string, error) {
	arr, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("CSV output requires an array, got %T", v)
	}
	if len(arr) == 0 {
		return nil, nil
	}
	if header {
		if _, ok := arr[0].(map[string]any); ok {
			return csvFromObjects(arr)
		}
	}
	return csvFromArrays(arr)
}

func csvFromObjects(arr []any) ([][]string, error) {
	keys := objectKeys(arr)
	rows := [][]string{keys}
	for _, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("CSV output requires array of objects")
		}
		row := make([]string, len(keys))
		for i, k := range keys {
			row[i] = stringify(obj[k])
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func csvFromArrays(arr []any) ([][]string, error) {
	rows := make([][]string, 0, len(arr))
	for _, item := range arr {
		switch row := item.(type) {
		case []any:
			line := make([]string, len(row))
			for i, cell := range row {
				line[i] = stringify(cell)
			}
			rows = append(rows, line)
		default:
			rows = append(rows, []string{stringify(item)})
		}
	}
	return rows, nil
}

func objectKeys(arr []any) []string {
	seen := map[string]bool{}
	var keys []string
	for _, item := range arr {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for k := range obj {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	return keys
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case float64:
		return fmt.Sprint(t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		b, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(t)
		}
		return string(b)
	}
}

func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = normalize(val)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[fmt.Sprint(k)] = normalize(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = normalize(val)
		}
		return out
	case []map[string]any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = normalize(val)
		}
		return out
	case time.Time:
		return t.Format(time.RFC3339Nano)
	case json.Number:
		return t
	default:
		return t
	}
}

func JSONBytes(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(normalize(v)); err != nil {
		return nil, err
	}
	return bytes.TrimSpace(buf.Bytes()), nil
}
