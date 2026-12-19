// Commande assurance : le décompte d'une indemnité et les dates d'un
// sinistre, pour le chapitre I.2.
//
//	go run . decompte
//	go run . dates
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/assurance/dates"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/assurance/decompte"
)

func main() {
	if len(os.Args) != 2 {
		usage()
	}
	switch os.Args[1] {
	case "decompte":
		calculeDecompte()
	case "dates":
		quatreDates()
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage : assurance decompte|dates")
	os.Exit(2)
}

func calculeDecompte() {
	biens := []decompte.Bien{
		{Libelle: "Canapé et livres", Mobilier: true, ValeurANeuf: 400000, VetustePct: 25},
		{Libelle: "Peintures du séjour", Mobilier: false, ValeurANeuf: 120000},
	}
	g := decompte.Garantie{Franchise: 30000, Plafond: 500000,
		CapitalMobilier: 1500000, ValeurMobilier: 2500000, ReglePropAppliq: true}
	fmt.Println("Contrat H-2087, dégât des eaux du 9 mars 2026")
	fmt.Println()
	lignes, _ := decompte.Calcule(biens, g)
	for _, l := range lignes {
		fmt.Printf("%-48s %12v\n", l.Libelle, l.Montant)
	}
	fmt.Println()
	g.ReglePropAppliq = false
	_, sans := decompte.Calcule(biens, g)
	fmt.Printf("%-48s %12v\n", "Même décompte, règle proportionnelle écartée", sans)
}

var joursFr = [...]string{"dim.", "lun.", "mar.", "mer.", "jeu.", "ven.", "sam."}

func jour(m time.Month, j int) time.Time { return time.Date(2026, m, j, 0, 0, 0, 0, time.UTC) }

func quatreDates() {
	survenance := jour(2, 20)   // la fuite commence (estimation du plombier)
	connaissance := jour(2, 27) // l'assuré la découvre en vidant l'appartement
	declaration := jour(3, 3)   // il la déclare
	saisie := jour(3, 4)        // le gestionnaire l'enregistre
	finContrat := jour(2, 28)   // la résiliation prend effet
	f := func(t time.Time) string { return joursFr[t.Weekday()] + " " + t.Format("02/01/2006") }

	fmt.Println("Sinistre du contrat H-1042, résilié au", f(finContrat))
	fmt.Printf("  survenance    %s\n", f(survenance))
	fmt.Printf("  connaissance  %s\n", f(connaissance))
	fmt.Printf("  déclaration   %s\n", f(declaration))
	fmt.Printf("  saisie        %s\n", f(saisie))
	fmt.Println()

	ok := func(b bool) string {
		if b {
			return "oui"
		}
		return "non"
	}
	fmt.Println("Question                           date utilisée   réponse")
	fmt.Printf("%-34s %-15s %s\n", "Couvert ?", "survenance", ok(!survenance.After(finContrat)))
	fmt.Printf("%-34s %-15s %s\n", "Couvert ?", "saisie", ok(!saisie.After(finContrat)))
	n := dates.JoursOuvres(connaissance, declaration)
	fmt.Printf("%-34s %-15s %s (%d jours ouvrés)\n", "Déclaré dans les 5 jours ouvrés ?", "connaissance",
		ok(dates.DansLeDelai(connaissance, declaration, 5)), n)
	n = dates.JoursOuvres(survenance, declaration)
	fmt.Printf("%-34s %-15s %s (%d jours ouvrés)\n", "Déclaré dans les 5 jours ouvrés ?", "survenance",
		ok(dates.DansLeDelai(survenance, declaration, 5)), n)
}
