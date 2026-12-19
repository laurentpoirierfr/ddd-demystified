package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Glossaire est le langage omniprésent, contexte par contexte.
type Glossaire struct {
	Contextes map[string][]Terme `yaml:"contextes"`
}

// Terme est un mot du langage, dans un contexte.
type Terme struct {
	Terme      string   `yaml:"terme"`
	Code       string   `yaml:"code"`
	Definition string   `yaml:"definition"`
	Interdits  []string `yaml:"interdits"`
}

func lireGlossaire(chemin string) (*Glossaire, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var g Glossaire
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&g); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	return &g, nil
}

func (g *Glossaire) noms() []string {
	var ns []string
	for n := range g.Contextes {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// Resume affiche le glossaire et les homonymes : un même mot, défini dans
// deux contextes, avec deux sens.
func (g *Glossaire) Resume(w io.Writer) {
	n := 0
	for _, c := range g.noms() {
		n += len(g.Contextes[c])
	}
	fmt.Fprintf(w, "Glossaire : %d termes dans %d contextes\n", n, len(g.Contextes))
	sens := map[string][]string{}
	for _, c := range g.noms() {
		for _, t := range g.Contextes[c] {
			sens[t.Terme] = append(sens[t.Terme], fmt.Sprintf("%s : %s", c, t.Definition))
		}
	}
	var mots []string
	for m, s := range sens {
		if len(s) > 1 {
			mots = append(mots, m)
		}
	}
	sort.Strings(mots)
	for _, m := range mots {
		fmt.Fprintf(w, "Homonyme « %s » :\n", m)
		for _, s := range sens[m] {
			fmt.Fprintf(w, "  - %s\n", s)
		}
	}
}

// Table affiche les termes d'un contexte : terme, nom dans le code, mots
// interdits, définition.
func (g *Glossaire) Table(w io.Writer, contexte string) error {
	ts, ok := g.Contextes[contexte]
	if !ok {
		return fmt.Errorf("contexte inconnu : %s", contexte)
	}
	fmt.Fprintf(w, "Contexte %s (%d termes)\n", contexte, len(ts))
	for _, t := range ts {
		fmt.Fprintf(w, "  %-20s code %-16s interdits : %s\n", t.Terme, t.Code, strings.Join(t.Interdits, ", "))
		fmt.Fprintf(w, "  %-20s %s\n", "", t.Definition)
	}
	return nil
}
