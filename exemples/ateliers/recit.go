package main

import (
	"fmt"
	"html"
	"io"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Recit est un récit de Domain Storytelling : des phrases numérotées, où un
// acteur fait quelque chose avec un objet de travail, éventuellement pour un
// autre acteur.
type Recit struct {
	Titre   string   `yaml:"titre"`
	Acteurs []Acteur `yaml:"acteurs"`
	Phrases []Phrase `yaml:"phrases"`
}

// Acteur est une personne, un rôle ou un système.
type Acteur struct {
	Nom     string `yaml:"nom"`
	Systeme bool   `yaml:"systeme"`
}

// Phrase est une étape du récit.
type Phrase struct {
	Acteur       string `yaml:"acteur"`
	Activite     string `yaml:"activite"`
	Objet        string `yaml:"objet"`
	Destinataire string `yaml:"destinataire"`
	Note         string `yaml:"note"`
}

func lireRecit(chemin string) (*Recit, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var r Recit
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	return &r, nil
}

// VerifieRecit raconte le récit phrase par phrase, vérifie que chaque acteur
// est déclaré, et liste les objets de travail : les premiers mots du
// glossaire.
func VerifieRecit(w io.Writer, r *Recit) bool {
	connus := map[string]bool{}
	for _, a := range r.Acteurs {
		connus[a.Nom] = true
	}
	ok := true
	fmt.Fprintf(w, "Récit : %s (%d phrases)\n", r.Titre, len(r.Phrases))
	var objets []string
	vus := map[string]bool{}
	utilises := map[string]bool{}
	for i, p := range r.Phrases {
		phrase := fmt.Sprintf("%2d. %s %s %s", i+1, p.Acteur, p.Activite, p.Objet)
		if p.Destinataire != "" {
			phrase += " → " + p.Destinataire
		}
		fmt.Fprintln(w, phrase)
		if p.Note != "" {
			fmt.Fprintf(w, "      (%s)\n", p.Note)
		}
		for _, a := range []string{p.Acteur, p.Destinataire} {
			if a == "" {
				continue
			}
			utilises[a] = true
			if !connus[a] {
				fmt.Fprintf(w, "    ÉCHEC   acteur non déclaré : %s\n", a)
				ok = false
			}
		}
		if !vus[p.Objet] {
			vus[p.Objet] = true
			objets = append(objets, p.Objet)
		}
	}
	for _, a := range r.Acteurs {
		if !utilises[a.Nom] {
			fmt.Fprintf(w, "ÉCHEC   acteur déclaré mais absent du récit : %s\n", a.Nom)
			ok = false
		}
	}
	fmt.Fprintf(w, "Objets de travail (%d) : %s\n", len(objets), strings.Join(objets, ", "))
	return ok
}

// SVGRecit dessine le récit : une ligne par phrase, l'acteur à gauche, la
// flèche numérotée, l'objet, puis le destinataire.
func SVGRecit(w io.Writer, r *Recit) {
	sys := map[string]bool{}
	for _, a := range r.Acteurs {
		sys[a.Nom] = a.Systeme
	}
	const L, pas = 880, 50
	H := 60 + pas*len(r.Phrases) + 40
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t">`, L, H, L, H)
	p(`<title id="t">Récit de Domain Storytelling : %s</title>`, html.EscapeString(r.Titre))
	p(`<style>
.titre{font:600 14px system-ui,sans-serif;fill:#1f2937}.txt{font:13px system-ui,sans-serif;fill:#1f2937}
.sec{font:12px system-ui,sans-serif;fill:#4b5563}.num{font:600 12px system-ui,sans-serif;fill:#fff}
.act{fill:#e0f2fe;stroke:#0369a1;stroke-width:1.2}.sys{fill:#f1f5f9;stroke:#475569;stroke-width:1.2;stroke-dasharray:4 3}
.obj{fill:#fef3c7;stroke:#b45309;stroke-width:1.2}.fl{stroke:#374151;stroke-width:1.3}.pt{fill:#374151}.rond{fill:#0369a1}
@media (prefers-color-scheme: dark){.titre,.txt{fill:#e5e7eb}.sec{fill:#9ca3af}
.act{fill:#0c4a6e;stroke:#7dd3fc}.sys{fill:#1f2937;stroke:#9ca3af}.obj{fill:#78350f;stroke:#fbbf24}
.fl{stroke:#9ca3af}.pt{fill:#9ca3af}.rond{fill:#0284c7}}
</style>
<defs><marker id="f" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path class="pt" d="M0,0 L10,5 L0,10 z"/></marker></defs>`)
	p(`<text class="titre" x="20" y="26">%s</text>`, html.EscapeString(r.Titre))
	boite := func(x, y, l int, nom string) {
		cls := "act"
		if sys[nom] {
			cls = "sys"
		}
		p(`<rect class="%s" x="%d" y="%d" width="%d" height="32" rx="6"/>`, cls, x, y, l)
		p(`<text class="txt" x="%d" y="%d" text-anchor="middle">%s</text>`, x+l/2, y+21, html.EscapeString(nom))
	}
	for i, ph := range r.Phrases {
		y := 50 + i*pas
		boite(20, y, 150, ph.Acteur)
		p(`<line class="fl" x1="170" y1="%d" x2="438" y2="%d" marker-end="url(#f)"/>`, y+16, y+16)
		p(`<circle class="rond" cx="196" cy="%d" r="10"/>`, y+16)
		p(`<text class="num" x="196" y="%d" text-anchor="middle">%d</text>`, y+20, i+1)
		p(`<text class="sec" x="214" y="%d">%s</text>`, y+10, html.EscapeString(ph.Activite))
		p(`<rect class="obj" x="440" y="%d" width="190" height="32" rx="2"/>`, y)
		p(`<text class="txt" x="535" y="%d" text-anchor="middle">%s</text>`, y+21, html.EscapeString(ph.Objet))
		if ph.Destinataire != "" {
			p(`<line class="fl" x1="630" y1="%d" x2="698" y2="%d" marker-end="url(#f)"/>`, y+16, y+16)
			boite(700, y, 160, ph.Destinataire)
		}
	}
	p(`<text class="sec" x="20" y="%d">bleu : personne ou rôle ; gris pointillé : système ; jaune : objet de travail ; le numéro donne l'ordre</text>`, H-14)
	p(`</svg>`)
}
