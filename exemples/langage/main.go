// Commande langage : vérifie qu'un module parle le langage omniprésent de
// son contexte, dans le code, l'API et les libellés de l'écran.
//
//	go run . glossaire glossaire.yaml
//	go run . table glossaire.yaml sinistres
//	go run . verifie glossaire.yaml sinistres ./avant
package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1:]
	if len(a) < 2 {
		usage()
	}
	g, err := lireGlossaire(a[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch {
	case a[0] == "glossaire" && len(a) == 2:
		g.Resume(os.Stdout)
	case a[0] == "table" && len(a) == 3:
		if err := g.Table(os.Stdout, a[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case a[0] == "verifie" && len(a) == 4:
		cs, err := Analyse(g, a[2], a[3])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if !Rapport(os.Stdout, cs, a[2], a[3]) {
			os.Exit(1)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage : langage glossaire f.yaml | table f.yaml contexte | verifie f.yaml contextes dossier")
	os.Exit(2)
}
