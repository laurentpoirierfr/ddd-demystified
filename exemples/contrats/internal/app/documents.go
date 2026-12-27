package app

import (
	"context"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
)

// DocumentService établit les documents remis aux assurés, les scelle et
// les archive (chapitre V.13).
type DocumentService struct {
	uow        UnitOfWork
	maintenant func() time.Time
	contrats   *ContratService
	sceau      document.Sceau
	imprimer   func(document.Attestation) []byte
}

// NewDocumentService assemble le service. imprimer rend les octets du
// document (le PDF) ; sceau signe au nom de la compagnie.
func NewDocumentService(uow UnitOfWork, maintenant func() time.Time, contrats *ContratService,
	sceau document.Sceau, imprimer func(document.Attestation) []byte) *DocumentService {
	return &DocumentService{uow: uow, maintenant: maintenant, contrats: contrats, sceau: sceau, imprimer: imprimer}
}

// Attester établit l'attestation du contrat pour le jour donné, l'imprime,
// la scelle, et l'archive dans la transaction qui inscrit le geste au
// journal d'audit, avec son empreinte. Le contrat se lit avec les droits
// de l'acteur : n'obtient une attestation que celui qui peut lire le
// contrat.
func (s *DocumentService) Attester(ctx context.Context, n contrat.Numero, jour time.Time) (document.Archive, error) {
	c, err := s.contrats.Lire(ctx, n)
	if err != nil {
		return document.Archive{}, err
	}
	m := s.maintenant()
	a, err := document.Etablir(c, jour, m)
	if err != nil {
		return document.Archive{}, err
	}
	contenu := s.imprimer(a)
	arch := document.Archiver("attestation", string(n), contenu, s.sceau.Sceller(document.Empreinte(contenu), m), m)
	err = s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		if _, err := r.Archives.Deposer(ctx, arch); err != nil {
			return err
		}
		quoi := fmt.Sprintf("attestation du %s, sha256 %s, sceau %s", a.Jour.Format(time.DateOnly), arch.Empreinte, arch.Signature.Kid)
		return s.contrats.inscrire(ctx, r, "attester", n, quoi, 0)
	})
	return arch, err
}

// Retrouver rend un document archivé, par son empreinte.
func (s *DocumentService) Retrouver(ctx context.Context, empreinte string) (document.Archive, error) {
	var a document.Archive
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		a, err = r.Archives.Lire(ctx, empreinte)
		return err
	})
	return a, err
}

// DuContrat rend les documents remis pour un contrat, du plus ancien au
// plus récent.
func (s *DocumentService) DuContrat(ctx context.Context, n contrat.Numero) ([]document.Archive, error) {
	var out []document.Archive
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		out, err = r.Archives.DeLObjet(ctx, string(n))
		return err
	})
	return out, err
}
