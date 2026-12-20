package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// ConsommateurReglements est le nom du consommateur des réponses
// d'Indemnisation, dans la boîte de réception.
const ConsommateurReglements = "reglements"

// SinistreService conduit la saga d'indemnisation : chaque étape charge le
// sinistre, lui applique la commande, la réponse ou l'échéance, puis
// enregistre dans la même transaction le sinistre, les commandes pour
// Indemnisation (outbox) et les nouvelles échéances. Rien n'est envoyé
// directement : une panne au milieu ne laisse jamais un sinistre et ses
// messages en désaccord.
type SinistreService struct {
	uow UnitOfWork
	now func() time.Time
}

// NewSinistreService assemble le service ; now donne l'heure (une horloge
// fixe en test).
func NewSinistreService(uow UnitOfWork, now func() time.Time) *SinistreService {
	return &SinistreService{uow: uow, now: now}
}

// NouvelleDeclaration est ce que l'assuré saisit.
type NouvelleDeclaration struct {
	Contrat     string
	Nature      couverture.Nature
	Survenu     time.Time
	Description string
	IBAN        string
}

// Declarer ouvre un dossier, couvert ou refusé selon la couverture locale
// du contrat. Un IBAN invalide est refusé avant tout (valeur.ErrIBANInvalide).
func (s *SinistreService) Declarer(ctx context.Context, d NouvelleDeclaration) (*sinistre.Sinistre, error) {
	iban, err := valeur.LireIBAN(d.IBAN)
	if err != nil {
		return nil, err
	}
	var sin *sinistre.Sinistre
	err = s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		c, err := r.Couvertures.Lire(ctx, d.Contrat)
		if err != nil {
			return fmt.Errorf("contrat %s : %w", d.Contrat, err)
		}
		numero, err := r.Sinistres.Prochain(ctx)
		if err != nil {
			return err
		}
		sin, err = sinistre.Declarer(sinistre.Declaration{Numero: numero, Contrat: d.Contrat, Nature: d.Nature,
			Survenu: d.Survenu, Description: d.Description, IBAN: iban}, c, s.now())
		if err != nil {
			return err
		}
		if err := r.Sinistres.Creer(ctx, sin); err != nil {
			return err
		}
		return emporter(ctx, r, sin)
	})
	return sin, err
}

// Expertiser enregistre le rapport de l'expert.
func (s *SinistreService) Expertiser(ctx context.Context, numero string, dommages valeur.Montant) (*sinistre.Sinistre, error) {
	return s.modifier(ctx, numero, func(sin *sinistre.Sinistre) error {
		return sin.EnregistrerExpertise(dommages, s.now())
	})
}

// RectifierCoordonnees reprend le règlement avec un nouvel IBAN.
func (s *SinistreService) RectifierCoordonnees(ctx context.Context, numero, iban string) (*sinistre.Sinistre, error) {
	i, err := valeur.LireIBAN(iban)
	if err != nil {
		return nil, err
	}
	return s.modifier(ctx, numero, func(sin *sinistre.Sinistre) error {
		return sin.RectifierCoordonnees(i, s.now())
	})
}

// Lire rend un sinistre.
func (s *SinistreService) Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		sin, err = r.Sinistres.Lire(ctx, numero)
		return err
	})
	return sin, err
}

// DuContrat rend les sinistres d'un contrat, par numéro.
func (s *SinistreService) DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error) {
	var out []*sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		out, err = r.Sinistres.DuContrat(ctx, contrat)
		return err
	})
	return out, err
}

func (s *SinistreService) modifier(ctx context.Context, numero string, f func(*sinistre.Sinistre) error) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		if sin, err = r.Sinistres.Lire(ctx, numero); err != nil {
			return err
		}
		if err := f(sin); err != nil {
			return err
		}
		if err := r.Sinistres.Enregistrer(ctx, sin); err != nil {
			return err
		}
		return emporter(ctx, r, sin)
	})
	return sin, err
}

