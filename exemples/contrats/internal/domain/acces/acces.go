// Package acces dit qui peut faire quoi sur un contrat (chapitre VII.3) :
// l'assuré lit et résilie le sien ; le gestionnaire gère le portefeuille,
// dans la limite de sa délégation.
//
// Comme son homologue de Sinistres, il ne sait rien de HTTP ni des jetons :
// chaque contexte décide avec ses propres faits, dans ses propres mots.
package acces

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Role est une population, telle que Keycloak l'attribue.
type Role string

// Les rôles du realm assurance.
const (
	Assure       Role = "assure"
	Gestionnaire Role = "gestionnaire"
	Senior       Role = "gestionnaire-senior"
)

// Delegation est le plus haut plafond de garantie qu'un gestionnaire peut
// accorder seul. Au-delà, l'engagement de la compagnie demande un
// gestionnaire senior : c'est une règle métier, que la sécurité fait
// respecter.
var Delegation = valeur.Euros(150_000)

// Acteur est la personne qui appelle.
type Acteur struct {
	ID          string
	Identifiant string
	Courriel    string
	Roles       []Role
}

// Est dit si l'acteur a ce rôle.
func (a Acteur) Est(r Role) bool { return slices.Contains(a.Roles, r) }

// ErrRefuse : le geste n'est pas permis. ErrInvisible : le contrat ne
// regarde pas l'acteur ; il est dit introuvable.
var (
	ErrRefuse    = errors.New("geste refusé")
	ErrInvisible = errors.New("introuvable")
)

// Refus porte le motif d'un geste refusé ; errors.Is(err, ErrRefuse).
type Refus struct{ Motif string }

func (r Refus) Error() string        { return "geste refusé : " + r.Motif }
func (r Refus) Is(target error) bool { return target == ErrRefuse }

func (a Acteur) titulaire(courriel string) bool {
	return a.Est(Assure) && a.Courriel != "" && a.Courriel == courriel
}

// Voir : lire un contrat ; son titulaire, ou un gestionnaire.
func Voir(a Acteur, titulaire string) error {
	if a.titulaire(titulaire) || a.Est(Gestionnaire) {
		return nil
	}
	return ErrInvisible
}

// Gerer : souscrire, lister le portefeuille, changer une garantie ou le
// bien ; les gestionnaires.
func Gerer(a Acteur) error {
	if a.Est(Gestionnaire) {
		return nil
	}
	return Refus{"réservé aux gestionnaires"}
}

// Lister : un gestionnaire parcourt le portefeuille, avec le filtre qu'il
// demande ; un assuré, ses seuls contrats, quel que soit le filtre demandé
// (chapitre VII.7, pour le menu « Mes contrats »). Rend le courriel à
// filtrer.
func Lister(a Acteur, courriel string) (string, error) {
	if a.Est(Gestionnaire) {
		return courriel, nil
	}
	if a.Est(Assure) && a.Courriel != "" {
		return a.Courriel, nil
	}
	return "", Refus{"réservé aux gestionnaires, et aux assurés pour leurs contrats"}
}

// Resilier : le titulaire, ou un gestionnaire.
func Resilier(a Acteur, titulaire string) error {
	return Voir(a, titulaire)
}

// ModifierPlafond : un gestionnaire, dans sa délégation ; au-delà, un
// gestionnaire senior. Baisser un plafond ne demande pas de délégation.
func ModifierPlafond(a Acteur, ancien, nouveau valeur.Montant) error {
	if err := Gerer(a); err != nil {
		return err
	}
	if nouveau.EnCentimes() > Delegation.EnCentimes() && nouveau.EnCentimes() > ancien.EnCentimes() && !a.Est(Senior) {
		return Refus{fmt.Sprintf("un plafond de %s dépasse la délégation d'un gestionnaire (%s) : il faut un gestionnaire senior",
			nouveau, Delegation)}
	}
	return nil
}

type cle struct{}

// DansContexte attache l'acteur au contexte de la requête.
func DansContexte(ctx context.Context, a Acteur) context.Context {
	return context.WithValue(ctx, cle{}, a)
}

// Du rend l'acteur du contexte ; un acteur anonyme s'il n'y en a pas.
func Du(ctx context.Context) Acteur {
	a, _ := ctx.Value(cle{}).(Acteur)
	return a
}
