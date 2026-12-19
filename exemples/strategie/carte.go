package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// CarteContextes est la carte des contextes : les contextes et leurs
// relations.
type CarteContextes struct {
	Titre     string     `yaml:"titre"`
	Contextes []Contexte `yaml:"contextes"`
	Relations []Relation `yaml:"relations"`
}

// Contexte est un contexte délimité, ou un système externe.
type Contexte struct {
	Nom      string `yaml:"nom"`
	Type     string `yaml:"type"` // cœur, support, générique, externe, interface
	Position [2]int `yaml:"position"`
}

// Relation relie deux contextes. Pour un partenariat ou un noyau partagé,
// amont et aval ne sont que les deux bouts.
type Relation struct {
	Amont       string   `yaml:"amont"`
	Aval        string   `yaml:"aval"`
	Type        string   `yaml:"type"`      // amont-aval, partenariat, noyau-partagé
	Influence   string   `yaml:"influence"` // client-fournisseur, aucune
	AmontMotifs []string `yaml:"amont-motifs"`
	AvalMotif   string   `yaml:"aval-motif"` // anticorruption, conformiste
}

func lireCarteContextes(chemin string) (*CarteContextes, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var c CarteContextes
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	return &c, nil
}

func (c *CarteContextes) contexte(nom string) (Contexte, bool) {
	for _, x := range c.Contextes {
		if x.Nom == nom {
			return x, true
		}
	}
	return Contexte{}, false
}

// Verifie applique les règles de cohérence de la carte. Une erreur rend la
// carte fausse ; un avertissement signale un choix à justifier.
func (c *CarteContextes) Verifie(w io.Writer) bool {
	ok := true
	ko := func(f string, a ...any) { ok = false; fmt.Fprintf(w, "  ÉCHEC   "+f+"\n", a...) }
	av := func(f string, a ...any) { fmt.Fprintf(w, "  attention "+f+"\n", a...) }
	for _, r := range c.Relations {
		nom := r.Amont + " → " + r.Aval
		for _, n := range []string{r.Amont, r.Aval} {
			if _, ok := c.contexte(n); !ok {
				ko("%s : contexte inconnu %q", nom, n)
			}
		}
		switch r.Type {
		case "partenariat", "noyau-partagé":
			if r.Influence != "" || r.AvalMotif != "" || len(r.AmontMotifs) > 0 {
				ko("%s : un %s est symétrique, sans amont ni aval", nom, r.Type)
			}
			if r.Type == "noyau-partagé" {
				av("%s : un noyau partagé soude les deux équipes", nom)
			}
		case "amont-aval":
			if r.Influence != "client-fournisseur" && r.Influence != "aucune" {
				ko("%s : influence %q inconnue", nom, r.Influence)
			}
			for _, m := range r.AmontMotifs {
				if m != "hôte ouvert" && m != "langage publié" {
					ko("%s : motif amont %q inconnu", nom, m)
				}
			}
			switch r.AvalMotif {
			case "", "anticorruption", "conformiste":
			default:
				ko("%s : motif aval %q inconnu", nom, r.AvalMotif)
			}
			if r.Influence == "aucune" && r.AvalMotif == "" {
				ko("%s : l'aval n'a aucune influence, il doit se conformer ou se protéger", nom)
			}
			if aval, _ := c.contexte(r.Aval); aval.Type == "cœur" && r.AvalMotif == "conformiste" {
				av("%s : un contexte cœur adopte le modèle d'un autre", nom)
			}
		default:
			ko("%s : type %q inconnu", nom, r.Type)
		}
	}
	if ok {
		fmt.Fprintln(w, "  ok      relations cohérentes")
	}
	return ok
}

// Rapport liste les relations, par contexte aval.
func (c *CarteContextes) Rapport(w io.Writer) bool {
	fmt.Fprintf(w, "%s : %d contextes, %d relations\n", c.Titre, len(c.Contextes), len(c.Relations))
	ok := c.Verifie(w)
	for _, r := range c.Relations {
		if r.Type != "amont-aval" {
			fmt.Fprintf(w, "  %-18s ⇄ %-14s %s\n", r.Amont, r.Aval, r.Type)
			continue
		}
		motifs := []string{r.Influence}
		if len(r.AmontMotifs) > 0 {
			motifs = append(motifs, "amont : "+strings.Join(r.AmontMotifs, ", "))
		}
		if r.AvalMotif != "" {
			motifs = append(motifs, "aval : "+r.AvalMotif)
		}
		fmt.Fprintf(w, "  %-18s → %-14s %s\n", r.Amont, r.Aval, strings.Join(motifs, " ; "))
	}
	return ok
}

