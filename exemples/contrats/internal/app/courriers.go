package app

import (
	"context"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// ConsommateurCourriers est le nom du consommateur, dans la boîte de
// réception : deux consommateurs différents traitent chacun le même message.
const ConsommateurCourriers = "courriers"

// CourrierService réagit aux événements des contrats en écrivant à
// l'assuré. Il est idempotent : un événement livré deux fois ne produit
// qu'un courrier.
type CourrierService struct {
	uow        UnitOfWork
	maintenant func() time.Time
	nouvelID   func() string
}

// NewCourrierService assemble le service.
func NewCourrierService(uow UnitOfWork, maintenant func() time.Time, nouvelID func() string) *CourrierService {
	return &CourrierService{uow: uow, maintenant: maintenant, nouvelID: nouvelID}
}

// Handle traite un événement reçu. messageID identifie le message (et non
// l'événement) : c'est lui que la messagerie peut livrer deux fois. Le
// courriel du destinataire est relu dans le contrat, sauf à la
// souscription, où l'événement le porte.
func (s *CourrierService) Handle(ctx context.Context, messageID string, e contrat.Evenement) (bool, error) {
	cree := false
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		premier, err := r.Inbox.MarkProcessed(ctx, ConsommateurCourriers, messageID)
		if err != nil || !premier {
			return err // déjà traité : rien à faire, et le message sera acquitté
		}
		if _, ok := e.(contrat.AvenantRetroactif); ok {
			return nil // le fait de l'avenant, publié avec lui, a déjà son courrier
		}
		var dest string
		if cs, ok := e.(contrat.ContratSouscrit); ok {
			dest = cs.Assure.Courriel
		} else {
			c, err := r.Contrats.Lire(ctx, e.Concerne())
			if err != nil {
				return err
			}
			dest = c.Assure().Courriel
		}
		cree = true
		return r.Courriers.Creer(ctx, Courrier{
			ID: s.nouvelID(), Contrat: e.Concerne(), Sorte: e.Type(), Destinataire: dest, CreeLe: s.maintenant().UTC(),
		})
	})
	if err != nil {
		return false, fmt.Errorf("courrier pour %s : %w", messageID, err)
	}
	return cree, nil
}
