package postgres

import (
	"context"
	"errors"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
)

// Coffre scelle les données personnelles avant de les écrire en base, et
// les ouvre à la lecture (chapitre VII.5) : coffre.Coffre.
type Coffre interface {
	Sceller(ctx context.Context, sujet, clair string) (string, error)
	OuvrirValeur(ctx context.Context, sujet, v string) (string, error)
}

// donnees applique le coffre aux champs personnels des documents : le
// courriel et l'adresse d'une couverture, l'IBAN d'un dossier, tous sous la
// clé du contrat. Sans coffre, elles restent en clair.
type donnees struct{ coffre Coffre }

func (d donnees) sceller(ctx context.Context, contrat string, v *string) error {
	if d.coffre == nil {
		return nil
	}
	var err error
	*v, err = d.coffre.Sceller(ctx, contrat, *v)
	return err
}

// ouvrir rend la valeur en clair ; vide si sa clé a été oubliée : la donnée
// est effacée, le reste du document se lit toujours.
func (d donnees) ouvrir(ctx context.Context, contrat string, v *string) error {
	if !coffre.Scelle(*v) {
		return nil
	}
	if d.coffre == nil {
		return errors.New("donnée scellée, et pas de coffre pour l'ouvrir")
	}
	clair, err := d.coffre.OuvrirValeur(ctx, contrat, *v)
	if errors.Is(err, coffre.ErrOubliee) {
		clair, err = "", nil
	}
	*v = clair
	return err
}
