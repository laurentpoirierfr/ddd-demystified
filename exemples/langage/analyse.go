package main

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"unicode"
)

// Constat est un mot interdit trouvé dans le code, l'API ou l'écran.
type Constat struct {
	Ou, Mot, Interdit, Terme string
}

var vides = map[string]bool{"de": true, "du": true, "des": true, "la": true, "le": true,
	"les": true, "l": true, "d": true, "mon": true, "ma": true, "mes": true}

// mots découpe un identifiant (CamelCase, snake_case) ou un libellé en mots
// minuscules, sans accents ni mots vides.
func mots(s string) []string {
	var out []string
	var cur []rune
	pousse := func() {
		if len(cur) > 0 {
			m := sansAccents(strings.ToLower(string(cur)))
			if len(m) > 3 && strings.HasSuffix(m, "s") {
				m = m[:len(m)-1] // pluriel simple : « polices » → « police »
			}
			if !vides[m] {
				out = append(out, m)
			}
			cur = cur[:0]
		}
	}
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case !unicode.IsLetter(r) && !unicode.IsDigit(r):
			pousse()
		case unicode.IsUpper(r) && i > 0 && unicode.IsLower(rs[i-1]):
			pousse()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	pousse()
	return out
}

func sansAccents(s string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ê", "e", "à", "a", "â", "a", "ç", "c",
		"î", "i", "ï", "i", "ô", "o", "û", "u", "ù", "u")
	return r.Replace(s)
}

// contient dit si la suite de mots interdit apparaît, consécutive, dans ms.
func contient(ms, interdit []string) bool {
	for i := 0; i+len(interdit) <= len(ms); i++ {
		if reflect.DeepEqual(ms[i:i+len(interdit)], interdit) {
			return true
		}
	}
	return false
}

// Analyse cherche les mots interdits d'un ou plusieurs contextes (séparés
// par des virgules) dans les identifiants et
// les étiquettes JSON des fichiers Go d'un dossier, et dans les libellés de
// son fichier ecran/libelles.json.
func Analyse(g *Glossaire, contexte, dossier string) ([]Constat, error) {
	var termes []Terme
	for _, c := range strings.Split(contexte, ",") {
		ts, ok := g.Contextes[c]
		if !ok {
			return nil, fmt.Errorf("contexte inconnu : %s", c)
		}
		termes = append(termes, ts...)
	}
	var cs []Constat
	verifie := func(ou, texte string) {
		ms := mots(texte)
		for _, t := range termes {
			for _, in := range t.Interdits {
				if contient(ms, mots(in)) {
					cs = append(cs, Constat{ou, texte, in, t.Terme})
				}
			}
		}
	}
	fset := token.NewFileSet()
	fichiers, _ := filepath.Glob(filepath.Join(dossier, "*.go"))
	sort.Strings(fichiers)
	for _, f := range fichiers {
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			return nil, err
		}
		vus := map[string]bool{}
		ast.Inspect(af, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if x.Obj != nil && x.Obj.Pos() == x.Pos() && !vus[x.Name] { // déclarations seulement
					vus[x.Name] = true
					verifie(fmt.Sprintf("code   %s:%d", filepath.Base(f), fset.Position(x.Pos()).Line), x.Name)
				}
			case *ast.Field:
				for _, nom := range x.Names {
					if !vus[nom.Name] {
						vus[nom.Name] = true
						verifie(fmt.Sprintf("code   %s:%d", filepath.Base(f), fset.Position(nom.Pos()).Line), nom.Name)
					}
				}
				if x.Tag != nil {
					tag := reflect.StructTag(strings.Trim(x.Tag.Value, "`")).Get("json")
					if nom := strings.Split(tag, ",")[0]; nom != "" {
						verifie(fmt.Sprintf("api    %s:%d", filepath.Base(f), fset.Position(x.Tag.Pos()).Line), nom)
					}
				}
			case *ast.FuncDecl:
				if !vus[x.Name.Name] {
					vus[x.Name.Name] = true
					verifie(fmt.Sprintf("code   %s:%d", filepath.Base(f), fset.Position(x.Name.Pos()).Line), x.Name.Name)
				}
			}
			return true
		})
	}
	if b, err := os.ReadFile(filepath.Join(dossier, "ecran", "libelles.json")); err == nil {
		var libelles map[string]string
		if err := json.Unmarshal(b, &libelles); err != nil {
			return nil, err
		}
		var cles []string
		for k := range libelles {
			cles = append(cles, k)
		}
		sort.Strings(cles)
		for _, k := range cles {
			verifie("écran  "+k, libelles[k])
		}
	}
	return cs, nil
}

// Rapport écrit les constats et dit si le dossier parle le langage du
// contexte.
func Rapport(w io.Writer, cs []Constat, contexte, dossier string) bool {
	fmt.Fprintf(w, "Langage de %s dans %s :\n", strings.ReplaceAll(contexte, ",", ", "), dossier)
	if len(cs) == 0 {
		fmt.Fprintln(w, "  ok      aucun mot interdit")
		return true
	}
	for _, c := range cs {
		if r := []rune(c.Mot); len(r) > 24 {
			c.Mot = string(r[:23]) + "…"
		}
		fmt.Fprintf(w, "  %-28s %-24s « %s » → %s\n", c.Ou, c.Mot, c.Interdit, c.Terme)
	}
	fmt.Fprintf(w, "  ÉCHEC   %d mots interdits\n", len(cs))
	return false
}
