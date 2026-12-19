package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/temps"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func j(m time.Month, d int) time.Time { return date(2026, m, d) }

func jour(t time.Time) string { return t.Format("02/01") }

// Les saisies sur le plafond dégât des eaux de H-1042, dans l'ordre où
// elles ont été faites.
var saisies = []struct {
	quoi           string
	v              valeur.Montant
	effet, saisiLe time.Time
}{
	{"souscription", valeur.Euros(2000), j(1, 1), j(1, 1)},
	{"avenant rétroactif", valeur.Euros(5000), j(3, 1), j(4, 5)},
	{"avenant à effet futur", valeur.Euros(3000), j(7, 1), j(6, 1)},
}

func journal(n int) {
	fmt.Println("Saisies sur le plafond dégât des eaux de H-1042 :")
	for _, s := range saisies[:n] {
		fmt.Printf("  saisi le %s : %-22s %s à partir du %s\n", jour(s.saisiLe), s.quoi, s.v, jour(s.effet))
	}
}

func modeles() {
	journal(2)
	var e temps.Ecrase
	var u temps.Unitemporel
	var b temps.Bitemporel
	for _, s := range saisies[:2] {
		e.Enregistrer(s.v, s.effet, s.saisiLe)
		u.Enregistrer(s.v, s.effet, s.saisiLe)
		b.Enregistrer(s.v, s.effet, s.saisiLe)
	}
	fmt.Println("Le 15/04, après l'avenant rétroactif. Sinistre survenu le 10/03, réglé le 20/03.")
	fmt.Printf("  %-34s %-14s %-14s %s\n", "", "écrasé", "effet seul", "bitemporel")
	vu, _ := u.Lire(j(3, 10))
	vb, _ := b.Lire(j(3, 10), j(4, 15))
	fmt.Printf("  %-34s %-14s %-14s %s\n", "plafond qui s'appliquait le 10/03", e.Valeur, vu, vb)
	vb, _ = b.Lire(j(3, 10), j(3, 20))
	fmt.Printf("  %-34s %-14s %-14s %s\n", "plafond connu le 20/03 (règlement)", "?", "?", vb)
	vu, _ = u.Lire(j(2, 10))
	vb, _ = b.Lire(j(2, 10), j(4, 15))
	fmt.Printf("  %-34s %-14s %-14s %s\n", "plafond qui s'appliquait le 10/02", "?", vu, vb)
}

func retroactif() {
	var b temps.Bitemporel
	for _, s := range saisies[:2] {
		b.Enregistrer(s.v, s.effet, s.saisiLe)
	}
	dommages, f := valeur.Euros(2800), valeur.FranchiseFixe(valeur.Euros(300))
	pAlors, _ := b.Lire(j(3, 10), j(3, 20))
	pReel, _ := b.Lire(j(3, 10), j(4, 5))
	verse := valeur.Indemnite(dommages, f, pAlors)
	du := valeur.Indemnite(dommages, f, pReel)
	fmt.Println("Dossier S-0310 : survenu le 10/03, 2 800 € de dommages, franchise 300 €")
	fmt.Printf("  réglé le 20/03 avec le plafond connu alors (%s) : %s\n", pAlors, verse)
	fmt.Printf("  avenant saisi le 05/04, effet au 01/03 : plafond %s\n", pReel)
	fmt.Printf("  indemnité due avec le plafond réel             : %s\n", du)
	fmt.Printf("  complément à verser                            : %s\n", du.AuDela(verse))
}

func bitemporel() {
	journal(3)
	var b temps.Bitemporel
	for _, s := range saisies {
		b.Enregistrer(s.v, s.effet, s.saisiLe)
	}
	fmt.Println("Lignes de l'historique (on n'efface jamais) :")
	fmt.Printf("  %-12s %-6s %-6s %-9s %s\n", "valeur", "effet", "au", "saisi le", "remplacé le")
	for _, l := range b.Lignes {
		au, rem := "—", "—"
		if !l.Effet.Au.IsZero() {
			au = jour(l.Effet.Au)
		}
		if !l.RemplaceLe.IsZero() {
			rem = jour(l.RemplaceLe)
		}
		fmt.Printf("  %-12s %-6s %-6s %-9s %s\n", l.Valeur, jour(l.Effet.Du), au, jour(l.SaisiLe), rem)
	}
	fmt.Println("Plafond, selon la date d'effet (lignes) et la date de connaissance (colonnes) :")
	connus := []time.Time{j(3, 20), j(5, 1), j(7, 15)}
	ligne := fmt.Sprintf("  %-8s", "effet")
	for _, c := range connus {
		ligne += fmt.Sprintf(" %-14s", "connu le "+jour(c))
	}
	fmt.Println(strings.TrimRight(ligne, " "))
	for _, e := range []time.Time{j(2, 10), j(3, 10), j(8, 1)} {
		ligne := fmt.Sprintf("  %-8s", jour(e))
		for _, c := range connus {
			v, _ := b.Lire(e, c)
			ligne += fmt.Sprintf(" %-14s", v)
		}
		fmt.Println(strings.TrimRight(ligne, " "))
	}
}
