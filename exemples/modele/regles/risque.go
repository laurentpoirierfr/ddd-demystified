// Package regles rassemble les règles métier de la souscription : la
// tarification, l'éligibilité, et une politique réactive. Ce sont des
// fonctions pures : un risque en entrée, une décision en sortie, sans base,
// sans réseau, sans horloge.
package regles

import "github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"

// Risque est ce que le prospect déclare : un objet-valeur.
type Risque struct {
	Nom                 string
	Maison              bool // sinon un appartement
	Surface             int  // en m²
	Zone                int  // 1, 2 ou 3 : zone tarifaire de la commune
	Inondable           bool
	SinistresTroisAns   int
	ResidencePrincipale bool
	Serrure3Points      bool
	Options             []contrat.Nature // vol, bris de glace
}

func (r Risque) veut(n contrat.Nature) bool {
	for _, o := range r.Options {
		if o == n {
			return true
		}
	}
	return false
}
