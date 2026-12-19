package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/ateliers/expertise"
)

// Carte est une carte d'Example Mapping : une histoire, ses règles, leurs
// exemples, et les questions restées ouvertes.
type Carte struct {
	Histoire  string   `yaml:"histoire"`
	Regles    []Regle  `yaml:"regles"`
	Questions []string `yaml:"questions"`
}

// Regle est une règle de la carte et les exemples qui l'illustrent.
type Regle struct {
	Regle    string    `yaml:"regle"`
	Exemples []Exemple `yaml:"exemples"`
}

// Exemple est un cas concret, avec le résultat attendu.
type Exemple struct {
	Cas        string `yaml:"cas"`
	Nature     string `yaml:"nature"`
	Estimation int64  `yaml:"estimation"` // en euros
	Franchise  int64  `yaml:"franchise"`  // en euros
	Attendu    string `yaml:"attendu"`    // expert, sans-expert
}

func lireCarte(chemin string) (*Carte, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var c Carte
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	for _, r := range c.Regles {
		if len(r.Exemples) == 0 {
			return nil, fmt.Errorf("%s : règle sans exemple : %s", chemin, r.Regle)
		}
		for _, e := range r.Exemples {
			if e.Attendu != "expert" && e.Attendu != "sans-expert" {
				return nil, fmt.Errorf("%s : %s : attendu %q inconnu", chemin, e.Cas, e.Attendu)
			}
		}
	}
	return &c, nil
}

func (e Exemple) sinistre() expertise.Sinistre {
	return expertise.Sinistre{Nature: e.Nature, Estimation: expertise.Centimes(e.Estimation * 100),
		Franchise: expertise.Centimes(e.Franchise * 100)}
}

// Execute joue chaque exemple de la carte contre une version de la règle.
func Execute(w io.Writer, c *Carte, nom string, regle func(expertise.Sinistre) bool) bool {
	fmt.Fprintf(w, "Carte : %s, contre la version %s\n", c.Histoire, nom)
	ok := true
	for _, r := range c.Regles {
		fmt.Fprintf(w, "  %s\n", r.Regle)
		for _, e := range r.Exemples {
			obtenu := "sans-expert"
			if regle(e.sinistre()) {
				obtenu = "expert"
			}
			if obtenu == e.Attendu {
				fmt.Fprintf(w, "    ok      %-34s %s\n", e.Cas, obtenu)
			} else {
				ok = false
				fmt.Fprintf(w, "    ÉCHEC   %-34s %s, attendu %s\n", e.Cas, obtenu, e.Attendu)
			}
		}
	}
	return ok
}

// SVGCarte dessine la carte : l'histoire en jaune, les règles en bleu, leurs
// exemples en vert dessous, les questions en rouge à droite.
func SVGCarte(w io.Writer, c *Carte) {
	const L = 880
	n := 0
	for _, r := range c.Regles {
		if len(r.Exemples) > n {
			n = len(r.Exemples)
		}
	}
	H := 40 + 60 + 20 + 76 + n*58 + 50
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t">`, L, H, L, H)
	p(`<title id="t">Carte d'Example Mapping : %s</title>`, html.EscapeString(c.Histoire))
	p(`<style>.pi{font:12px system-ui,sans-serif}.leg{font:12px system-ui,sans-serif;fill:#4b5563}
@media (prefers-color-scheme: dark){.leg{fill:#9ca3af}}</style>`)
	carte := func(x, y, l, h int, fond, encre, texte string) {
		p(`<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s"/>`, x, y, l, h, fond)
		ls := coupe(texte, l/7)
		top := y + h/2 - len(ls)*7 + 11
		for i, s := range ls {
			p(`<text class="pi" x="%d" y="%d" text-anchor="middle" fill="%s">%s</text>`, x+l/2, top+i*14, encre, html.EscapeString(s))
		}
	}
	carte(20, 20, 600, 60, "#fff38a", "#3d3500", c.Histoire)
	lr := 190
	for i, r := range c.Regles {
		x := 20 + i*(lr+15)
		carte(x, 120, lr, 66, "#7cc3f5", "#0b2d48", r.Regle)
		for j, e := range r.Exemples {
			res := "expert"
			if e.Attendu == "sans-expert" {
				res = "pas d'expert"
			}
			carte(x+10, 200+j*58, lr-20, 48, "#9be3a4", "#11351a", e.Cas+" → "+res)
		}
	}
	for i, q := range c.Questions {
		carte(660, 120+i*80, 200, 66, "#e5487f", "#ffffff", q)
	}
	p(`<text class="leg" x="20" y="%d">jaune : l'histoire ; bleu : une règle ; vert : un exemple de la règle ; rouge : une question ouverte</text>`, H-14)
	p(`</svg>`)
}

func coupe(texte string, n int) []string {
	var out []string
	cur := ""
	// « 1 500 € » ne se coupe ni dans le nombre ni avant l'unité.
	texte = milliers.ReplaceAllString(strings.ReplaceAll(texte, " €", "\x00€"), "$1\x00$2")
	for _, mot := range strings.Fields(texte) {
		switch {
		case cur == "":
			cur = mot
		case len([]rune(cur))+1+len([]rune(mot)) <= n:
			cur += " " + mot
		default:
			out = append(out, cur)
			cur = mot
		}
	}
	out = append(out, cur)
	for i := range out {
		out[i] = strings.ReplaceAll(out[i], "\x00", " ")
	}
	return out
}

var milliers = regexp.MustCompile(`(\d) (\d{3})`)
