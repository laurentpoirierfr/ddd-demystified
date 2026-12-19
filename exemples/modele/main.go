// Commande modele : les démonstrations de la partie IV, sur le modèle du
// contexte Contrats.
//
//	go run . primitifs
//	go run . valeurs
//	go run . franchise
//	go run . identite
//	go run . racine
//	go run . taille
//	DATABASE_URL=… go run . concurrence|verrou|migrations
//	go run . evenements|contenu|publication
//	go run . tarif|eligibilite|politiques
//	go run . modeles-temps|retroactif|bitemporel
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/primitif"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func date(a int, m time.Month, j int) time.Time { return time.Date(a, m, j, 0, 0, 0, 0, time.UTC) }

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage : modele primitifs|valeurs|franchise|identite|racine|taille|concurrence|verrou|migrations|evenements|contenu|publication|tarif|eligibilite|politiques|modeles-temps|retroactif|bitemporel")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "primitifs":
		primitifs()
	case "valeurs":
		valeurs()
	case "franchise":
		franchise()
	case "identite":
		identite()
	case "racine":
		racine()
	case "taille":
		tailles()
	case "concurrence":
		concurrence()
	case "verrou":
		verrou()
	case "migrations":
		migrations()
	case "evenements":
		evenements()
	case "contenu":
		contenu()
	case "publication":
		publier()
	case "tarif":
		tarif()
	case "eligibilite":
		eligibilite()
	case "politiques":
		politiques()
	case "modeles-temps":
		modeles()
	case "retroactif":
		retroactif()
	case "bitemporel":
		bitemporel()
	default:
		os.Exit(2)
	}
}

func primitifs() {
	fmt.Println("1. Trois int64 : dommages 2 800, franchise 300, plafond 2 000")
	fmt.Println("   Indemnite(2800, 300, 2000) =", primitif.Indemnite(2800, 300, 2000))
	fmt.Println("   Indemnite(2800, 2000, 300) =", primitif.Indemnite(2800, 2000, 300), " ← franchise et plafond intervertis, compile")
	fmt.Println("   Indemnite(-500, 300, 2000) =", primitif.Indemnite(-500, 300, 2000), " ← dommages négatifs, acceptés")
	fmt.Println("   Indemnite(200, 300, 2000)  =", primitif.Indemnite(200, 300, 2000), " ← franchise plus grande que les dommages")
	fmt.Println("2. Une prime de 412 € en 12 mensualités, en float64")
	parts := primitif.Echeancier(412, 12)
	s := 0.0
	for _, p := range parts {
		s += p
	}
	fmt.Printf("   12 × %.2f = %.2f €, soit %.0f centimes perdus\n", parts[0], s, (412-s)*100)
	a, b := 0.1, 0.2
	fmt.Printf("   0.1 + 0.2 = %.17f\n", a+b)
}

func valeurs() {
	fmt.Println("Lire des montants :")
	for _, s := range []string{"1 500,00 €", "412", "34,5", "-20 €", "12,345 €", "douze"} {
		m, err := valeur.LireMontant(s)
		if err != nil {
			fmt.Printf("  %-12q refusé : %v\n", s, err)
			continue
		}
		fmt.Printf("  %-12q → %s\n", s, m)
	}
	fmt.Println("Construire des périodes :")
	p, _ := valeur.PeriodeDu(date(2026, 1, 1), date(2026, 2, 28))
	fmt.Printf("  du 2026-01-01 au 2026-02-28 → %v\n", p)
	_, err := valeur.PeriodeDu(date(2026, 3, 1), date(2026, 2, 1))
	fmt.Printf("  du 2026-03-01 au 2026-02-01 → %v\n", err)
	fmt.Println("Égalité par valeur :")
	c, _ := valeur.Centimes(30000)
	fmt.Println("  Euros(300) == Centimes(30000) :", valeur.Euros(300) == c)
	fmt.Println("Immuabilité :")
	ouverte := valeur.NouvellePeriode(date(2026, 1, 1))
	close, _ := ouverte.Close(date(2026, 2, 28))
	fmt.Println("  ouverte              :", ouverte)
	fmt.Println("  ouverte.Close(28/02) :", close)
	fmt.Println("  ouverte, après       :", ouverte)
	fmt.Println("Répartir 412 € en 12 mensualités :")
	parts := valeur.Euros(412).Repartir(12)
	somme := valeur.Euros(0)
	for _, p := range parts {
		somme = somme.Plus(p)
	}
	fmt.Printf("  4 × %s + 8 × %s = %s\n", parts[0], parts[11], somme)
}

func franchise() {
	fixe := valeur.FranchiseFixe(valeur.Euros(300))
	prop, _ := valeur.FranchiseProportionnelle(10, valeur.Euros(300), valeur.Euros(1500))
	plafond := valeur.Euros(20000)
	fmt.Println("Franchise A :", fixe)
	fmt.Println("Franchise B :", prop)
	fmt.Println("Plafond     :", plafond)
	fmt.Printf("%-13s %-13s %-13s %-13s %s\n", "dommages", "franchise A", "indemnité A", "franchise B", "indemnité B")
	for _, d := range []int64{200, 800, 2800, 9000, 25000} {
		m := valeur.Euros(d)
		fmt.Printf("%-13s %-13s %-13s %-13s %s\n", m, fixe.Sur(m), valeur.Indemnite(m, fixe, plafond),
			prop.Sur(m), valeur.Indemnite(m, prop, plafond))
	}
	_, err := valeur.FranchiseProportionnelle(10, valeur.Euros(1500), valeur.Euros(300))
	fmt.Println("Franchise de 10 %, minimum 1 500 €, maximum 300 € :", err)
}
