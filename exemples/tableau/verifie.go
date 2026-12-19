package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Constat est une règle de l'atelier, et les colonnes qui la violent.
type Constat struct {
	Regle   string
	Fautes  []string
	Conseil bool // un conseil n'est pas un échec : un point à discuter
}

// Verifie applique les règles du niveau du tableau. Les règles d'un niveau
// s'ajoutent à celles des niveaux précédents.
func Verifie(t *Tableau) []Constat {
	var cs []Constat
	at := func(i int) string { return fmt.Sprintf("colonne %d", i+1) }

	evts := Constat{Regle: "chaque événement est un fait passé"}
	for i, c := range t.Colonnes {
		if c.Evenement != "" && !auPasse(c.Evenement) {
			evts.Fautes = append(evts.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Evenement))
		}
	}
	cs = append(cs, evts)

	if t.Colonnes[0].Phase == "" {
		cs = append(cs, Constat{Regle: "la première colonne ouvre une phase", Fautes: []string{at(0)}})
	}
	if t.Niveau == "vue-ensemble" {
		return cs
	}

	prod := Constat{Regle: "chaque commande produit un événement"}
	decl := Constat{Regle: "chaque commande a un déclencheur (acteur ou politique)"}
	pol := Constat{Regle: "chaque politique réagit à un événement"}
	suite := Constat{Regle: "chaque politique déclenche une commande"}
	cause := Constat{Regle: "chaque événement a une cause (commande ou système externe)"}
	for i, c := range t.Colonnes {
		if c.Commande != "" && c.Evenement == "" {
			prod.Fautes = append(prod.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Commande))
		}
		if c.Commande != "" && c.Acteur == "" && (i == 0 || t.Colonnes[i-1].Politique == "") {
			decl.Fautes = append(decl.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Commande))
		}
		if c.Evenement != "" && c.Commande == "" && c.Systeme == "" {
			cause.Fautes = append(cause.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Evenement))
		}
		if c.Politique != "" && c.Evenement == "" {
			pol.Fautes = append(pol.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Politique))
		}
		if c.Politique != "" && (i+1 == len(t.Colonnes) || t.Colonnes[i+1].Commande == "") {
			suite.Fautes = append(suite.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Politique))
		}
	}
	cs = append(cs, prod, decl, cause, pol, suite)
	if t.Niveau == "processus" {
		return cs
	}

	ag := Constat{Regle: "chaque commande est traitée par un agrégat ou un système"}
	for i, c := range t.Colonnes {
		if c.Commande != "" && c.Agregat == "" && c.Systeme == "" {
			ag.Fautes = append(ag.Fautes, fmt.Sprintf("%s : « %s »", at(i), c.Commande))
		}
	}
	cs = append(cs, ag)

	inv := Constat{Regle: "chaque agrégat a au moins un invariant"}
	utilises := map[string]bool{}
	for _, c := range t.Colonnes {
		if c.Agregat != "" && !utilises[c.Agregat] {
			utilises[c.Agregat] = true
			if len(t.Agregats[c.Agregat]) == 0 {
				inv.Fautes = append(inv.Fautes, fmt.Sprintf("« %s »", c.Agregat))
			}
		}
	}
	orph := Constat{Regle: "chaque agrégat décrit reçoit une commande"}
	for _, nom := range trie(t.Agregats) {
		if !utilises[nom] {
			orph.Fautes = append(orph.Fautes, fmt.Sprintf("« %s »", nom))
		}
	}
	return append(cs, inv, orph)
}

