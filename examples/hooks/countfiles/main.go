// Command countfiles is a minimal diffbrief hook. It reads the brief JSON
// from stdin and prints a one-line summary; diffbrief shows whatever a hook
// prints on stdout under "Notes from hook".
//
// Use it with: diffbrief --base main --hook "go run ./examples/hooks/countfiles"
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// brief lists only the fields this hook reads from the version 1 JSON schema.
type brief struct {
	Version int `json:"version"`
	Totals  struct {
		Files int `json:"files"`
	} `json:"totals"`
	Clusters []json.RawMessage `json:"clusters"`
}

func main() {
	var doc brief
	if err := json.NewDecoder(os.Stdin).Decode(&doc); err != nil {
		fmt.Fprintln(os.Stderr, "countfiles: reading brief JSON:", err)
		os.Exit(1)
	}
	if doc.Version != 1 {
		fmt.Fprintf(os.Stderr, "countfiles: unsupported brief version %d\n", doc.Version)
		os.Exit(1)
	}
	fmt.Printf("hook: %d files in %d clusters\n", doc.Totals.Files, len(doc.Clusters))
}
