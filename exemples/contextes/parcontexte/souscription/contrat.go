// Package souscription : pour elle, le contrat est un devis accepté.
package souscription

// Contrat est le devis accepté, au moment de la signature.
type Contrat struct {
	Numero        string
	Souscripteur  string
	Risque        Risque
	Devis         string
	Tarif         int64
	Intermediaire string
}

// Risque est le bien décrit par le prospect.
type Risque struct {
	Adresse string
	Bien    string
	Surface int
	Score   int
}
