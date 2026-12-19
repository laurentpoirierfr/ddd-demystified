// Commande strategie : les outils du DDD stratégique de la partie III.
//
//	go run . sousdomaines rapport|svg sousdomaines.yaml
//	go run . carte rapport|svg carte.yaml
//	go run . impact Contrats carte.yaml
//	go run . equipes compare equipes.yaml
//	go run . equipes detail equipes.yaml "par couche"
//	go run . equipes relations equipes.yaml "par contexte" carte.yaml
package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1:]
	if len(a) < 3 {
		usage()
	}
	switch a[0] {
	case "sousdomaines":
		c, err := lireCarte(a[2])
		echoue(err)
		switch a[1] {
		case "rapport":
			Rapport(os.Stdout, c)
		case "svg":
			SVG(os.Stdout, c)
		default:
			usage()
		}
	case "carte":
		c, err := lireCarteContextes(a[2])
		echoue(err)
		switch a[1] {
		case "rapport":
			if !c.Rapport(os.Stdout) {
				os.Exit(1)
			}
		case "svg":
			c.SVG(os.Stdout)
		default:
			usage()
		}
	case "impact":
		c, err := lireCarteContextes(a[2])
		echoue(err)
		c.Impact(os.Stdout, a[1])
	case "equipes":
		o, err := lireOrganisations(a[2])
		echoue(err)
		switch a[1] {
		case "compare":
			o.Compare(os.Stdout)
		case "detail":
			o.Detail(os.Stdout, a[3])
		case "relations":
			c, err := lireCarteContextes(a[4])
			echoue(err)
			if !o.Relations(os.Stdout, a[3], c) {
				os.Exit(1)
			}
		default:
			usage()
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
	fmt.Fprintln(os.Stderr, "usage : strategie sousdomaines rapport|svg f.yaml | carte rapport|svg f.yaml | impact contexte f.yaml | equipes compare|detail|relations …")
	os.Exit(2)
}