// emporter écrit les effets du sinistre dans la transaction : les commandes
// dans l'outbox, les échéances dans l'échéancier, les événements dans le
// journal.
func emporter(ctx context.Context, r Repositories, sin *sinistre.Sinistre) error {
	commandes, echeances, evenements := sin.Effets()
	if len(evenements) > 0 {
		if err := r.Journal.Publier(ctx, evenements...); err != nil {
			return err
		}
	}
	if len(commandes) > 0 {
		if err := r.Outbox.Add(ctx, commandes...); err != nil {
			return err
		}
	}
	if len(echeances) > 0 {
		return r.Echeances.Planifier(ctx, echeances...)
	}
	return nil
}

// HandleReponse applique une réponse d'Indemnisation. messageID identifie le
// message : un message livré deux fois n'est appliqué qu'une fois. Renvoie
// vrai si la réponse a fait avancer le dossier (faux pour un doublon ou une
// réponse périmée).
func (s *SinistreService) HandleReponse(ctx context.Context, messageID string, rep sinistre.Reponse) (bool, error) {
	numero, _, ok := strings.Cut(rep.Demande(), "/")
	if !ok {
		return false, fmt.Errorf("demande %q : numéro de sinistre attendu", rep.Demande())
	}
	applique := false
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		premier, err := r.Inbox.MarkProcessed(ctx, ConsommateurReglements, messageID)
		if err != nil || !premier {
			return err
		}
		sin, err := r.Sinistres.Lire(ctx, numero)
		if err != nil {
			return err
		}
		if applique = sin.Recevoir(rep, s.now()); !applique {
			return nil
		}
		if err := r.Sinistres.Enregistrer(ctx, sin); err != nil {
			return err
		}
		return emporter(ctx, r, sin)
	})
	return applique, err
}

// PolitiqueResiliation est la politique « quand un contrat est clos,
// revoir ses sinistres » : à brancher sur le CouvertureService. Elle
// s'exécute dans la transaction qui applique la résiliation à la
// couverture.
func (s *SinistreService) PolitiqueResiliation() Politique {
	return func(ctx context.Context, r Repositories, f couverture.Fait) error {
		clos, ok := f.(couverture.ContratClos)
		if !ok {
			return nil
		}
		sinistres, err := r.Sinistres.DuContrat(ctx, clos.Numero)
		if err != nil {
			return err
		}
		for _, sin := range sinistres {
			if !sin.ContratClos(clos.Fin, s.now()) {
				continue
			}
			if err := r.Sinistres.Enregistrer(ctx, sin); err != nil {
				return err
			}
			if err := emporter(ctx, r, sin); err != nil {
				return err
			}
		}
		return nil
	}
}

// Echoir traite les échéances arrivées à terme, une par transaction, et
// renvoie combien il en a traité. Chaque échéance est réservée (verrou
// sans attente) : plusieurs workers peuvent tourner ensemble, chacune n'est
// traitée qu'une fois.
func (s *SinistreService) Echoir(ctx context.Context) (int, error) {
	n := 0
	for {
		fini := false
		err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			maintenant := s.now()
			e, err := r.Echeances.ProchaineDue(ctx, maintenant)
			if errors.Is(err, ErrIntrouvable) {
				fini = true
				return nil
			}
			if err != nil {
				return err
			}
			sin, err := r.Sinistres.Lire(ctx, e.Sinistre)
			if err != nil {
				return err
			}
			if sin.Echoir(e.Echeance, maintenant) {
				if err := r.Sinistres.Enregistrer(ctx, sin); err != nil {
					return err
				}
				if err := emporter(ctx, r, sin); err != nil {
					return err
				}
			}
			return r.Echeances.Traitee(ctx, e.ID, maintenant)
		})
		if errors.Is(err, ErrConflit) {
			// Un autre worker a modifié le même sinistre, pour une autre
			// échéance : la transaction est annulée, l'échéance reste à
			// traiter, on la reprend.
			continue
		}
		if err != nil || fini {
			return n, err
		}
		n++
	}
}
