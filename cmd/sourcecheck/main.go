package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"mi-noticiero/internal/catalog"
	"mi-noticiero/internal/config"
	"mi-noticiero/internal/sources"
	"os"
	"path/filepath"
)

func main() {
	input := flag.String("input", "catalog/sources.json", "Catálogo de entrada")
	output := flag.String("output", "docs/validation/sources.json", "Informe JSON")
	flag.Parse()
	if err := run(*input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(input, output string) error {
	b, e := os.ReadFile(input)
	if e != nil {
		return e
	}
	c, e := catalog.Parse(b)
	if e != nil {
		return e
	}
	client := sources.NewHTTPClient()
	credentials, e := config.OpenCredentials(filepath.Join(os.TempDir(), "mi-noticiero-sourcecheck"))
	if e != nil {
		return e
	}
	registry := sources.NewRegistry(client, credentials, c)
	reports := []sources.ProbeReport{}
	failed := false
	for _, s := range c.Sources {
		if !s.Enabled {
			continue
		}
		adapter, ok := registry.Get(s.Kind)
		if !ok {
			continue
		}
		r, e := sources.Probe(context.Background(), adapter, s)
		if e != nil {
			failed = true
		}
		reports = append(reports, r)
	}
	b, e = json.MarshalIndent(reports, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(output), 0755); e != nil {
		return e
	}
	if e = os.WriteFile(output, append(b, '\n'), 0644); e != nil {
		return e
	}
	fmt.Printf("%d fuentes comprobadas; informe: %s\n", len(reports), output)
	if failed {
		return fmt.Errorf("una o más fuentes fallaron; consultar informe")
	}
	return nil
}
