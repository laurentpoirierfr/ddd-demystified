package main

// Les commandes du chapitre III.6 : remplacer l'ancien système pas à pas.

import (
	"fmt"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/ancien"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/etrangleur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/nouveau"
)

func resume(c contrats.Contrat) string {
	return fmt.Sprintf("%s %s, %s, %s par an", c.Numero, c.Produit, c.Etat, euros(c.PrimeAnnuelle))
}

func euros(centimes int64) string { return fmt.Sprintf("%d,%02d €", centimes/100, centimes%100) }

func uneLigne(err error) string { return strings.ReplaceAll(err.Error(), "\n", " ; ") }

func comptes(g *etrangleur.Aiguillage) {
	anc, nouv := g.Comptes()
	fmt.Printf("Propriétaires : %d dans l'ancien système, %d dans le contexte Contrats\n", anc, nouv)
}

func lire(g *etrangleur.Aiguillage, num string) contrats.Contrat {
	c, p, err := g.Lire(num)
	if err != nil {
		fmt.Printf("Lire %s : servi par %s, %s\n", num, p, uneLigne(err))
		return c
	}
	fmt.Printf("Lire %s : servi par %s, %s\n", num, p, resume(c))
	return c
}

func avenant(g *etrangleur.Aiguillage, num string, prime int64) {
	if err := g.ChangerPrime(num, prime); err != nil {
		fmt.Printf("Avenant %s à %s : refusé, %s\n", num, euros(prime), uneLigne(err))
		return
	}
	fmt.Printf("Avenant %s à %s : accepté par %s\n", num, euros(prime), g.Proprietaire(num))
}

func brutAncien(a *ancien.Systeme, num string) {
	e, _ := a.Lire(num)
	fmt.Printf("  dans l'ancien système : %s MT_PRIME=%s\n", num, e.MtPrime)
}

func reprendreTout(a *ancien.Systeme, g *etrangleur.Aiguillage, bavard bool) {
	for _, num := range a.Numeros() {
		if g.Proprietaire(num) == etrangleur.Nouveau {
			continue
		}
		err := g.Reprendre(num)
		switch {
		case !bavard:
		case err != nil:
			fmt.Printf("  reste    %s : %s\n", num, uneLigne(err))
		default:
			fmt.Printf("  repris   %s\n", num)
		}
	}
}

// aiguiller : l'aiguillage, et la reprise contrat par contrat (III.6.1).
func aiguiller(es []historique.Enreg) {
	a := ancien.Nouveau(es)
	g := etrangleur.NouvelAiguillage(a, nouveau.Nouveau())
	comptes(g)
	avant := lire(g, "H-1042")
	fmt.Println("Reprise, contrat par contrat :")
	reprendreTout(a, g, true)
	comptes(g)
	apres := lire(g, "H-1042")
	meme := "non"
	if fmt.Sprint(avant) == fmt.Sprint(apres) {
		meme = "oui"
	}
	fmt.Printf("Le même contrat qu'avant la reprise : %s\n", meme)
	avenant(g, "H-1042", 43000)
	brutAncien(a, "H-1042")
	avenant(g, "H-0312", 28000)
}

// doubler : la double écriture comparée au propriétaire unique (III.6.2).
func doubler() {
	const contratsSimules, avenants, graine = 1000, 10000, 42
	fmt.Printf("%d contrats repris, %d avenants, graine %d\n", contratsSimules, avenants, graine)
	fmt.Printf("%-8s %-20s %8s %8s %8s %10s %7s\n", "échecs", "stratégie", "acceptés", "refusés", "partiels", "en attente", "écarts")
	for _, taux := range []float64{0.001, 0.01, 0.05} {
		for _, s := range []etrangleur.Strategie{etrangleur.DoubleEcriture, etrangleur.ProprietaireUnique} {
			b := etrangleur.Simuler(s, graine, contratsSimules, avenants, taux)
			fmt.Printf("%-8s %-20s %8d %8d %8d %10d %7d\n", strings.Replace(fmt.Sprintf("%.1f %%", taux*100), ".", ",", 1),
				s, b.Acceptes, b.Refuses, b.Partiels, b.EnAttente, b.Ecarts)
		}
	}
}

// rendre : le retour arrière, et ce qui reste dans l'ancien système (III.6.3).
func rendre(es []historique.Enreg) {
	a := ancien.Nouveau(es)
	g := etrangleur.NouvelAiguillage(a, nouveau.Nouveau())
	reprendreTout(a, g, false)
	comptes(g)

	fmt.Println("\n== Un retour arrière, avec la synchronisation retour")
	avenant(g, "H-1042", 43000)
	brutAncien(a, "H-1042")
	fmt.Printf("Rendre H-1042 : %v\n", resultat(g.Rendre("H-1042")))
	lire(g, "H-1042")

	fmt.Println("\n== Un retour arrière, sans la synchronisation retour")
	g.SansRetour = true
	avenant(g, "A-5520", 65000)
	brutAncien(a, "A-5520")
	fmt.Printf("Rendre A-5520 : %v\n", resultat(g.Rendre("A-5520")))
	lire(g, "A-5520")
	g.SansRetour = false

	fmt.Println("\n== Un retour arrière pendant une panne de l'ancien système")
	a.Panne = func() bool { return true }
	avenant(g, "H-2087", 40000)
	fmt.Printf("En attente de l'ancien système : %d\n", g.EnAttente())
	fmt.Printf("Rendre H-2087 : %v\n", resultat(g.Rendre("H-2087")))
	a.Panne = nil
	fmt.Printf("L'ancien système revient ; en attente après synchronisation : %d\n", g.Synchroniser())
	fmt.Printf("Rendre H-2087 : %v\n", resultat(g.Rendre("H-2087")))
	lire(g, "H-2087")

	fmt.Println("\n== Corriger dans l'ancien système, puis reprendre")
	e, _ := a.Lire("H-0999")
	fmt.Printf("H-0999 : DT_EFF=%s DT_ECH=%s, reprise : %v\n", e.DtEff, e.DtEch, resultat(g.Reprendre("H-0999")))
	e.DtEff = "20240229"
	_ = a.Ecrire(e)
	fmt.Printf("H-0999 : DT_EFF=%s DT_ECH=%s, reprise : %v\n", e.DtEff, e.DtEch, resultat(g.Reprendre("H-0999")))
	e.DtEch = "0229"
	_ = a.Ecrire(e)
	fmt.Printf("H-0999 : DT_EFF=%s DT_ECH=%s, reprise : %v\n", e.DtEff, e.DtEch, resultat(g.Reprendre("H-0999")))

	fmt.Println("\n== Ce qui reste dans l'ancien système")
	fmt.Println("Reprise des contrats de l'ancien système :")
	reprendreTout(a, g, true)
	comptes(g)
}

func resultat(err error) string {
	if err == nil {
		return "fait"
	}
	return "refus, " + uneLigne(err)
}
