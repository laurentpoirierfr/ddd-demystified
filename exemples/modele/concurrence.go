package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/depot"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

const h1042 contrat.Numero = "H-1042"

var (
	demenagement   = contrat.Bien{Adresse: "4 allée des Pins, Bordeaux", Valeur: valeur.Euros(150000)}
	nouveauPlafond = valeur.Euros(280000)
)

func ouvrir(ctx context.Context) *depot.Depot {
	url := os.Getenv("DATABASE_URL")
	if _, err := depot.Migrer(url, 0); err != nil {
		panic(err)
	}
	d, err := depot.Ouvrir(ctx, url)
	if err != nil {
		panic(err)
	}
	return d
}

// remettre recrée le contrat H-1042 de départ.
func remettre(ctx context.Context, d *depot.Depot) {
	_ = d.Supprimer(ctx, h1042)
	f := valeur.FranchiseFixe(valeur.Euros(300))
	c, err := contrat.Nouveau(h1042, "Mme Martin", contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)},
		date(2026, 1, 1),
		contrat.Garantie{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(140000)},
		contrat.Garantie{Nature: contrat.DegatDesEaux, Franchise: f, Plafond: valeur.Euros(2000)},
		contrat.Garantie{Nature: contrat.CatastropheNaturelle, Franchise: valeur.FranchiseFixe(valeur.Euros(380)), Plafond: valeur.Euros(140000)})
	if err != nil {
		panic(err)
	}
	if err := d.Creer(ctx, c); err != nil {
		panic(err)
	}
}

func lire(ctx context.Context, d *depot.Depot) *contrat.Contrat {
	c, err := d.Lire(ctx, h1042)
	if err != nil {
		panic(err)
	}
	return c
}

func plafondIncendie(c *contrat.Contrat) valeur.Montant {
	for _, g := range c.Garanties() {
		if g.Nature == contrat.Incendie {
			return g.Plafond
		}
	}
	return valeur.Montant{}
}

func decrire(c *contrat.Contrat) string {
	return fmt.Sprintf("version %d, bien %s, plafond incendie %s", c.Version(), c.Bien().Valeur, plafondIncendie(c))
}

func ok(err error) string {
	if err != nil {
		return "refusé : " + strings.ReplaceAll(err.Error(), "\n", " ; ")
	}
	return "ok"
}

func depart(ctx context.Context, d *depot.Depot) (*contrat.Contrat, *contrat.Contrat) {
	remettre(ctx, d)
	fmt.Println("  départ   :", decrire(lire(ctx, d)))
	a, b := lire(ctx, d), lire(ctx, d)
	fmt.Println("  Alice lit le contrat ; Bruno lit le contrat")
	fmt.Println("  Alice : déménagement vers un bien de 150 000 € :", ok(a.ChangerBien(demenagement)))
	if b != nil {
		fmt.Println("  Bruno : plafond incendie porté à 280 000 €     :", ok(b.ModifierPlafond(contrat.Incendie, nouveauPlafond)))
	}
	return a, b
}

func departSansBruno(ctx context.Context, d *depot.Depot) *contrat.Contrat {
	remettre(ctx, d)
	fmt.Println("  départ   :", decrire(lire(ctx, d)))
	a := lire(ctx, d)
	fmt.Println("  Alice lit le contrat")
	fmt.Println("  Alice : déménagement vers un bien de 150 000 € :", ok(a.ChangerBien(demenagement)))
	return a
}

func concurrence() {
	ctx := context.Background()
	d := ouvrir(ctx)
	defer d.Fermer()
	fmt.Println("1. Chacun enregistre tout le contrat, sans verrou")
	a, b := depart(ctx, d)
	fmt.Println("  Alice enregistre :", ok(d.Ecraser(ctx, a)))
	fmt.Println("  Bruno enregistre :", ok(d.Ecraser(ctx, b)))
	fmt.Println("  en base  :", decrire(lire(ctx, d)))
	fmt.Println("  → le déménagement d'Alice est perdu")
	fmt.Println("2. Chacun met à jour sa colonne, sans passer par l'agrégat")
	remettre(ctx, d)
	fmt.Println("  départ   :", decrire(lire(ctx, d)))
	fmt.Println("  Alice met à jour le bien    :", ok(d.ChangerBien(ctx, h1042, demenagement)))
	fmt.Println("  Bruno met à jour le plafond :", ok(d.ModifierPlafond(ctx, h1042, contrat.Incendie, nouveauPlafond)))
	_, err := d.Lire(ctx, h1042)
	fmt.Println("  relecture :", ok(err))
	fmt.Println("  → les deux changements sont passés ; ensemble, ils violent un invariant")
}

func verrou() {
	ctx := context.Background()
	d := ouvrir(ctx)
	defer d.Fermer()
	fmt.Println("1. Verrou optimiste")
	a, b := depart(ctx, d)
	fmt.Println("  Alice enregistre :", ok(d.Enregistrer(ctx, a)))
	err := d.Enregistrer(ctx, b)
	fmt.Println("  Bruno enregistre :", ok(err))
	fmt.Println("  conflit détecté  :", errors.Is(err, depot.ErrConflit))
	fmt.Println("  en base  :", decrire(lire(ctx, d)))
	fmt.Println("  Bruno relit et rejoue sa commande")
	b = lire(ctx, d)
	fmt.Println("  Bruno relit      :", decrire(b))
	fmt.Println("  Bruno : plafond incendie porté à 280 000 €     :", ok(b.ModifierPlafond(contrat.Incendie, nouveauPlafond)))
	fmt.Println("2. Verrou optimiste, sur des changements compatibles")
	a = departSansBruno(ctx, d)
	c := lire(ctx, d)
	vol := contrat.Garantie{Nature: contrat.Vol, Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(8000)}
	fmt.Println("  Chloé lit le contrat, et ajoute la garantie vol :", ok(c.AjouterGarantie(vol)))
	fmt.Println("  Alice enregistre :", ok(d.Enregistrer(ctx, a)))
	fmt.Println("  Chloé enregistre :", ok(d.Enregistrer(ctx, c)))
	for essai := 2; ; essai++ {
		c = lire(ctx, d)
		if err := c.AjouterGarantie(vol); err != nil {
			fmt.Println("  Chloé, essai", essai, ":", ok(err))
			break
		}
		err := d.Enregistrer(ctx, c)
		fmt.Println("  Chloé relit, rejoue et enregistre, essai", essai, ":", ok(err))
		if !errors.Is(err, depot.ErrConflit) {
			break
		}
	}
	f := lire(ctx, d)
	fmt.Printf("  en base  : %s, %d garanties\n", decrire(f), len(f.Garanties()))
}

func migrations() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	d, err := depot.Ouvrir(ctx, url)
	if err != nil {
		panic(err)
	}
	defer d.Fermer()
	montrer := func(quoi string, cible uint) {
		v, err := depot.Migrer(url, cible)
		if err != nil {
			fmt.Println(quoi, ":", err)
			return
		}
		cols, _ := d.Colonnes(ctx, "contrat")
		fmt.Printf("%-28s version %d ; contrat : %s\n", quoi, v, strings.Join(cols, ", "))
	}
	montrer("migrer jusqu'à la 1", 1)
	montrer("migrer jusqu'au bout", 0)
	montrer("migrer encore", 0)
	montrer("revenir à la 1", 1)
	montrer("migrer jusqu'au bout", 0)
}
