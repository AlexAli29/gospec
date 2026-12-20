package gospec

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Keep the JSON number token intact across both directions. Converting even a
// whole number to float64 here can corrupt ordinary int64 and uint64 bounds.
type yamlNumber string

func (v yamlNumber) MarshalYAML() (any, error) {
	tag := "!!int"
	if strings.ContainsAny(string(v), ".eE") {
		tag = "!!float"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: string(v)}, nil
}
func forYAML(value any) any {
	switch v := value.(type) {
	case json.Number:
		return yamlNumber(v)
	case []any:
		for i, item := range v {
			v[i] = forYAML(item)
		}
	case Object:
		for key, item := range v {
			v[key] = forYAML(item)
		}
	}
	return value
}

func yamlValue(n *yaml.Node, depth int) (any, error) {
	if depth > 256 {
		return nil, fmt.Errorf("nesting limit exceeded")
	}
	switch n.Kind {
	case yaml.DocumentNode:
		if len(n.Content) != 1 {
			return nil, fmt.Errorf("expected one document")
		}
		return yamlValue(n.Content[0], depth)
	case yaml.MappingNode:
		values := Object{}
		if len(n.Content)%2 != 0 {
			return nil, fmt.Errorf("unpaired YAML key")
		}
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			if k.Kind != yaml.ScalarNode || k.ShortTag() == "!!merge" {
				return nil, fmt.Errorf("unsupported YAML key at line %d", k.Line)
			}
			if _, ok := values[k.Value]; ok {
				return nil, fmt.Errorf("duplicate key %q at line %d", k.Value, k.Line)
			}
			value, err := yamlValue(n.Content[i+1], depth+1)
			if err != nil {
				return nil, err
			}
			values[k.Value] = value
		}
		return values, nil
	case yaml.SequenceNode:
		values := make([]any, len(n.Content))
		for i, item := range n.Content {
			child, err := yamlValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			values[i] = child
		}
		return values, nil
	case yaml.ScalarNode:
		tag := n.ShortTag()
		if (tag == "!!int" || tag == "!!float") && len(n.Value) > 0 && strings.ContainsRune("-0123456789", rune(n.Value[0])) && json.Valid([]byte(n.Value)) {
			return json.Number(n.Value), nil
		}
		if tag == "!!str" || tag == "!!timestamp" {
			return n.Value, nil
		}
		var scalar any
		if err := n.Decode(&scalar); err != nil {
			return nil, err
		}
		return scalar, nil
	default:
		return nil, fmt.Errorf("YAML aliases and merge keys are disabled")
	}
}
