package main

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/ouvert"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/taille"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func garanties() []contrat.Garantie {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	return []contrat.Garantie{
		{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(250000)},
		{Nature: contrat.DegatDesEaux, Franchise: f, Plafond: valeur.Euros(2000)},
		{Nature: contrat.CatastropheNaturelle, Franchise: valeur.FranchiseFixe(valeur.Euros(380)), Plafond: valeur.Euros(250000)},
	}
}

func natures(gs []contrat.Garantie) string {
	s := ""
	for i, g := range gs {
		if i > 0 {
			s += ", "
		}
		s += string(g.Nature)
	}
	return s
}

func identite() {
	lilas := contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)}
	a, _ := contrat.Nouveau("H-1042", "Mme Martin", lilas, date(2026, 1, 1), garanties()...)
	b, _ := contrat.Nouveau("H-3001", "Mme Martin", lilas, date(2026, 1, 1), garanties()...)
	fmt.Println("Deux contrats aux attributs identiques :")
	fmt.Printf("  %s et %s, même assurée, même bien, mêmes garanties\n", a.Numero(), b.Numero())
	fmt.Println("  même contrat ?", a.MemeContrat(b))
	avant := *a
	_ = a.ChangerBien(contrat.Bien{Adresse: "4 allée des Pins, Bordeaux", Valeur: valeur.Euros(320000)})
	fmt.Println("Le contrat H-1042 après un déménagement :")
	fmt.Printf("  avant : %s, %s\n", avant.Bien().Adresse, avant.Bien().Valeur)
	fmt.Printf("  après : %s, %s\n", a.Bien().Adresse, a.Bien().Valeur)
	fmt.Println("  même contrat ?", avant.MemeContrat(a))
	fmt.Println("Deux montants de même valeur :")
	fmt.Println("  Euros(300) == Euros(300) :", valeur.Euros(300) == valeur.Euros(300))
}

func racine() {
	fmt.Println("1. Sans racine : les garanties sont publiques")
	o := ouvert.Contrat{Numero: "H-1042", Garanties: garanties()}
	o.Garanties = o.Garanties[:2] // « on n'a pas besoin des catastrophes naturelles »
	fmt.Printf("   garanties : %s\n", natures(o.Garanties))
	fmt.Println("   accepté : plus de catastrophe naturelle, et personne ne l'a vu")
	fmt.Println("2. Racine qui fuit : champs privés, mais l'accesseur rend la tranche interne")
	f := ouvert.NouveauFuyant(garanties()...)
	g := f.Garanties()
	g[1].Plafond = valeur.Euros(900000)
	fmt.Printf("   plafond dégât des eaux du contrat : %s\n", f.Garanties()[1].Plafond)
	fmt.Println("3. Avec la racine")
	lilas := contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)}
	c, _ := contrat.Nouveau("H-1042", "Mme Martin", lilas, date(2026, 1, 1), garanties()...)
	fmt.Println("   RetirerGarantie(catastrophe naturelle) :", erreur(c.RetirerGarantie(contrat.CatastropheNaturelle)))
	h := c.Garanties()
	h[1].Plafond = valeur.Euros(900000)
	fmt.Printf("   copie modifiée ; plafond dégât des eaux du contrat : %s\n", c.Garanties()[1].Plafond)
	fmt.Println("   AjouterGarantie(vol, plafond 400 000 €) :", erreur(c.AjouterGarantie(contrat.Garantie{
		Nature: contrat.Vol, Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(400000)})))
	fmt.Println("   AjouterGarantie(vol, plafond 8 000 €)    :", erreur(c.AjouterGarantie(contrat.Garantie{
		Nature: contrat.Vol, Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(8000)})))
	_ = c.Resilier(date(2026, 6, 30))
	fmt.Println("   après résiliation, RetirerGarantie(vol) :", erreur(c.RetirerGarantie(contrat.Vol)))
	fmt.Printf("   garanties : %s\n", natures(c.Garanties()))
}

func erreur(err error) string {
	if err == nil {
		return "ok"
	}
	for _, e := range []error{contrat.ErrCatNatObligatoire, contrat.ErrPlafondSuperieur, contrat.ErrContratResilie} {
		if errors.Is(err, e) {
			return "refusé : " + err.Error()
		}
	}
	return "refusé : " + err.Error()
}

func tailles() {
	ops := taille.Simuler(10000, 42)
	// Le grand agrégat traîne cinq ans d'historique : 60 paiements, les
	// avenants passés, et en moyenne un demi-dossier de 14 actions.
	grand := taille.Mesurer(ops, func(o taille.Operation) (string, int) {
		return strconv.Itoa(o.Contrat), 60 + o.Passe + 7
	})
	// Les petits : le contrat garde ses avenants, l'échéancier ne garde que
	// l'année en cours, le dossier naît avec le sinistre.
	petits := taille.Mesurer(ops, func(o taille.Operation) (string, int) {
		switch o.Sorte {
		case "dossier":
			return "D" + strconv.Itoa(o.Dossier), 0
		case "paiement":
			return "E" + strconv.Itoa(o.Contrat), 0
		}
		return "C" + strconv.Itoa(o.Contrat), o.Passe
	})
	fmt.Println("Une année, 10 000 contrats (graine 42)")
	fmt.Printf("%-40s %12s %12s\n", "", "un agrégat", "trois")
	fmt.Printf("%-40s %12d %12d\n", "opérations", grand.Operations, petits.Operations)
	fmt.Printf("%-40s %12d %12d\n", "conflits (même agrégat, même moment)", grand.Conflits, petits.Conflits)
	fmt.Printf("%-40s %12.1f %12.1f\n", "entités chargées par opération", float64(grand.Charges)/float64(grand.Operations),
		float64(petits.Charges)/float64(petits.Operations))
}