func trie(m map[string][]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// passages liste les politiques qui relient deux colonnes traitées par des
// agrégats (ou systèmes) différents : la cohérence entre les deux ne peut
// être qu'à terme.
func passages(t *Tableau) []string {
	hote := func(c Colonne) string {
		if c.Agregat != "" {
			return c.Agregat
		}
		return c.Systeme
	}
	var out []string
	for i := 0; i+1 < len(t.Colonnes); i++ {
		a, b := t.Colonnes[i], t.Colonnes[i+1]
		if a.Politique == "" || hote(a) == "" || hote(b) == "" || hote(a) == hote(b) {
			continue
		}
		out = append(out, fmt.Sprintf("%s → %s, par « %s »", hote(a), hote(b), a.Evenement))
	}
	return out
}

// Rapport écrit les constats, les points chauds et un résumé, et dit si le
// tableau passe.
func Rapport(w io.Writer, t *Tableau) bool {
	fmt.Fprintf(w, "Tableau : %s (niveau %s, %d colonnes)\n", t.Titre, t.Niveau, len(t.Colonnes))
	ok := true
	for _, c := range Verifie(t) {
		if len(c.Fautes) == 0 {
			fmt.Fprintf(w, "  ok      %s\n", c.Regle)
			continue
		}
		ok = false
		fmt.Fprintf(w, "  ÉCHEC   %s\n", c.Regle)
		for _, f := range c.Fautes {
			fmt.Fprintf(w, "            %s\n", f)
		}
	}
	compte := map[string]int{}
	var phases, chauds []string
	for _, c := range t.Colonnes {
		if c.Phase != "" {
			phases = append(phases, c.Phase)
		}
		for k, v := range map[string]string{"événement": c.Evenement, "commande": c.Commande,
			"politique": c.Politique, "acteur": c.Acteur, "système": c.Systeme,
			"lecture": c.Lecture, "agrégat": c.Agregat} {
			if v != "" {
				compte[k]++
			}
		}
		if c.PointChaud != "" {
			chauds = append(chauds, c.PointChaud)
		}
	}
	fmt.Fprintf(w, "Post-it :")
	for _, k := range []string{"événement", "commande", "politique", "acteur", "système", "lecture", "agrégat"} {
		if compte[k] > 0 {
			fmt.Fprintf(w, " %s,", pluriel(compte[k], k))
		}
	}
	fmt.Fprintf(w, " %s\n", pluriel(len(chauds), "point chaud"))
	fmt.Fprintf(w, "Phases (%d) :", len(phases))
	for i, p := range phases {
		sep := " →"
		if i == 0 {
			sep = ""
		}
		fmt.Fprintf(w, "%s %s", sep, p)
	}
	fmt.Fprintln(w)
	if t.Niveau != "vue-ensemble" {
		liste(w, "Politiques (règles réactives) :", t.Colonnes, func(c Colonne) string { return c.Politique })
		liste(w, "Lectures (informations pour décider) :", t.Colonnes, func(c Colonne) string { return c.Lecture })
	}
	if t.Niveau == "conception" {
		fmt.Fprintln(w, "Agrégats, leurs commandes et leurs invariants :")
		cmds := map[string][]string{}
		var ordre []string
		for _, c := range t.Colonnes {
			if c.Agregat == "" {
				continue
			}
			if _, ok := cmds[c.Agregat]; !ok {
				ordre = append(ordre, c.Agregat)
			}
			cmds[c.Agregat] = append(cmds[c.Agregat], c.Commande)
		}
		for _, a := range ordre {
			fmt.Fprintf(w, "  %s\n", a)
			for _, c := range cmds[a] {
				fmt.Fprintf(w, "    commande   %s\n", c)
			}
			for _, r := range t.Agregats[a] {
				fmt.Fprintf(w, "    invariant  %s\n", r)
			}
		}
		if ps := passages(t); len(ps) > 0 {
			fmt.Fprintln(w, "Passages d'un agrégat à l'autre (cohérence à terme) :")
			for _, p := range ps {
				fmt.Fprintf(w, "  - %s\n", p)
			}
		}
	}
	if len(chauds) > 0 {
		fmt.Fprintln(w, "Questions ouvertes (points chauds) :")
		for _, q := range chauds {
			fmt.Fprintf(w, "  - %s\n", q)
		}
	}
	return ok
}

// pluriel accorde un nom composé simple : « 2 points chauds ».
func pluriel(n int, nom string) string {
	if n < 2 {
		return fmt.Sprintf("%d %s", n, nom)
	}
	mots := strings.Fields(nom)
	for i := range mots {
		mots[i] += "s"
	}
	return fmt.Sprintf("%d %s", n, strings.Join(mots, " "))
}

func liste(w io.Writer, titre string, cols []Colonne, f func(Colonne) string) {
	var vs []string
	for _, c := range cols {
		if v := f(c); v != "" {
			vs = append(vs, v)
		}
	}
	if len(vs) == 0 {
		return
	}
	fmt.Fprintln(w, titre)
	for _, v := range vs {
		fmt.Fprintf(w, "  - %s\n", v)
	}
}
