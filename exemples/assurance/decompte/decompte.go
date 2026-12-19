// Package decompte calcule le décompte d'une indemnité de dommages, étape par
// étape, comme le gestionnaire le présente à l'assuré.
package decompte

import "fmt"

// Centimes est un montant en centimes d'euro.
type Centimes int64

func (c Centimes) String() string {
	signe := ""
	if c < 0 {
		signe, c = "-", -c
	}
	return fmt.Sprintf("%s%d,%02d €", signe, c/100, c%100)
}

// Bien est un bien endommagé, tel que l'expert l'a chiffré.
type Bien struct {
	Libelle     string
	Mobilier    bool     // mobilier (contenu) ou immobilier (bâtiment)
	ValeurANeuf Centimes // prix de remplacement à neuf
	VetustePct  int64    // vétusté retenue par l'expert, en %
}

// Garantie reprend les conditions particulières utiles au décompte.
type Garantie struct {
	Franchise       Centimes
	Plafond         Centimes
	CapitalMobilier Centimes // capital déclaré à la souscription
	ValeurMobilier  Centimes // valeur réelle constatée par l'expert
	ReglePropAppliq bool     // la règle proportionnelle n'est pas écartée
}

// Ligne est une étape du décompte.
type Ligne struct {
	Libelle string
	Montant Centimes
}

// Calcule renvoie les étapes du décompte et l'indemnité.
func Calcule(biens []Bien, g Garantie) ([]Ligne, Centimes) {
	var lignes []Ligne
	var mobilier, immobilier Centimes
	for _, b := range biens {
		vet := b.ValeurANeuf * Centimes(b.VetustePct) / 100
		usage := b.ValeurANeuf - vet
		lignes = append(lignes, Ligne{b.Libelle + ", valeur à neuf", b.ValeurANeuf})
		if vet > 0 {
			lignes = append(lignes, Ligne{fmt.Sprintf("  vétusté %d %%", b.VetustePct), -vet})
		}
		if b.Mobilier {
			mobilier += usage
		} else {
			immobilier += usage
		}
	}
	lignes = append(lignes, Ligne{"Mobilier, valeur d'usage", mobilier})
	if g.ReglePropAppliq && g.CapitalMobilier < g.ValeurMobilier {
		reduit := mobilier * g.CapitalMobilier / g.ValeurMobilier
		lignes = append(lignes, Ligne{
			fmt.Sprintf("  règle proportionnelle %v / %v", g.CapitalMobilier, g.ValeurMobilier),
			reduit - mobilier})
		mobilier = reduit
	}
	lignes = append(lignes, Ligne{"Immobilier, valeur d'usage", immobilier})
	total := mobilier + immobilier
	lignes = append(lignes, Ligne{"Dommages indemnisables", total})
	apres := total - g.Franchise
	if apres < 0 {
		apres = 0
	}
	lignes = append(lignes, Ligne{"  franchise", apres - total})
	if apres > g.Plafond {
		lignes = append(lignes, Ligne{"  plafond", g.Plafond - apres})
		apres = g.Plafond
	}
	lignes = append(lignes, Ligne{"Indemnité", apres})
	return lignes, apres
}
