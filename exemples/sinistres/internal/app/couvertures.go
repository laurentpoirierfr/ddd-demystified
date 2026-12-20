package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

// ConsommateurCouvertures est le nom du consommateur des événements de
// Contrats, dans la boîte de réception.
const ConsommateurCouvertures = "couvertures"

// CouvertureService tient les couvertures à jour, et répond aux questions
// des gestionnaires de sinistres sans interroger Contrats.
type CouvertureService struct {
	uow        UnitOfWork
	politiques []Politique
}

// Politique réagit à un fait reçu de Contrats, dans la transaction qui
// l'applique à la couverture : « quand un contrat est clos, revoir ses
// sinistres ».
type Politique func(ctx context.Context, r Repositories, f couverture.Fait) error

// NewCouvertureService assemble le service, et les politiques à appliquer
// après chaque fait.
func NewCouvertureService(uow UnitOfWork, politiques ...Politique) *CouvertureService {
	return &CouvertureService{uow: uow, politiques: politiques}
}

// Handle applique un fait reçu de Contrats. messageID identifie le message :
// un message livré deux fois n'est appliqué qu'une fois, dans la même
// transaction que la couverture (boîte de réception). Un fait sur un
// contrat encore inconnu (arrivé avant sa souscription) est une erreur : le
// message sera relivré plus tard.
func (s *CouvertureService) Handle(ctx context.Context, messageID string, f couverture.Fait) (bool, error) {
	applique := false
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		premier, err := r.Inbox.MarkProcessed(ctx, ConsommateurCouvertures, messageID)
		if err != nil || !premier {
			return err
		}
		applique = true
		if o, ok := f.(couverture.ContratOuvert); ok {
			err := r.Couvertures.Creer(ctx, couverture.Ouvrir(o))
			if errors.Is(err, ErrDejaExistant) {
				applique = false // republié sous un autre identifiant : déjà connu
				return nil
			}
			return err
		}
		c, err := r.Couvertures.Lire(ctx, f.Contrat())
		if err != nil {
			return err
		}
		if err := c.Appliquer(f); err != nil {
			return err
		}
		if err := r.Couvertures.Enregistrer(ctx, c); err != nil {
			return err
		}
		for _, p := range s.politiques {
			if err := p(ctx, r, f); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("fait %T sur %s : %w", f, f.Contrat(), err)
	}
	return applique, nil
}

// Lire rend la couverture d'un contrat.
func (s *CouvertureService) Lire(ctx context.Context, contrat string) (*couverture.Couverture, error) {
	var c *couverture.Couverture
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		c, err = r.Couvertures.Lire(ctx, contrat)
		return err
	})
	return c, err
}

// Verifier dit si le contrat couvre un dommage de cette nature, survenu ce
// jour-là.
func (s *CouvertureService) Verifier(ctx context.Context, contrat string, n couverture.Nature, jour time.Time) (couverture.Garantie, error) {
	c, err := s.Lire(ctx, contrat)
	if err != nil {
		return couverture.Garantie{}, err
	}
	return c.Couvre(n, jour)
}
