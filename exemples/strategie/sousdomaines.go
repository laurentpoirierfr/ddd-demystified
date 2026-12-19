package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Carte est la liste des sous-domaines notés en atelier.
type Carte struct {
	Titre        string        `yaml:"titre"`
	SousDomaines []SousDomaine `yaml:"sousdomaines"`
}

// SousDomaine est noté sur deux axes, de 1 à 5.
type SousDomaine struct {
	Nom             string `yaml:"nom"`
	Differenciation int    `yaml:"differenciation"`
	Complexite      int    `yaml:"complexite"`
}

// Type d'un sous-domaine.
type Type string

const (
	Coeur     Type = "cœur"
	Support   Type = "support"
	Generique Type = "générique"
)

// Classe range un sous-domaine selon ce qu'il apporte face aux concurrents.
// La complexité ne change pas le type ; elle change la stratégie.
func (s SousDomaine) Classe() Type {
	switch {
	case s.Differenciation >= 4:
		return Coeur
	case s.Differenciation >= 2:
		return Support
	default:
		return Generique
	}
}

// Strategie dit où investir.
func (s SousDomaine) Strategie() string {
	switch s.Classe() {
	case Coeur:
		return "construire, DDD complet"
	case Support:
		if s.Complexite >= 3 {
			return "construire, modèle sobre"
		}
		return "construire en CRUD"
	default:
		if s.Complexite >= 3 {
			return "acheter un logiciel éprouvé"
		}
		return "service externe"
	}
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
	for _, s := range c.SousDomaines {
		if s.Differenciation < 1 || s.Differenciation > 5 || s.Complexite < 1 || s.Complexite > 5 {
			return nil, fmt.Errorf("%s : %s : notes hors de 1 à 5", chemin, s.Nom)
		}
	}
	return &c, nil
}

// Rapport écrit le tableau des sous-domaines, rangés par type.
func Rapport(w io.Writer, c *Carte) {
	fmt.Fprintf(w, "%s (%d sous-domaines)\n", c.Titre, len(c.SousDomaines))
	fmt.Fprintf(w, "%-24s %5s %5s  %-10s %s\n", "Sous-domaine", "diff.", "cplx.", "type", "stratégie")
	for _, t := range []Type{Coeur, Support, Generique} {
		for _, s := range c.SousDomaines {
			if s.Classe() == t {
				fmt.Fprintf(w, "%-24s %5d %5d  %-10s %s\n", s.Nom, s.Differenciation, s.Complexite, t, s.Strategie())
			}
		}
	}
	n := map[Type]int{}
	for _, s := range c.SousDomaines {
		n[s.Classe()]++
	}
	fmt.Fprintf(w, "Total : %d cœur, %d support, %d générique\n", n[Coeur], n[Support], n[Generique])
}

