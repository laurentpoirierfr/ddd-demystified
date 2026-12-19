// Commande pourquoi : le même sinistre calculé par trois programmes, d'abord
// avec un modèle anémique, puis avec un modèle du domaine.
//
//	go run . anemique
//	go run . domaine
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/pourquoi/anemique"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/pourquoi/domaine"
)

func date(a int, m time.Month, j int) time.Time { return time.Date(a, m, j, 0, 0, 0, 0, time.UTC) }

// Le cas : le contrat H-1042 a pris effet le 1er janvier 2026 et a été résilié
// au 28 février, l'assuré ayant déménagé. Le 20 février, une fuite a abîmé le
// parquet : 2 800 € de dommages, déclarés le 3 mars. Franchise 300 €, plafond
// dégâts des eaux 2 000 €. Selon les conditions générales, il est couvert :
// min(2 800 − 300, 2 000) = 2 000 €.
var (
	effet      = date(2026, 1, 1)
	fin        = date(2026, 2, 28)
	survenance = date(2026, 2, 20)
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage : pourquoi anemique|domaine")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "anemique":
		anemie()
	case "domaine":
		modele()
	default:
		fmt.Fprintln(os.Stderr, "usage : pourquoi anemique|domaine")
		os.Exit(2)
	}
}

func anemie() {
	c := anemique.Contrat{Numero: "H-1042", Statut: "resilie", DateEffet: effet,
		DateFin: fin, Franchise: 300, PlafondDegatsEaux: 2000}
	s := anemique.Sinistre{Contrat: "H-1042", Nature: "degats-des-eaux",
		Survenance: survenance, Dommages: 2800}
	fmt.Println("Sinistre du 20/02/2026 sur H-1042 (résilié au 28/02),")
	fmt.Println("dommages 2800, franchise 300, plafond 2000 : attendu 2000,00 €")
	fmt.Println()
	calculs := []struct {
		qui string
		f   func(anemique.Contrat, anemique.Sinistre) (float64, error)
	}{
		{"espace assuré", anemique.EstimationEspaceAssure},
		{"lot de règlement", anemique.ReglementLotNocturne},
		{"export comptable", anemique.ProvisionExportComptable},
	}
	for _, k := range calculs {
		m, err := k.f(c, s)
		if err != nil {
			fmt.Printf("%-18s refusé : %v\n", k.qui, err)
			continue
		}
		fmt.Printf("%-18s %.2f €\n", k.qui, m)
	}
	fmt.Println()
	fmt.Println("Rien n'empêche un contrat incohérent :")
	c2 := anemique.Contrat{Numero: "H-1043", Statut: "actif", DateEffet: effet,
		DateFin: date(2025, 6, 1), Franchise: -150, PlafondDegatsEaux: 2000}
	m, _ := anemique.ProvisionExportComptable(c2, s)
	fmt.Printf("H-1043, fini avant d'avoir commencé, franchise -150 :\n")
	fmt.Printf("export comptable   %.2f € (plus que les dommages)\n", m)
}

func modele() {
	c := domaine.NouveauContrat("H-1042", effet, map[string]domaine.Garantie{
		"degats-des-eaux": {Franchise: domaine.Euros(300), Plafond: domaine.Euros(2000)},
	})
	if err := c.Resilier(fin); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("Le même sinistre, une seule règle, appelée par les trois programmes :")
	fmt.Println()
	for _, qui := range []string{"espace assuré", "lot de règlement", "export comptable"} {
		m, err := c.Indemnite("degats-des-eaux", survenance, domaine.Euros(2800))
		if err != nil {
			fmt.Printf("%-18s refusé : %v\n", qui, err)
			continue
		}
		fmt.Printf("%-18s %v\n", qui, m)
	}
	fmt.Println()
	fmt.Println("Les cas limites, tranchés par les conditions générales :")
	cas := []struct {
		libelle    string
		nature     string
		survenance time.Time
		dommages   domaine.Montant
	}{
		{"fuite le 28/02, dernier jour", "degats-des-eaux", fin, domaine.Euros(1000)},
		{"fuite le 01/03, lendemain", "degats-des-eaux", date(2026, 3, 1), domaine.Euros(1000)},
		{"dommages 200, franchise 300", "degats-des-eaux", survenance, domaine.Euros(200)},
		{"vol le 20/02", "vol", survenance, domaine.Euros(1000)},
	}
	for _, k := range cas {
		m, err := c.Indemnite(k.nature, k.survenance, k.dommages)
		if err != nil {
			fmt.Printf("%-30s refusé : %v\n", k.libelle, err)
			continue
		}
		fmt.Printf("%-30s %v\n", k.libelle, m)
	}
	fmt.Println()
	fmt.Println("Et le contrat incohérent ne se construit pas :")
	if _, err := domaine.NouveauMontant(-15000); err != nil {
		fmt.Println("franchise -150 :", err)
	}
	c2 := domaine.NouveauContrat("H-1043", effet, nil)
	if err := c2.Resilier(date(2025, 6, 1)); err != nil {
		fmt.Println("fin au 01/06/2025 :", err)
	}
}
