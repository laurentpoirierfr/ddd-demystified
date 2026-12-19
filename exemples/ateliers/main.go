// Commande ateliers : les récits de Domain Storytelling et les cartes
// d'Example Mapping du chapitre II.4.
//
//	go run . recit verifie|svg recit.yaml
//	go run . carte svg carte.yaml
//	go run . carte joue v1|v2 carte.yaml
package main

import (
	"fmt"
	"os"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/ateliers/expertise"
)

func main() {
	a := os.Args[1:]
	switch {
	case len(a) == 3 && a[0] == "recit":
		r, err := lireRecit(a[2])
		echoue(err)
		switch a[1] {
		case "verifie":
			if !VerifieRecit(os.Stdout, r) {
				os.Exit(1)
			}
		case "svg":
			SVGRecit(os.Stdout, r)
		default:
			usage()
		}
	case len(a) == 3 && a[0] == "carte" && a[1] == "svg":
		c, err := lireCarte(a[2])
		echoue(err)
		SVGCarte(os.Stdout, c)
	case len(a) == 4 && a[0] == "carte" && a[1] == "joue":
		c, err := lireCarte(a[3])
		echoue(err)
		versions := map[string]func(expertise.Sinistre) bool{
			"v1": expertise.AvecExpertV1, "v2": expertise.AvecExpertV2}
		f, ok := versions[a[2]]
		if !ok {
			usage()
		}
		if !Execute(os.Stdout, c, a[2], f) {
			os.Exit(1)
		}
	default:
		usage()
	}
}

func echoue(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage : ateliers recit verifie|svg f.yaml | carte svg f.yaml | carte joue v1|v2 f.yaml")
	os.Exit(2)
}
