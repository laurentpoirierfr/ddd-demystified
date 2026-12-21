package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Affiche le registre des menaces, vu par contexte, par catégorie STRIDE et
// par exigence ; puis les écarts avec les contrats publiés.
func main() {
	exemples := flag.String("exemples", "..", "le dossier des exemples (contrats, sinistres, espace-assure)")
	droits := flag.Bool("droits", false, "afficher seulement qui peut faire quoi, acteur par acteur")
	flag.Parse()
	r, err := lireRegistre()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	publiees, err := operationsPubliees(*exemples)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *droits {
		afficherDroits(r)
		return
	}
	type ligne struct{ nom, stride, quoi string }
	var toutes []ligne
	for _, src := range []map[string]Entree{r.Operations, r.Flux} {
		for _, nom := range cles(src) {
			for _, m := range src[nom].Menaces {
				toutes = append(toutes, ligne{nom, m.Stride, m.Quoi})
			}
		}
	}

	fmt.Printf("== Le registre : %d opérations publiées, %d flux de messages, %d menaces\n",
		len(publiees), len(r.Flux), len(toutes))
	for _, ctx := range []string{"contrats", "sinistres", "espace", "redpanda", "nats"} {
		ops, n := 0, 0
		for _, src := range []map[string]Entree{r.Operations, r.Flux} {
			for nom, en := range src {
				if strings.HasPrefix(nom, ctx+".") {
					ops++
					n += len(en.Menaces)
				}
			}
		}
		fmt.Printf("  %-10s %s, %s\n", ctx, pluriel(ops, "entrée"), pluriel(n, "menace"))
	}

	fmt.Println("\n== Par catégorie STRIDE")
	for _, s := range stride {
		var quoi []string
		for _, l := range toutes {
			if l.stride == s {
				quoi = append(quoi, l.nom)
			}
		}
		fmt.Printf("  %-14s %2d   %s\n", s, len(quoi), strings.Join(quoi, ", "))
	}

	fmt.Println("\n== Par exigence : les menaces qu'elle doit écarter, et son chapitre")
	for _, x := range cles(r.Exigences) {
		n := 0
		for _, src := range []map[string]Entree{r.Operations, r.Flux} {
			for _, en := range src {
				for _, m := range en.Menaces {
					if contient(m.Exigences, x) {
						n++
					}
				}
			}
		}
		fmt.Printf("  %s  %-6s %-10s  %s\n", x, r.Exigences[x].Chapitre, pluriel(n, "menace"), r.Exigences[x].Quoi)
	}

	fmt.Println("\n== Écarts avec les contrats publiés")
	ecarts := Ecarts(r, publiees)
	for _, e := range ecarts {
		fmt.Println("  " + e)
	}
	if len(ecarts) == 0 {
		fmt.Println("  aucun")
	} else {
		os.Exit(1)
	}
}

// pluriel : « 1 menace », « 2 menaces », « 0 menace ».
func pluriel(n int, mot string) string {
	if n > 1 {
		mot += "s"
	}
	return fmt.Sprintf("%2d %s", n, mot)
}

// afficherDroits : pour chaque acteur du registre, les opérations qu'il doit
// pouvoir faire, contexte par contexte. C'est la cible des chapitres VII.2,
// VII.3 et VII.7.
func afficherDroits(r Registre) {
	fmt.Printf("== Qui doit pouvoir faire quoi, selon le registre (%d opérations)\n", len(r.Operations))
	for _, a := range []string{"anonyme", "assure", "gestionnaire", "expert", "service"} {
		parContexte := map[string][]string{}
		n := 0
		for _, nom := range cles(r.Operations) {
			if contient(r.Operations[nom].Acteurs, a) {
				ctx, op, _ := strings.Cut(nom, ".")
				parContexte[ctx] = append(parContexte[ctx], op)
				n++
			}
		}
		fmt.Printf("  %-13s %s\n", a, pluriel(n, "opération"))
		for _, ctx := range cles(parContexte) {
			fmt.Printf("      %-10s %s\n", ctx, strings.Join(parContexte[ctx], ", "))
		}
	}
}
