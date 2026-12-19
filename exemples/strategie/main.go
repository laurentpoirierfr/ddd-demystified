// Commande strategie : les outils du DDD stratégique de la partie III.
//
//	go run . sousdomaines rapport|svg sousdomaines.yaml
package main

import (
	"fmt"
	"os"
)

func main() {
	a := os.Args[1:]
	if len(a) != 3 {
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
	fmt.Fprintln(os.Stderr, "usage : strategie sousdomaines rapport|svg f.yaml")
	os.Exit(2)
}