// Impact dit ce que change, pour les autres, une modification du modèle
// d'un contexte. Un conformiste suit, et transmet à ceux qui le suivent ;
// une couche anticorruption absorbe le changement ; un partenaire se
// coordonne.
func (c *CarteContextes) Impact(w io.Writer, depart string) {
	fmt.Fprintf(w, "Le modèle %s change :\n", de(depart))
	vus := map[string]bool{depart: true}
	file := []string{depart}
	var lignes []string
	for len(file) > 0 {
		x := file[0]
		file = file[1:]
		for _, r := range c.Relations {
			switch {
			case r.Type == "partenariat" && (r.Amont == x || r.Aval == x):
				autre := r.Aval
				if r.Aval == x {
					autre = r.Amont
				}
				if !vus[autre] {
					vus[autre] = true
					lignes = append(lignes, fmt.Sprintf("  %-14s se coordonne : partenaire %s", autre, de(x)))
				}
			case r.Type == "amont-aval" && r.Amont == x && !vus[r.Aval]:
				vus[r.Aval] = true
				switch r.AvalMotif {
				case "conformiste":
					lignes = append(lignes, fmt.Sprintf("  %-14s change son modèle : conformiste %s", r.Aval, de(x)))
					file = append(file, r.Aval)
				case "anticorruption":
					lignes = append(lignes, fmt.Sprintf("  %-14s adapte sa couche anticorruption, son modèle ne bouge pas", r.Aval))
				default:
					lignes = append(lignes, fmt.Sprintf("  %-14s négocie avec %s (client-fournisseur)", r.Aval, x))
				}
			}
		}
	}
	sort.Strings(lignes)
	for _, l := range lignes {
		fmt.Fprintln(w, l)
	}
	if len(lignes) == 0 {
		fmt.Fprintln(w, "  aucun autre contexte n'est touché")
	}
}

