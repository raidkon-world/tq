package format

import (
	"fmt"
)

// Rewrite reapplies values onto an original JSON, TOML, or YAML document while
// keeping comments, key order, and unchanged source text whenever the result
// still matches the original data model.
func Rewrite(kind Kind, source []byte, values []any) ([]byte, error) {
	switch kind {
	case JSON, Auto, "":
		return rewriteJSON(source, values)
	case TOML:
		return rewriteTOML(source, values)
	case YAML:
		return rewriteYAML(source, values)
	default:
		return nil, fmt.Errorf("rewrite is supported for JSON, TOML and YAML, got %q", kind)
	}
}

func decodeOne(kind Kind, source []byte) (any, []any, error) {
	vals, err := Decode(kind, source, DefaultOptions())
	if err != nil {
		return nil, nil, err
	}
	if len(vals) == 0 {
		return map[string]any{}, vals, nil
	}
	return vals[0], vals, nil
}
