package encaissement

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// LigneReleve est une ligne du relevé quotidien du prestataire : un
// prélèvement passé ou rejeté, traduit dans les mots de l'encaissement.
type LigneReleve struct {
	ID          string // l'identifiant de la ligne chez le prestataire
	Prelevement string // notre identifiant, qu'il nous rend
	Montant     valeur.Montant
	Paye        bool
	Motif       Motif
	Le          time.Time
}

// Issue dit ce que le rapprochement a fait d'une ligne.
type Issue string

const (
	// Rapprochee : la ligne correspond au prélèvement en cours, et l'appel
	// en tient compte.
	Rapprochee Issue = "rapprochée"
	// DejaAppliquee : la même ligne, reçue une seconde fois.
	DejaAppliquee Issue = "déjà appliquée"
	// Inconnue : aucun prélèvement de ce nom ; à examiner.
	Inconnue Issue = "inconnue"
	// EcartDeMontant : le montant n'est pas celui de l'appel ; rien n'est
	// appliqué, à examiner.
	EcartDeMontant Issue = "écart de montant"
	// Perimee : la ligne porte sur un prélèvement remplacé.
	Perimee Issue = "périmée"
)

// Rapprocher confronte une ligne du relevé à l'appel dont elle porte le
// prélèvement (nil s'il n'y en a pas), et l'applique si elle correspond.
func Rapprocher(a *Appel, l LigneReleve, maintenant time.Time) Issue {
	switch {
	case a == nil:
		return Inconnue
	case l.Montant != a.Montant:
		return EcartDeMontant
	case !a.Constater(Resultat{Prelevement: l.Prelevement, Paye: l.Paye, Motif: l.Motif}, maintenant):
		return Perimee
	}
	return Rapprochee
}
