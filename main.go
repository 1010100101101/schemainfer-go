package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
)

const usageText = `Usage: schemainfer samples.jsonl [--out schema.json]

Reads JSONL records from a file and writes an inferred JSON Schema draft
2020-12 document. Use --out - or omit --out to write to stdout.`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "schemainfer:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("schemainfer", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "output path; omit or use - for stdout")
	fs.Usage = func() {
		fmt.Fprintln(stderr, usageText)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("expected one input file")
	}
	schema, err := InferFile(fs.Arg(0))
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if *out == "" || *out == "-" {
		_, err = stdout.Write(data)
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}
