package main

import (
	"strings"
	"testing"
)

func TestRequiredIntersectionNestedObjects(t *testing.T) {
	input := `{"event":{"kind":"start","source":"api"}}
{"event":{"kind":"stop","code":3}}
`
	schema, err := InferReader(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	event := schema.Properties["event"]
	if event == nil {
		t.Fatal("event schema missing")
	}
	if got := strings.Join(event.Required, ","); got != "kind" {
		t.Fatalf("event required = %q", got)
	}
	if event.Properties["source"] == nil || event.Properties["code"] == nil {
		t.Fatal("optional properties missing")
	}
}
