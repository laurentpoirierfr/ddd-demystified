package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/publication"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// Enveloppe entoure un événement pour le transport : ce qui sert à le
// router et à le dédoublonner, autour de ce qu'il dit.
type Enveloppe struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	VersionSchema int               `json:"version_schema"`
	SurvenuLe     time.Time         `json:"survenu_le"`
	Contrat       contrat.Numero    `json:"contrat"`
	Donnees       contrat.Evenement `json:"donnees"`
}

// histoire joue la vie d'un contrat et renvoie ses événements.
func histoire(n contrat.Numero, plafond int64) []contrat.Evenement {
	f := valeur.FranchiseFixe(valeur.Euros(300))
	c, err := contrat.Nouveau(n, "Mme Martin", contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)},
		date(2026, 1, 1),
		contrat.Garantie{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(plafond)},
		contrat.Garantie{Nature: contrat.CatastropheNaturelle, Franchise: valeur.FranchiseFixe(valeur.Euros(380)), Plafond: valeur.Euros(plafond)})
	if err != nil {
		panic(err)
	}
	vol := contrat.Garantie{Nature: contrat.Vol, Franchise: f, Plafond: valeur.Euros(8000)}
	for _, err := range []error{
		c.AjouterGarantie(vol),
		c.ModifierPlafond(contrat.Incendie, valeur.Euros(plafond+60000)),
		c.ChangerBien(contrat.Bien{Adresse: "4 allée des Pins, Bordeaux", Valeur: valeur.Euros(320000)}),
		c.Resilier(date(2026, 12, 31)),
	} {
		if err != nil {
			panic(err)
		}
	}
	return c.RetirerEvenements()
}

func evenements() {
	fmt.Println("Commandes sur H-1042, et événements produits :")
	f := valeur.FranchiseFixe(valeur.Euros(300))
	c, _ := contrat.Nouveau("H-1042", "Mme Martin", contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(300000)},
		date(2026, 1, 1),
		contrat.Garantie{Nature: contrat.Incendie, Franchise: f, Plafond: valeur.Euros(140000)},
		contrat.Garantie{Nature: contrat.CatastropheNaturelle, Franchise: valeur.FranchiseFixe(valeur.Euros(380)), Plafond: valeur.Euros(140000)})
	fmt.Println("  Nouveau(H-1042, incendie, catastrophe naturelle) : ok")
	fmt.Println("  AjouterGarantie(vol)                 :", ok(c.AjouterGarantie(contrat.Garantie{Nature: contrat.Vol, Franchise: f, Plafond: valeur.Euros(8000)})))
	fmt.Println("  ModifierPlafond(incendie, 200 000 €) :", ok(c.ModifierPlafond(contrat.Incendie, valeur.Euros(200000))))
	fmt.Println("  RetirerGarantie(catastrophe naturelle) :", strings.SplitN(ok(c.RetirerGarantie(contrat.CatastropheNaturelle)), " : ", 2)[0])
	fmt.Println("  ChangerBien(Bordeaux, 320 000 €)     :", ok(c.ChangerBien(contrat.Bien{Adresse: "4 allée des Pins, Bordeaux", Valeur: valeur.Euros(320000)})))
	fmt.Println("  Resilier(2026-12-31)                 :", ok(c.Resilier(date(2026, 12, 31))))
	evs := c.RetirerEvenements()
	fmt.Printf("%d événements :\n", len(evs))
	for _, e := range evs {
		fmt.Println("  " + resume(e))
	}
	fmt.Println("Retirés une seconde fois :", len(c.RetirerEvenements()))
}

