// Commande anticorruption : lit l'export du système historique et le
// traduit en contrats.
//
//	go run . brut historique/export.csv
//	go run . traduire historique/export.csv
//
// Et pour le chapitre III.6 (remplacer l'ancien système pas à pas) :
//
//	go run . aiguiller historique/export.csv
//	go run . doubler
//	go run . rendre historique/export.csv
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/acl"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "doubler" {
		doubler()
		return
	}
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage : anticorruption brut|traduire|aiguiller|rendre export.csv, ou anticorruption doubler")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = f.Close() }()
	es, err := historique.Lire(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	switch os.Args[1] {
	case "brut":
		fmt.Printf("%d enregistrements, 11 colonnes\n", len(es))
		fmt.Println("Valeurs des colonnes codées :")
		cols := []struct {
			nom string
			val func(historique.Enreg) []string
		}{
			{"CD_PROD", func(e historique.Enreg) []string { return []string{e.CdProd} }},
			{"CD_ETAT", func(e historique.Enreg) []string { return []string{e.CdEtat} }},
			{"CD_FRAC", func(e historique.Enreg) []string { return []string{e.CdFrac} }},
			{"LST_GAR", func(e historique.Enreg) []string { return strings.Split(e.LstGar, ",") }},
			{"CD_MOTIF_RES", func(e historique.Enreg) []string { return []string{e.CdMotifRes} }},
		}
		for _, c := range cols {
			vu := map[string]bool{}
			for _, e := range es {
				for _, v := range c.val(e) {
					if v != "" {
						vu[v] = true
					}
				}
			}
			var vs []string
			for v := range vu {
				vs = append(vs, v)
			}
			sort.Strings(vs)
			fmt.Printf("  %-13s %s\n", c.nom, strings.Join(vs, " "))
		}
		fmt.Println("Exemple :")
		e := es[0]
		fmt.Printf("  NUM_POL=%s CD_ETAT=%s DT_EFF=%s DT_ECH=%s MT_PRIME=%s CD_FRAC=%s\n",
			e.NumPol, e.CdEtat, e.DtEff, e.DtEch, e.MtPrime, e.CdFrac)
	case "traduire":
		n := 0
		for _, e := range es {
			c, err := acl.Traduire(e)
			if err != nil {
				fmt.Printf("REFUSÉ  %s : %s\n", e.NumPol, strings.ReplaceAll(err.Error(), "\n", " ; "))
				continue
			}
			n++
			var gs []string
			for _, g := range c.Garanties {
				gs = append(gs, string(g))
			}
			etat := string(c.Etat)
			if c.Resiliation != nil {
				etat += fmt.Sprintf(" le %s (%s)", c.Resiliation.Fin.Format(time.DateOnly), c.Resiliation.Motif)
			}
			fmt.Printf("ok      %s %s, %s\n        effet %s, %d,%02d € par an en %d fois\n        %s\n",
				c.Numero, c.Produit, etat, c.Effet.Format(time.DateOnly),
				c.PrimeAnnuelle/100, c.PrimeAnnuelle%100, c.Fractionnement, strings.Join(gs, ", "))
		}
		fmt.Printf("%d traduits, %d refusés, sur %d\n", n, len(es)-n, len(es))
	case "aiguiller":
		aiguiller(es)
	case "rendre":
		rendre(es)
	default:
		os.Exit(2)
	}
}