// SVG dessine la carte : un cadre par contexte, une flèche de l'amont vers
// l'aval, les motifs écrits aux deux bouts.
func (c *CarteContextes) SVG(w io.Writer) {
	const L, H = 880, 470
	const bw, bh = 150, 54
	pos := func(x Contexte) (float64, float64) {
		return 30 + float64(x.Position[0])*220, 60 + float64(x.Position[1])*150
	}
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t">`, L, H, L, H)
	p(`<title id="t">%s : les contextes et leurs relations amont-aval, avec les couches anticorruption, les conformistes et les hôtes ouverts</title>`, html.EscapeString(c.Titre))
	p(`<style>
.titre{font:600 14px system-ui,sans-serif;fill:#1f2937}.b{font:600 13px system-ui,sans-serif;fill:#1f2937}
.sec{font:11.5px system-ui,sans-serif;fill:#4b5563}.mot{font:600 11px system-ui,sans-serif;fill:#b45309}
.coeur{fill:#fde2d3;stroke:#c2410c;stroke-width:1.5}.support{fill:#e0f2fe;stroke:#0369a1;stroke-width:1.2}
.generique{fill:#f3f4f6;stroke:#6b7280;stroke-width:1.2}.externe{fill:#fff;stroke:#6b7280;stroke-width:1.2;stroke-dasharray:5 4}
.interface{fill:#dcfce7;stroke:#15803d;stroke-width:1.2}
.fl{stroke:#374151;stroke-width:1.3;fill:none}.part{stroke:#c2410c;stroke-width:2.5;fill:none}.pt{fill:#374151}
@media (prefers-color-scheme: dark){.titre,.b{fill:#e5e7eb}.sec{fill:#9ca3af}.mot{fill:#fbbf24}
.coeur{fill:#7c2d12;stroke:#fb923c}.support{fill:#0c4a6e;stroke:#7dd3fc}.generique{fill:#1f2937;stroke:#9ca3af}
.externe{fill:#111827;stroke:#9ca3af}.interface{fill:#14532d;stroke:#4ade80}.fl{stroke:#9ca3af}.pt{fill:#9ca3af}.part{stroke:#fb923c}}
</style>
<defs><marker id="f" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path class="pt" d="M0,0 L10,5 L0,10 z"/></marker></defs>`)
	p(`<text class="titre" x="30" y="30">%s</text>`, html.EscapeString(c.Titre))
	court := map[string]string{"anticorruption": "ACL", "conformiste": "CF", "hôte ouvert": "HO", "langage publié": "LP"}
	// Le trait s'arrête au bord du cadre : intersection du segment avec le rectangle.
	bord := func(x, y, vx, vy float64) (float64, float64) {
		hx, hy := float64(bw)/2+6, float64(bh)/2+6
		t := 1.0
		if vx != 0 {
			t = min(t, hx/abs(vx))
		}
		if vy != 0 {
			t = min(t, hy/abs(vy))
		}
		return x + vx*t, y + vy*t
	}
	for _, r := range c.Relations {
		a, _ := c.contexte(r.Amont)
		b, _ := c.contexte(r.Aval)
		ax, ay := pos(a)
		bx, by := pos(b)
		ax, ay, bx, by = ax+bw/2, ay+bh/2, bx+bw/2, by+bh/2
		dx, dy := bx-ax, by-ay
		x1, y1 := bord(ax, ay, dx, dy)
		x2, y2 := bord(bx, by, -dx, -dy)
		if r.Type != "amont-aval" {
			p(`<line class="part" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`, x1, y1, x2, y2)
			p(`<text class="mot" x="%.0f" y="%.0f" text-anchor="middle">%s</text>`, (x1+x2)/2, (y1+y2)/2-8, r.Type)
			continue
		}
		p(`<line class="fl" x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" marker-end="url(#f)"/>`, x1, y1, x2, y2)
		// Sur une flèche verticale, les motifs vont à droite du trait.
		ox, oy, ancre := 0.0, -6.0, "middle"
		if abs(x2-x1) < 1 {
			ox, oy, ancre = 8, 4, "start"
		}
		var hauts []string
		for _, m := range r.AmontMotifs {
			hauts = append(hauts, court[m])
		}
		if len(hauts) > 0 {
			p(`<text class="mot" x="%.0f" y="%.0f" text-anchor="%s">%s</text>`, x1+(x2-x1)*0.2+ox, y1+(y2-y1)*0.2+oy, ancre, strings.Join(hauts, " · "))
		}
		if r.AvalMotif != "" {
			p(`<text class="mot" x="%.0f" y="%.0f" text-anchor="%s">%s</text>`, x1+(x2-x1)*0.75+ox, y1+(y2-y1)*0.75+oy, ancre, court[r.AvalMotif])
		}
	}
	cls := map[string]string{"cœur": "coeur", "support": "support", "générique": "generique", "externe": "externe", "interface": "interface"}
	for _, x := range c.Contextes {
		px, py := pos(x)
		p(`<rect class="%s" x="%.0f" y="%.0f" width="%d" height="%d" rx="8"/>`, cls[x.Type], px, py, bw, bh)
		p(`<text class="b" x="%.0f" y="%.0f" text-anchor="middle">%s</text>`, px+bw/2, py+24, html.EscapeString(x.Nom))
		p(`<text class="sec" x="%.0f" y="%.0f" text-anchor="middle">%s</text>`, px+bw/2, py+42, x.Type)
	}
	p(`<text class="sec" x="30" y="%d">flèche : de l'amont vers l'aval ; HO : hôte ouvert ; LP : langage publié ; ACL : couche anticorruption ; CF : conformiste</text>`, H-12)
	p(`</svg>`)
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// de élide la préposition devant une voyelle : « de Contrats »,
// « d'Indemnisation ».
func de(nom string) string {
	if strings.ContainsRune("AEIOUÉaeioué", []rune(nom)[0]) {
		return "d'" + nom
	}
	return "de " + nom
}
