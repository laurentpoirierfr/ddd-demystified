package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Organisations décrit des façons de répartir le travail entre équipes, et
// les changements sur lesquels les comparer.
type Organisations struct {
	Couches       []string       `yaml:"couches"`
	Organisations []Organisation `yaml:"organisations"`
	Changements   []Changement   `yaml:"changements"`
}

// Organisation est une répartition en équipes.
type Organisation struct {
	Nom     string   `yaml:"nom"`
	Equipes []Equipe `yaml:"equipes"`
}

// Equipe couvre des contextes et des couches ; une liste vide veut dire
// « tous ». Type suit Team Topologies : alignée (sur un flux), plateforme,
// facilitatrice, sous-système.
type Equipe struct {
	Nom       string   `yaml:"nom"`
	Type      string   `yaml:"type"`
	Contextes []string `yaml:"contextes"`
	Couches   []string `yaml:"couches"`
}

// Changement touche des couches de certains contextes.
type Changement struct {
	Nom    string              `yaml:"nom"`
	Touche map[string][]string `yaml:"touche"`
}

func lireOrganisations(chemin string) (*Organisations, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var o Organisations
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&o); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	return &o, nil
}

func contient(l []string, x string) bool {
	if len(l) == 0 {
		return true
	}
	for _, y := range l {
		if y == x {
			return true
		}
	}
	return false
}

// Responsables renvoie les équipes qui couvrent une couche d'un contexte.
func (o Organisation) Responsables(contexte, couche string) []string {
	var r []string
	for _, e := range o.Equipes {
		if contient(e.Contextes, contexte) && contient(e.Couches, couche) {
			r = append(r, e.Nom)
		}
	}
	return r
}

// Equipes renvoie les équipes qu'un changement fait travailler, triées.
func (o Organisation) EquipesDe(c Changement) []string {
	vu := map[string]bool{}
	for ctx, couches := range c.Touche {
		for _, cou := range couches {
			for _, e := range o.Responsables(ctx, cou) {
				vu[e] = true
			}
		}
	}
	var r []string
	for e := range vu {
		r = append(r, e)
	}
	sort.Strings(r)
	return r
}

// Compare dit, pour chaque changement, combien d'équipes doivent se
// coordonner dans chaque organisation.
func (os_ *Organisations) Compare(w io.Writer) {
	var b strings.Builder
	sortie := w
	defer func() {
		for _, l := range strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n") {
			fmt.Fprintln(sortie, strings.TrimRight(l, " "))
		}
	}()
	w = &b
	fmt.Fprintf(w, "%-34s", "changement")
	for _, o := range os_.Organisations {
		fmt.Fprintf(w, " %-12s", o.Nom)
	}
	fmt.Fprintln(w)
	seules := make([]int, len(os_.Organisations))
	totaux := make([]int, len(os_.Organisations))
	for _, c := range os_.Changements {
		fmt.Fprintf(w, "%-34s", c.Nom)
		for i, o := range os_.Organisations {
			n := len(o.EquipesDe(c))
			totaux[i] += n
			if n == 1 {
				seules[i]++
			}
			fmt.Fprintf(w, " %-12d", n)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%-34s", "équipes mobilisées, au total")
	for _, t := range totaux {
		fmt.Fprintf(w, " %-12d", t)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "%-34s", "changements faits par une équipe")
	for _, s := range seules {
		fmt.Fprintf(w, " %d sur %-6d", s, len(os_.Changements))
	}
	fmt.Fprintln(w)
}

// Detail liste, pour une organisation, les équipes de chaque changement.
func (os_ *Organisations) Detail(w io.Writer, nom string) {
	for _, o := range os_.Organisations {
		if o.Nom != nom {
			continue
		}
		fmt.Fprintf(w, "Organisation %s :\n", o.Nom)
		for _, c := range os_.Changements {
			fmt.Fprintf(w, "  %-34s %s\n", c.Nom, strings.Join(o.EquipesDe(c), ", "))
		}
	}
}

// Relations vérifie une organisation par contexte contre la carte : chaque
// contexte a une seule équipe, et les relations de la carte deviennent des
// relations entre équipes.
func (os_ *Organisations) Relations(w io.Writer, nom string, carte *CarteContextes) bool {
	ok := true
	for _, o := range os_.Organisations {
		if o.Nom != nom {
			continue
		}
		proprio := map[string][]string{}
		plateformes := map[string]bool{}
		for _, e := range o.Equipes {
			if e.Type == "plateforme" {
				plateformes[e.Nom] = true
			}
			if len(e.Contextes) == 0 {
				fmt.Fprintf(w, "  ÉCHEC   %s : une équipe par contexte nomme ses contextes\n", e.Nom)
				ok = false
			}
			for _, c := range e.Contextes {
				proprio[c] = append(proprio[c], e.Nom)
			}
			if len(e.Contextes) > 2 {
				fmt.Fprintf(w, "  attention %s porte %d contextes : charge cognitive à surveiller\n", e.Nom, len(e.Contextes))
			}
		}
		for _, x := range carte.Contextes {
			if x.Type == "externe" || (x.Type == "générique" && len(proprio[x.Nom]) == 0) {
				continue
			}
			switch n := len(proprio[x.Nom]); {
			case n == 0:
				fmt.Fprintf(w, "  ÉCHEC   %s n'a pas d'équipe\n", x.Nom)
				ok = false
			case n > 1:
				fmt.Fprintf(w, "  ÉCHEC   %s est partagé par %s\n", x.Nom, strings.Join(proprio[x.Nom], " et "))
				ok = false
			}
		}
		if ok {
			fmt.Fprintln(w, "  ok      un contexte, une équipe")
		}
		fmt.Fprintln(w, "Relations entre équipes, d'après la carte :")
		vues := map[string]bool{}
		for _, r := range carte.Relations {
			a, b := equipeDe(proprio, r.Amont), equipeDe(proprio, r.Aval)
			if a == b {
				continue
			}
			m := mode(r)
			if plateformes[a] {
				m = "service (X-as-a-Service) : plateforme"
			}
			l := fmt.Sprintf("  %-22s → %-14s %s", a, b, m)
			if !vues[l] {
				vues[l] = true
				fmt.Fprintln(w, l)
			}
		}
	}
	return ok
}

func equipeDe(proprio map[string][]string, ctx string) string {
	if e := proprio[ctx]; len(e) > 0 {
		return strings.Join(e, "+")
	}
	return "(" + ctx + ")"
}

// mode traduit un motif de la carte en mode d'interaction de Team
// Topologies.
func mode(r Relation) string {
	switch {
	case r.Type == "partenariat":
		return "collaboration"
	case r.Influence == "aucune":
		return "aucune influence : " + r.AvalMotif
	case contient2(r.AmontMotifs, "hôte ouvert"):
		return "service (X-as-a-Service)"
	default:
		return "client-fournisseur : négociation"
	}
}

func contient2(l []string, x string) bool {
	for _, y := range l {
		if y == x {
			return true
		}
	}
	return false
}
