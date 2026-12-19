// Commande contextes : mesure ce que chaque métier utilise du modèle unique,
// et compare au modèle par contexte.
//
//	go run . usages
//	go run . similarite
//	go run . parcontexte
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var metiers = []string{"souscription", "gestion", "sinistres", "comptabilite"}

// champs renvoie les champs des structures déclarées dans un dossier, par
// type.
func champs(dossier string) (map[string][]string, []string) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dossier, nil, 0)
	if err != nil {
		panic(err)
	}
	out := map[string][]string{}
	var ordre []string
	for _, p := range pkgs {
		var fs []string
		for f := range p.Files {
			fs = append(fs, f)
		}
		sort.Strings(fs)
		for _, f := range fs {
			ast.Inspect(p.Files[f], func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					return true
				}
				ordre = append(ordre, ts.Name.Name)
				for _, fl := range st.Fields.List {
					for _, nm := range fl.Names {
						out[ts.Name.Name] = append(out[ts.Name.Name], nm.Name)
					}
				}
				return false
			})
		}
	}
	return out, ordre
}

// utilises renvoie les champs du Contrat unique qu'un paquet emploie.
func utilises(dossier string, connus map[string]bool) map[string]bool {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dossier, nil, 0)
	if err != nil {
		panic(err)
	}
	u := map[string]bool{}
	for _, p := range pkgs {
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if se, ok := n.(*ast.SelectorExpr); ok && connus[se.Sel.Name] {
					u[se.Sel.Name] = true
				}
				return true
			})
		}
	}
	return u
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage : contextes usages|similarite|parcontexte")
		os.Exit(2)
	}
	cs, _ := champs("unique")
	tous := cs["Contrat"]
	connus := map[string]bool{}
	for _, c := range tous {
		connus[c] = true
	}
	us := map[string]map[string]bool{}
	for _, m := range metiers {
		us[m] = utilises(filepath.Join("usages", m), connus)
	}
	switch os.Args[1] {
	case "usages":
		fmt.Printf("Contrat unique : %d champs\n", len(tous))
		fmt.Printf("%-20s", "champ")
		for _, m := range metiers {
			fmt.Printf(" %-5.5s", m)
		}
		fmt.Println("  métiers")
		partages := 0
		for _, c := range tous {
			fmt.Printf("%-20s", c)
			n := 0
			for _, m := range metiers {
				marque := "  .  "
				if us[m][c] {
					marque, n = "  x  ", n+1
				}
				fmt.Printf(" %s", marque)
			}
			fmt.Printf("  %d\n", n)
			if n == len(metiers) {
				partages++
			}
		}
		fmt.Printf("%-20s", "champs utilisés")
		for _, m := range metiers {
			fmt.Printf(" %5d", len(us[m]))
		}
		fmt.Println()
		fmt.Printf("Champs utilisés par les quatre métiers : %d sur %d\n", partages, len(tous))
	case "similarite":
		fmt.Println("Part des champs communs entre deux métiers (Jaccard : communs / réunis)")
		for i, a := range metiers {
			for _, b := range metiers[i+1:] {
				communs, reunis := 0, 0
				for _, c := range tous {
					if us[a][c] && us[b][c] {
						communs++
					}
					if us[a][c] || us[b][c] {
						reunis++
					}
				}
				var noms []string
				for _, c := range tous {
					if us[a][c] && us[b][c] {
						noms = append(noms, c)
					}
				}
				fmt.Printf("  %-13s %-13s %2d/%-2d = %.2f\n", a, b, communs, reunis,
					float64(communs)/float64(reunis))
				fmt.Printf("      %s\n", strings.Join(noms, ", "))
			}
		}
	case "parcontexte":
		fmt.Printf("Modèle unique : 1 type, %d champs\n", len(tous))
		fmt.Println("Modèle par contexte :")
		for _, m := range []string{"souscription", "contrats", "sinistres", "comptabilite"} {
			cs, ordre := champs(filepath.Join("parcontexte", m))
			for _, t := range ordre {
				fmt.Printf("  %-13s %-16s %2d champs\n", m, t, len(cs[t]))
				for _, l := range coupe(strings.Join(cs[t], ", "), 60) {
					fmt.Printf("      %s\n", l)
				}
			}
		}
	default:
		os.Exit(2)
	}
}

// coupe un texte en lignes d'au plus n caractères, aux espaces.
func coupe(texte string, n int) []string {
	var out []string
	cur := ""
	for _, mot := range strings.Fields(texte) {
		if cur != "" && len(cur)+1+len(mot) > n {
			out = append(out, cur)
			cur = mot
			continue
		}
		if cur != "" {
			cur += " "
		}
		cur += mot
	}
	return append(out, cur)
}
