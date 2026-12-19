// Package comptabilite : pour la comptabilité, un contrat est un
// engagement qui produit des écritures.
package comptabilite

// Engagement est ce que la comptabilité connaît d'un contrat.
type Engagement struct {
	Contrat    string // le numéro, rien de plus
	Compte     string
	Prime      int64
	Commission int64
	Provision  int64
}
