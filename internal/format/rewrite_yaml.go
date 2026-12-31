package format

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"gopkg.in/yaml.v3"
)

var yamlRewriteMarshal = marshalYAMLNodes
var yamlPatchError error
var yamlCloseRewrite = func(enc *yaml.Encoder) error { return enc.Close() }
var parseYAMLNodesFn = parseYAMLNodes

func rewriteYAML(source []byte, values []any) ([]byte, error) {
	_, docs, err := decodeOne(YAML, source)
	if err != nil {
		return nil, err
	}
	if yamlIdentity(docs, values) {
		return append([]byte(nil), source...), nil
	}
	nodes, err := parseYAMLNodesFn(source)
	if err != nil {
		return nil, err
	}
	if len(nodes) == 0 {
		nodes = []*yaml.Node{emptyYAMLDocument()}
	}
	if err := patchYAMLDocuments(nodes, docs, values); err != nil {
		return nil, err
	}
	return yamlRewriteMarshal(nodes)
}

func yamlIdentity(docs, values []any) bool {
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

func parseYAMLNodes(source []byte) ([]*yaml.Node, error) {
	dec := yaml.NewDecoder(bytes.NewReader(source))
	var nodes []*yaml.Node
	for {
		var n yaml.Node
		if err := dec.Decode(&n); err != nil {
			if err == io.EOF {
				return nodes, nil
			}
			return nil, err
		}
		nodes = append(nodes, &n)
	}
}

func emptyYAMLDocument() *yaml.Node {
	return &yaml.Node{
		Kind: yaml.DocumentNode,
		Content: []*yaml.Node{{
			Kind: yaml.MappingNode,
			Tag:  "!!map",
		}},
	}
}

func patchYAMLDocuments(nodes []*yaml.Node, docs, values []any) error {
	if len(values) == 0 {
		return fmt.Errorf("YAML rewrite produced no values")
	}
	if len(nodes) == 1 && len(values) == 1 {
		return patchYAMLNode(documentRoot(nodes[0]), values[0])
	}
	if len(values) == len(nodes) {
		for i := range values {
			if err := patchYAMLNode(documentRoot(nodes[i]), values[i]); err != nil {
				return err
			}
		}
		return nil
	}
	if len(nodes) == 1 && len(docs) == 1 {
		return patchYAMLNode(documentRoot(nodes[0]), values)
	}
	return fmt.Errorf("YAML rewrite cannot map %d result(s) onto %d document(s)", len(values), len(nodes))
}

func documentRoot(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.DocumentNode {
		if len(n.Content) == 0 {
			n.Content = []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}
		}
		return n.Content[0]
	}
	return n
}

func patchYAMLNode(n *yaml.Node, value any) error {
	if yamlPatchError != nil {
		return yamlPatchError
	}
	value = restoreNumbers(normalize(value))
	switch v := value.(type) {
	case map[string]any:
		return patchYAMLMap(n, v)
	case []any:
		return patchYAMLSeq(n, v)
	default:
		patchYAMLScalar(n, v)
		return nil
	}
}

func patchYAMLMap(n *yaml.Node, value map[string]any) error {
	if n.Kind != yaml.MappingNode {
		replaceYAMLNode(n, value)
		return nil
	}
	seen := map[string]bool{}
	out := make([]*yaml.Node, 0, len(n.Content)+len(value)*2)
	for i := 0; i+1 < len(n.Content); i += 2 {
		keyNode := n.Content[i]
		valNode := n.Content[i+1]
		key := keyNode.Value
		next, ok := value[key]
		if !ok {
			continue
		}
		seen[key] = true
		if err := patchYAMLNode(valNode, next); err != nil {
			return err
		}
		out = append(out, keyNode, valNode)
	}
	for _, key := range orderedNewKeys(n, value, seen) {
		keyNode := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
		valNode := &yaml.Node{}
		replaceYAMLNode(valNode, value[key])
		out = append(out, keyNode, valNode)
	}
	n.Content = out
	n.Kind = yaml.MappingNode
	n.Tag = "!!map"
	return nil
}

func orderedNewKeys(_ *yaml.Node, value map[string]any, seen map[string]bool) []string {
	keys := make([]string, 0)
	for k := range value {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	// Keep insertion deterministic without forcing original key order changes.
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

func patchYAMLSeq(n *yaml.Node, value []any) error {
	if n.Kind != yaml.SequenceNode {
		replaceYAMLNode(n, value)
		return nil
	}
	out := make([]*yaml.Node, len(value))
	for i, item := range value {
		if i < len(n.Content) {
			node := n.Content[i]
			if err := patchYAMLNode(node, item); err != nil {
				return err
			}
			out[i] = node
			continue
		}
		node := &yaml.Node{}
		replaceYAMLNode(node, item)
		out[i] = node
	}
	n.Content = out
	n.Kind = yaml.SequenceNode
	n.Tag = "!!seq"
	return nil
}

func patchYAMLScalar(n *yaml.Node, value any) {
	if n.Kind == yaml.ScalarNode && scalarEqual(n, value) {
		return
	}
	replaceYAMLNode(n, value)
}

func scalarEqual(n *yaml.Node, value any) bool {
	var cur any
	if err := n.Decode(&cur); err != nil {
		return false
	}
	return valuesEqual(normalize(cur), value)
}

func replaceYAMLNode(n *yaml.Node, value any) {
	head, line, foot := n.HeadComment, n.LineComment, n.FootComment
	style := n.Style
	built := valueToYAMLNode(restoreNumbers(normalize(value)))
	*n = *built
	n.HeadComment, n.LineComment, n.FootComment = head, line, foot
	if style != 0 && n.Kind == yaml.ScalarNode {
		n.Style = style
	}
}

func valueToYAMLNode(value any) *yaml.Node {
	switch v := value.(type) {
	case map[string]any:
		n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		for i := 0; i < len(keys); i++ {
			for j := i + 1; j < len(keys); j++ {
				if keys[j] < keys[i] {
					keys[i], keys[j] = keys[j], keys[i]
				}
			}
		}
		for _, k := range keys {
			n.Content = append(n.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
				valueToYAMLNode(v[k]),
			)
		}
		return n
	case []any:
		n := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, item := range v {
			n.Content = append(n.Content, valueToYAMLNode(item))
		}
		return n
	case nil:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"}
	case bool:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: strconv.FormatBool(v)}
	case int64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.FormatInt(v, 10)}
	case float64:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!float", Value: formatJSONNumber(v)}
	case string:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
	default:
		return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: stringify(v)}
	}
}

func marshalYAMLNodes(nodes []*yaml.Node) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	for _, n := range nodes {
		if err := enc.Encode(n); err != nil {
			_ = enc.Close()
			return nil, err
		}
	}
	if err := yamlCloseRewrite(enc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
