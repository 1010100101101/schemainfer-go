package main

import (
	"strings"
	"testing"
)

func TestInferReaderMergesRequired(t *testing.T) {
	input := `{"ts":"2024-01-01T00:00:00Z","level":"info","pid":42}
{"ts":"2024-01-01T00:00:01Z","level":"warn","pid":43,"attempt":2}
`
	schema, err := InferReader(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if got := schema.Type; got != "object" {
		t.Fatalf("root type = %#v", got)
	}
	if got := strings.Join(schema.Required, ","); got != "level,pid,ts" {
		t.Fatalf("required = %q", got)
	}
	if schema.Properties["attempt"] == nil {
		t.Fatal("attempt property missing")
	}
}

func TestInferReaderNestedAndArray(t *testing.T) {
	input := `{"event":{"kind":"start"},"tags":["a","b"]}
{"event":{"kind":"stop","code":3},"tags":["c"]}
`
	schema, err := InferReader(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	event := schema.Properties["event"]
	if event == nil || event.Properties["code"] == nil {
		t.Fatal("nested event schema missing")
	}
	if got := strings.Join(event.Required, ","); got != "kind" {
		t.Fatalf("event required = %q", got)
	}
	tags := schema.Properties["tags"]
	if tags == nil || tags.Items == nil {
		t.Fatal("array item schema missing")
	}
	if got := tags.Items.Type; got != "string" {
		t.Fatalf("array item type = %#v", got)
	}
}

func TestInferReaderNullUnion(t *testing.T) {
	input := `{"a":1}
{"a":null}
`
	schema, err := InferReader(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	types, ok := schema.Properties["a"].Type.([]string)
	if !ok {
		t.Fatalf("type = %#v", schema.Properties["a"].Type)
	}
	if !contains(types, "number") || !contains(types, "null") {
		t.Fatalf("types = %v", types)
	}
}

func TestInferReaderRejectsInvalidLine(t *testing.T) {
	_, err := InferReader(strings.NewReader("{}\nnot-json\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("err = %v", err)
	}
}

func TestInferReaderRejectsEmptyInput(t *testing.T) {
	_, err := InferReader(strings.NewReader("\n\n"))
	if err == nil || !strings.Contains(err.Error(), "no JSON records") {
		t.Fatalf("err = %v", err)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
