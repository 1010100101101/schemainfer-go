package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type schemaDoc struct {
	Schema     string                `json:"$schema"`
	Type       any                   `json:"type,omitempty"`
	Properties map[string]*schemaDoc `json:"properties,omitempty"`
	Required   []string              `json:"required,omitempty"`
	Items      *schemaDoc            `json:"items,omitempty"`
}

type node struct {
	types    map[string]bool
	props    map[string]*node
	required map[string]bool
	items    *node
}

func newNode(kind string) *node {
	return &node{types: map[string]bool{kind: true}}
}

func inferValue(v any) *node {
	switch x := v.(type) {
	case nil:
		return newNode("null")
	case bool:
		return newNode("boolean")
	case float64:
		return newNode("number")
	case string:
		return newNode("string")
	case []any:
		n := newNode("array")
		for _, item := range x {
			n.items = merge(n.items, inferValue(item))
		}
		return n
	case map[string]any:
		n := newNode("object")
		n.props = make(map[string]*node, len(x))
		n.required = make(map[string]bool, len(x))
		for key, value := range x {
			n.props[key] = inferValue(value)
			n.required[key] = true
		}
		return n
	default:
		return newNode("null")
	}
}

func merge(a, b *node) *node {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	for kind := range b.types {
		a.types[kind] = true
	}
	if a.types["object"] && b.types["object"] {
		if a.props == nil {
			a.props = map[string]*node{}
		}
		for key, prop := range b.props {
			a.props[key] = merge(a.props[key], prop)
		}
		if a.required == nil {
			a.required = map[string]bool{}
		}
		for key := range a.required {
			if !b.required[key] {
				delete(a.required, key)
			}
		}
	}
	if a.types["array"] && b.types["array"] {
		a.items = merge(a.items, b.items)
	}
	return a
}

func toSchema(n *node) *schemaDoc {
	if n == nil {
		return nil
	}
	doc := &schemaDoc{Schema: "https://json-schema.org/draft/2020-12/schema"}
	types := orderedTypes(n.types)
	if len(types) == 1 {
		doc.Type = types[0]
	} else if len(types) > 1 {
		doc.Type = types
	}
	if len(n.props) > 0 {
		doc.Properties = make(map[string]*schemaDoc, len(n.props))
		for key, prop := range n.props {
			doc.Properties[key] = toSchema(prop)
		}
	}
	if len(n.required) > 0 {
		doc.Required = sortedKeys(n.required)
	}
	if n.items != nil {
		doc.Items = toSchema(n.items)
	}
	return doc
}

func typeRank(kind string) int {
	switch kind {
	case "object":
		return 0
	case "array":
		return 1
	case "string":
		return 2
	case "number":
		return 3
	case "boolean":
		return 4
	case "null":
		return 5
	default:
		return 99
	}
}

func orderedTypes(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for kind := range set {
		out = append(out, kind)
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := typeRank(out[i]), typeRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

func sortedKeys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func InferFile(path string) (*schemaDoc, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return InferReader(file)
}

func InferReader(r io.Reader) (*schemaDoc, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var root *node
	records := 0
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var value any
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		root = merge(root, inferValue(value))
		records++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if records == 0 {
		return nil, errors.New("no JSON records found")
	}
	return toSchema(root), nil
}
