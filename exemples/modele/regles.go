package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/regles"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

var prospects = []regles.Risque{
	{Nom: "Mme Martin", Maison: true, Surface: 120, Zone: 2, ResidencePrincipale: true, Serrure3Points: true, Options: []contrat.Nature{contrat.Vol}},
	{Nom: "M. Bernard", Surface: 45, Zone: 1, ResidencePrincipale: true},
	{Nom: "Mme Petit", Maison: true, Surface: 180, Zone: 3, Inondable: true, SinistresTroisAns: 2, Options: []contrat.Nature{contrat.Vol, contrat.BrisDeGlace}},
	{Nom: "M. Durand", Maison: true, Surface: 450, Zone: 1, SinistresTroisAns: 4, ResidencePrincipale: true},
	{Nom: "Mme Leroy", Surface: 30, Zone: 1, ResidencePrincipale: true, Options: []contrat.Nature{contrat.BrisDeGlace}},
}

func tarif() {
	b := regles.BaremeAu(date(2026, 3, 1))
	fmt.Println("Tarification,", b.Nom)
	for _, r := range prospects {
		p, detail := b.Prime(r)
		fmt.Printf("%-11s %s\n", r.Nom, p)
		for _, l := range detail {
			fmt.Println("    " + l)
		}
	}
}

func eligibilite() {
	fmt.Println("Souscriptible ?")
	for _, r := range prospects {
		raisons := regles.Souscriptible.Raisons(r)
		if len(raisons) == 0 {
			fmt.Printf("  %-11s oui\n", r.Nom)
			continue
		}
		fmt.Printf("  %-11s non : %s\n", r.Nom, strings.Join(raisons, " ; "))
	}
	// La même spécification, et une autre, pour sélectionner dans un
	// portefeuille de 10 000 contrats (graine fixe).
	g := rand.New(rand.NewPCG(7, 1))
	souscr, offre := 0, 0
	for range 10000 {
		r := regles.Risque{Maison: g.IntN(2) == 0, Surface: 20 + g.IntN(400), Zone: 1 + g.IntN(3),
			Inondable: g.IntN(10) == 0, SinistresTroisAns: [...]int{0, 0, 0, 0, 0, 1, 1, 2, 3, 4}[g.IntN(10)],
			ResidencePrincipale: g.IntN(10) < 8, Serrure3Points: g.IntN(2) == 0}
		if g.IntN(3) == 0 {
			r.Options = []contrat.Nature{contrat.Vol}
		}
		if regles.Satisfaite(regles.Souscriptible, r) {
			souscr++
			if regles.Satisfaite(regles.OffreBrisSansFranchise, r) {
				offre++
			}
		}
	}
	fmt.Println("Portefeuille de 10 000 risques (graine 7) :")
	fmt.Printf("  souscriptibles selon les règles d'aujourd'hui : %d\n", souscr)
	fmt.Printf("  parmi eux, éligibles à l'offre bris de glace sans franchise : %d\n", offre)
}

func politiques() {
	r := prospects[0]
	fmt.Println("Même risque, deux dates d'effet :")
	for _, d := range []string{"2026-12-31", "2027-01-01"} {
		a, _ := strconv.Atoi(d[:4])
		m, _ := strconv.Atoi(d[5:7])
		j, _ := strconv.Atoi(d[8:])
		b := regles.BaremeAu(date(a, time.Month(m), j))
		p, _ := b.Prime(r)
		fmt.Printf("  effet %s : %s, %s\n", d, b.Nom, p)
	}
	fmt.Println("Politique : quand le bien change de valeur, proposer les plafonds à 80 %")
	f := valeur.FranchiseFixe(valeur.Euros(300))
	gs := []contrat.Garantie{
		{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(240000)},
		{Nature: contrat.DegatDesEaux, Franchise: f, Plafond: valeur.Euros(2000)},
		{Nature: contrat.CatastropheNaturelle, Franchise: f, Plafond: valeur.Euros(240000)},
	}
	e := contrat.BienChange{Contrat: "H-1042", Ancien: contrat.Bien{Valeur: valeur.Euros(300000)}, Nouveau: contrat.Bien{Valeur: valeur.Euros(150000)}}
	fmt.Printf("  BienChange H-1042 : %s → %s\n", e.Ancien.Valeur, e.Nouveau.Valeur)
	for _, c := range regles.QuandBienChange(e, gs) {
		fmt.Printf("  → ProposerPlafond %s, %s, %s\n", c.Contrat, c.Nature, c.Plafond)
	}
}
