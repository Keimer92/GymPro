// Command gen-manifest escribe el sync.schema.json del worker desde el registry
// Go de GymPro (la única fuente de verdad del contrato).
//
// Uso (desde la raíz del kit):
//
//	go run gympro/cmd/gen-manifest -namespace gympro -o worker/instances/gympro/sync.schema.json
package main

import (
	"flag"
	"fmt"
	"os"

	"gympro/internal/syncschema"
)

func main() {
	namespace := flag.String("namespace", "gympro", "namespace del proyecto, va impreso en el manifiesto")
	out := flag.String("o", "", "archivo de salida (por defecto stdout)")
	flag.Parse()

	raw, err := syncschema.Must().ManifestJSON(*namespace)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	raw = append(raw, '\n')

	if *out == "" {
		os.Stdout.Write(raw)
		return
	}
	if err := os.WriteFile(*out, raw, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "wrote", *out)
}