func resume(e contrat.Evenement) string {
	switch x := e.(type) {
	case contrat.ContratSouscrit:
		return fmt.Sprintf("%-16s %s, effet %s, %d garanties", x.Nom(), x.Contrat, x.Effet.Format(time.DateOnly), len(x.Garanties))
	case contrat.GarantieAjoutee:
		return fmt.Sprintf("%-16s %s, %s, plafond %s", x.Nom(), x.Contrat, x.Garantie.Nature, x.Garantie.Plafond)
	case contrat.PlafondModifie:
		return fmt.Sprintf("%-16s %s, %s, de %s à %s", x.Nom(), x.Contrat, x.Nature, x.Ancien, x.Nouveau)
	case contrat.BienChange:
		return fmt.Sprintf("%-16s %s, %s → %s", x.Nom(), x.Contrat, x.Ancien.Valeur, x.Nouveau.Valeur)
	case contrat.ContratResilie:
		return fmt.Sprintf("%-16s %s, fin %s", x.Nom(), x.Contrat, x.Fin.Format(time.DateOnly))
	}
	return e.Nom()
}

func contenu() {
	evs := histoire("H-1042", 140000)
	env := Enveloppe{ID: "0193f2a4-7c1e-7b55-9a40-2f1d5e8c6b01", Type: evs[2].Nom(), VersionSchema: 1,
		SurvenuLe: time.Date(2026, 3, 12, 10, 42, 0, 0, time.UTC), Contrat: evs[2].Concerne(), Donnees: evs[2]}
	b, _ := json.MarshalIndent(env, "", "  ")
	fmt.Println("Un événement riche, dans son enveloppe :")
	fmt.Println(string(b))
	// Un abonné (le contexte Sinistres) suit le plafond incendie de 1 000
	// contrats, et traite les événements avec retard.
	var riche, maigre, appels, faux int
	for i := range 1000 {
		evs := histoire(contrat.Numero(fmt.Sprintf("H-%04d", i)), int64(100000+i*100))
		final := valeur.Euros(int64(100000+i*100) + 60000)
		plafond := valeur.Montant{}
		for _, e := range evs {
			r, _ := json.Marshal(Enveloppe{Type: e.Nom(), VersionSchema: 1, Contrat: e.Concerne(), Donnees: e})
			m, _ := json.Marshal(map[string]string{"type": "ContratModifie", "contrat": string(e.Concerne())})
			riche += len(r)
			maigre += len(m)
			appels++ // l'abonné d'un événement maigre rappelle l'API du contrat
			switch x := e.(type) {
			case contrat.ContratSouscrit:
				plafond = x.Garanties[0].Plafond
			case contrat.PlafondModifie:
				plafond = x.Nouveau
			}
			if plafond != final { // l'appel tardif rend l'état final, pas celui du moment
				faux++
			}
		}
	}
	fmt.Println("1 000 contrats, 5 événements chacun, traités avec retard par Sinistres :")
	fmt.Printf("  %-34s %10s %10s\n", "", "maigres", "riches")
	fmt.Printf("  %-34s %10d %10d\n", "octets transportés", maigre, riche)
	fmt.Printf("  %-34s %10d %10d\n", "appels à l'API Contrats", appels, 0)
	fmt.Printf("  %-34s %10d %10d\n", "plafonds faux dans la copie datée", faux, 0)
}

func publier() {
	const n = 1000
	fmt.Println("1 000 enregistrements, une panne sur cinquante au pire moment :")
	fmt.Printf("  %-26s %11s %7s %7s %8s %8s\n", "", "enregistrés", "publiés", "perdus", "fantômes", "doublons")
	for _, s := range []struct {
		nom string
		f   func(int) publication.Bilan
	}{
		{"enregistrer puis publier", publication.EnregistrerPuisPublier},
		{"publier puis enregistrer", publication.PublierPuisEnregistrer},
		{"boîte d'envoi (outbox)", publication.BoiteEnvoi},
	} {
		b := s.f(n)
		fmt.Printf("  %-26s %11d %7d %7d %8d %8d\n", s.nom, b.Enregistres, b.Publies, b.Perdus, b.Fantomes, b.Doublons)
	}
}
