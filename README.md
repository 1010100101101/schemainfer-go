# schemainfer-go

`schemainfer` reads JSONL records and emits a JSON Schema draft 2020-12 document. It is intended for log archives where records share a loose envelope but vary by event type.

## Quick start

```sh
git clone https://github.com/1010100101101/schemainfer-go
cd schemainfer-go
go run . samples.jsonl --out schema.json
```

Sample input:

```json
{"ts":"2024-01-01T00:00:00Z","level":"info","msg":"start","pid":42}
{"ts":"2024-01-01T00:00:01Z","level":"warn","msg":"retry","pid":42,"attempt":2}
```

Sample output excerpt:

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": "object",
  "properties": {
    "ts": { "type": "string" },
    "level": { "type": "string" },
    "msg": { "type": "string" },
    "pid": { "type": "number" },
    "attempt": { "type": "number" }
  },
  "required": ["level", "msg", "pid", "ts"]
}
```

## Inference model

The scanner reads one JSON value per non-empty line. Types are merged across records; a field is marked required only when it appears in every object record at that level. Arrays merge their element schemas. A field that is sometimes null receives a type union.

## CLI reference

| Flag | Default | Meaning |
| --- | --- | --- |
| `--out` | stdout | Output path. `-` also means stdout. |
| `--help` | | Print usage. |

Exit codes: `0` success, `1` read, parse, or write failure.

## Output format

- `$schema` is fixed to draft 2020-12.
- Object fields are sorted by the encoder.
- `required` lists only fields present in every object record.
- Heterogeneous scalar fields become type arrays.

## Development and tests

```sh
go test ./...
go vet ./...
gofmt -l .
```

The implementation uses only the Go standard library. The scanner buffer is raised to 4 MiB so log records with large payloads do not fail at the default token size.

## Limits and license

Inference is structural, not semantic: timestamps remain strings, and integer values are represented as `number`. Empty input is rejected. Released under the MIT License; see LICENSE.
