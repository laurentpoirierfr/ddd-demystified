// Commande tableau : vérifie un tableau d'Event Storming décrit en YAML, et
// en dessine le SVG.
//
//	go run . verifie tableau.yaml
//	go run . svg tableau.yaml > tableau.svg
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 || (os.Args[1] != "verifie" && os.Args[1] != "svg") {
		fmt.Fprintln(os.Stderr, "usage : tableau verifie|svg fichier.yaml")
		os.Exit(2)
	}
	t, err := lire(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if os.Args[1] == "svg" {
		SVG(os.Stdout, t)
		return
	}
	if !Rapport(os.Stdout, t) {
		os.Exit(1)
	}
}