// SVG dessine la carte des sous-domaines : différenciation en abscisse,
// complexité en ordonnée, une pastille par sous-domaine.
func SVG(w io.Writer, c *Carte) {
	const L, H = 880, 520
	const x0, y0, cote = 70, 470, 80 // origine et taille d'une graduation
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t">`, L, H, L, H)
	p(`<title id="t">%s : différenciation en abscisse, complexité en ordonnée ; trois zones, générique, support et cœur</title>`, html.EscapeString(c.Titre))
	p(`<style>
.txt{font:12px system-ui,sans-serif;fill:#1f2937}.sec{font:12px system-ui,sans-serif;fill:#4b5563}
.b{font:600 13px system-ui,sans-serif;fill:#1f2937}.num{font:600 11px system-ui,sans-serif;fill:#fff}.ax{stroke:#374151;stroke-width:1.2}
.gr{stroke:#d1d5db;stroke-width:1;stroke-dasharray:3 4}
.zg{fill:#f3f4f6}.zs{fill:#e0f2fe}.zc{fill:#fde2d3}
.pg{fill:#6b7280}.ps{fill:#0369a1}.pc{fill:#c2410c}
@media (prefers-color-scheme: dark){.txt,.b{fill:#e5e7eb}.sec{fill:#9ca3af}.ax{stroke:#9ca3af}.gr{stroke:#4b5563}
.zg{fill:#1f2937}.zs{fill:#0c4a6e}.zc{fill:#7c2d12}.pg{fill:#9ca3af}.ps{fill:#7dd3fc}.pc{fill:#fb923c}}
</style>`)
	X := func(v float64) float64 { return x0 + (v-0.5)*cote }
	Y := func(v float64) float64 { return y0 - (v-0.5)*cote }
	// zones : générique (diff. 1), support (2-3), cœur (4-5)
	p(`<rect class="zg" x="%.0f" y="%.0f" width="%.0f" height="%.0f"/>`, X(0.5), Y(5.5), X(1.5)-X(0.5), Y(0.5)-Y(5.5))
	p(`<rect class="zs" x="%.0f" y="%.0f" width="%.0f" height="%.0f"/>`, X(1.5), Y(5.5), X(3.5)-X(1.5), Y(0.5)-Y(5.5))
	p(`<rect class="zc" x="%.0f" y="%.0f" width="%.0f" height="%.0f"/>`, X(3.5), Y(5.5), X(5.5)-X(3.5), Y(0.5)-Y(5.5))
	p(`<text class="b" x="%.0f" y="%.0f" text-anchor="middle">générique</text>`, X(1), Y(5.5)+18)
	p(`<text class="b" x="%.0f" y="%.0f" text-anchor="middle">support</text>`, X(2.5), Y(5.5)+18)
	p(`<text class="b" x="%.0f" y="%.0f" text-anchor="middle">cœur</text>`, X(4.5), Y(5.5)+18)
	for v := 1; v <= 5; v++ {
		p(`<line class="gr" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`, X(float64(v)), Y(0.5), X(float64(v)), Y(5.5))
		p(`<line class="gr" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`, X(0.5), Y(float64(v)), X(5.5), Y(float64(v)))
		p(`<text class="sec" x="%.0f" y="%.0f" text-anchor="middle">%d</text>`, X(float64(v)), Y(0.5)+18, v)
		p(`<text class="sec" x="%.0f" y="%.0f" text-anchor="end">%d</text>`, X(0.5)-8, Y(float64(v))+4, v)
	}
	p(`<line class="ax" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`, X(0.5), Y(0.5), X(5.5), Y(0.5))
	p(`<line class="ax" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`, X(0.5), Y(0.5), X(0.5), Y(5.5))
	p(`<text class="sec" x="%.0f" y="%d" text-anchor="middle">différenciation face aux concurrents</text>`, X(3), H-8)
	p(`<text class="sec" x="24" y="%.0f" text-anchor="middle" transform="rotate(-90 24 %.0f)">complexité du modèle</text>`, Y(3), Y(3))
	// Pastilles numérotées ; plusieurs sous-domaines peuvent tomber sur la
	// même case : on les décale. Les noms vont dans la légende, à droite.
	pile := map[[2]int]int{}
	cls := map[Type]string{Coeur: "pc", Support: "ps", Generique: "pg"}
	for i, s := range c.SousDomaines {
		k := [2]int{s.Differenciation, s.Complexite}
		j := pile[k]
		pile[k]++
		x, y := X(float64(s.Differenciation))+float64(j)*22, Y(float64(s.Complexite))
		p(`<circle class="%s" cx="%.0f" cy="%.0f" r="10"/>`, cls[s.Classe()], x, y)
		p(`<text class="num" x="%.0f" y="%.0f" text-anchor="middle">%d</text>`, x, y+4, i+1)
	}
	lx := X(5.5) + 28
	y := Y(5.5) + 14
	for _, t := range []Type{Coeur, Support, Generique} {
		p(`<text class="b" x="%.0f" y="%.0f">%s</text>`, lx, y, t)
		y += 22
		for i, s := range c.SousDomaines {
			if s.Classe() != t {
				continue
			}
			p(`<circle class="%s" cx="%.0f" cy="%.0f" r="9"/>`, cls[t], lx+9, y-4)
			p(`<text class="num" x="%.0f" y="%.0f" text-anchor="middle">%d</text>`, lx+9, y, i+1)
			p(`<text class="txt" x="%.0f" y="%.0f">%s</text>`, lx+26, y, html.EscapeString(s.Nom))
			y += 22
		}
		y += 8
	}
	p(`</svg>`)
}
