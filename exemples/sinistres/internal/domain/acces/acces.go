// Package acces dit qui peut faire quoi sur un dossier de sinistre
// (chapitre VII.3). Les rôles ne suffisent pas : l'assuré agit sur les
// dossiers de son contrat, l'expert sur ceux qu'on lui a confiés. Ces faits
// sont ceux du domaine, et la décision est prise ici, avec eux.
//
// Le paquet ne sait rien de HTTP ni des jetons : il reçoit un Acteur déjà
// authentifié (par le sidecar, chapitre VII.2) et les faits du dossier.
package acces

import (
	"context"
	"errors"
	"slices"
)

// Role est une population, telle que Keycloak l'attribue.
type Role string

// Les rôles du realm assurance.
const (
	Assure       Role = "assure"
	Gestionnaire Role = "gestionnaire"
	Expert       Role = "expert"
)

// Acteur est la personne qui appelle.
type Acteur struct {
	ID          string // l'identifiant stable chez le fournisseur d'identité (sub)
	Identifiant string // martin, roussel : le nom par lequel on la missionne
	Courriel    string // vérifié par le fournisseur d'identité
	Roles       []Role
}

// Anonyme : personne ne s'est authentifié.
func (a Acteur) Anonyme() bool { return a.ID == "" }

// Est dit si l'acteur a ce rôle.
func (a Acteur) Est(r Role) bool { return slices.Contains(a.Roles, r) }

// Dossier rassemble les faits du domaine dont dépend une décision.
type Dossier struct {
	Titulaire string // le courriel du titulaire du contrat (la couverture)
	Expert    string // l'identifiant de l'expert missionné ; vide s'il n'y en a pas
}

// ErrRefuse : le geste n'est pas permis à cet acteur. ErrInvisible : le
// dossier ou le contrat ne le regarde pas ; le dire refusé révélerait qu'il
// existe, il est donc dit introuvable.
var (
	ErrRefuse    = errors.New("geste refusé")
	ErrInvisible = errors.New("introuvable")
)

// Refus porte le motif d'un geste refusé ; errors.Is(err, ErrRefuse).
type Refus struct{ Motif string }

func (r Refus) Error() string        { return "geste refusé : " + r.Motif }
func (r Refus) Is(target error) bool { return target == ErrRefuse }

func (a Acteur) titulaire(d Dossier) bool {
	return a.Est(Assure) && a.Courriel != "" && a.Courriel == d.Titulaire
}

func (a Acteur) missionne(d Dossier) bool {
	return a.Est(Expert) && d.Expert != "" && a.Identifiant == d.Expert
}

// Voir : lire un dossier, ou la liste des dossiers d'un contrat. Le
// titulaire, l'expert missionné, un gestionnaire.
func Voir(a Acteur, d Dossier) error {
	if a.titulaire(d) || a.missionne(d) || a.Est(Gestionnaire) {
		return nil
	}
	return ErrInvisible
}

// Declarer : sur son propre contrat, ou par un gestionnaire. Qui voit déjà
// un dossier du contrat (l'expert missionné) sait qu'il existe : il est
// refusé, avec le motif.
func Declarer(a Acteur, d Dossier) error {
	if a.titulaire(d) || a.Est(Gestionnaire) {
		return nil
	}
	if Voir(a, d) == nil {
		return Refus{"seuls le titulaire et un gestionnaire déclarent un sinistre"}
	}
	return ErrInvisible
}

// Missionner : confier l'expertise d'un dossier ; le gestionnaire seul.
func Missionner(a Acteur, d Dossier) error {
	if err := Voir(a, d); err != nil {
		return err
	}
	if !a.Est(Gestionnaire) {
		return Refus{"seul un gestionnaire missionne un expert"}
	}
	return nil
}

// Expertiser : l'expert missionné sur ce dossier, et lui seul ; jamais sur
// un dossier dont il est lui-même le titulaire.
func Expertiser(a Acteur, d Dossier) error {
	if err := Voir(a, d); err != nil {
		return err
	}
	switch {
	case a.titulaire(d):
		return Refus{"l'assuré n'expertise pas son propre dossier"}
	case !a.Est(Expert):
		return Refus{"seul un expert chiffre les dommages"}
	case d.Expert == "":
		return Refus{"aucun expert n'est missionné sur ce dossier"}
	case !a.missionne(d):
		return Refus{"ce dossier est confié à un autre expert"}
	}
	return nil
}

// Rectifier : changer l'IBAN où verser l'indemnité ; le titulaire seul.
func Rectifier(a Acteur, d Dossier) error {
	if err := Voir(a, d); err != nil {
		return err
	}
	if !a.titulaire(d) {
		return Refus{"seul le titulaire du contrat change l'IBAN de l'indemnité"}
	}
	return nil
}

// Piloter : le tableau de bord et les délais d'expertise, la lecture des
// couvertures ; les gestionnaires (et les services, au chapitre VII.6).
func Piloter(a Acteur) error {
	if a.Est(Gestionnaire) {
		return nil
	}
	return Refus{"réservé aux gestionnaires"}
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
