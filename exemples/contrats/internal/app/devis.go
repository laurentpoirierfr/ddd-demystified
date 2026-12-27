package app

import (
	"context"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

// GrilleHabitation est le nom de la grille de tarif de l'assurance
// habitation.
const GrilleHabitation = "habitation"

// DevisService porte les cas d'usage de la tarification (chapitre V.9) :
// établir un devis, l'expliquer après coup, corriger une grille.
type DevisService struct {
	uow        UnitOfWork
	maintenant func() time.Time
	nouvelID   func() string
	autoriser  bool
}

// NewDevisService assemble le service.
func NewDevisService(uow UnitOfWork, maintenant func() time.Time, nouvelID func() string) *DevisService {
	return &DevisService{uow: uow, maintenant: maintenant, nouvelID: nouvelID}
}

// ExigerAutorisation réserve la lecture et la correction des grilles aux
// gestionnaires.
// Établir et lire un devis restent ouverts à l'anonyme.
func (s *DevisService) ExigerAutorisation() *DevisService {
	s.autoriser = true
	return s
}

// Etablir calcule et enregistre le devis d'un risque, pour une date d'effet.
func (s *DevisService) Etablir(ctx context.Context, r tarif.Risque, effet time.Time) (tarif.Devis, error) {
	var d tarif.Devis
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		grilles, err := rs.Tarifs.ListerGrilles(ctx, GrilleHabitation)
		if err != nil {
			return err
		}
		if d, err = tarif.Etablir(s.nouvelID(), r, effet, grilles, s.maintenant()); err != nil {
			return err
		}
		return rs.Tarifs.CreerDevis(ctx, d)
	})
	return d, err
}

// Lire rend un devis ; ErrIntrouvable s'il n'existe pas.
func (s *DevisService) Lire(ctx context.Context, id string) (tarif.Devis, error) {
	var d tarif.Devis
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		var err error
		d, err = rs.Tarifs.LireDevis(ctx, id)
		return err
	})
	return d, err
}

// Expliquer refait le calcul d'un devis avec la grille qui l'a calculé, et
// dit ce que donnerait la grille d'aujourd'hui.
func (s *DevisService) Expliquer(ctx context.Context, id string) (tarif.Explication, error) {
	var e tarif.Explication
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		d, err := rs.Tarifs.LireDevis(ctx, id)
		if err != nil {
			return err
		}
		g, err := rs.Tarifs.LireGrille(ctx, d.GrilleID)
		if err != nil {
			return err
		}
		grilles, err := rs.Tarifs.ListerGrilles(ctx, GrilleHabitation)
		if err != nil {
			return err
		}
		e, err = tarif.Expliquer(d, g, grilles, s.maintenant())
		return err
	})
	return e, err
}

// Amorcer publie les grilles de référence si aucune grille n'est publiée :
// au premier démarrage du service. Rend le nombre de grilles publiées.
func (s *DevisService) Amorcer(ctx context.Context, reference []tarif.Grille) (int, error) {
	n := 0
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		publiees, err := rs.Tarifs.ListerGrilles(ctx, GrilleHabitation)
		if err != nil || len(publiees) > 0 {
			return err
		}
		for _, g := range reference {
			if _, err := rs.Tarifs.PublierGrille(ctx, g); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// Grilles rend toutes les versions publiées de la grille habitation : une
// information commerciale, réservée aux gestionnaires.
func (s *DevisService) Grilles(ctx context.Context) ([]tarif.Grille, error) {
	if s.autoriser {
		if err := acces.Gerer(acces.Du(ctx)); err != nil {
			return nil, err
		}
	}
	var gs []tarif.Grille
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		var err error
		gs, err = rs.Tarifs.ListerGrilles(ctx, GrilleHabitation)
		return err
	})
	return gs, err
}

// Corriger publie la version suivante de la grille qui s'applique depuis le
// jour depuis. Les devis déjà établis gardent leur version.
func (s *DevisService) Corriger(ctx context.Context, depuis time.Time, p tarif.Parametres, motif string) (tarif.Grille, error) {
	if s.autoriser {
		if err := acces.Gerer(acces.Du(ctx)); err != nil {
			return tarif.Grille{}, err
		}
	}
	var g tarif.Grille
	err := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		publiees, err := rs.Tarifs.ListerGrilles(ctx, GrilleHabitation)
		if err != nil {
			return err
		}
		if g, err = tarif.Corriger(publiees, depuis, p, motif, s.maintenant()); err != nil {
			return err
		}
		if g.Nom == "" {
			g.Nom = GrilleHabitation
		}
		if g.ID, err = rs.Tarifs.PublierGrille(ctx, g); err != nil {
			return fmt.Errorf("publier %s : %w", g.Ref(), err)
		}
		return nil
	})
	return g, err
}
