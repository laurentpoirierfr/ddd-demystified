package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/encaissement"
)

// EncaissementRepository range les échéanciers, les appels de cotisation,
// leurs prélèvements et les lignes de relevé déjà appliquées (chapitre
// V.12).
type EncaissementRepository interface {
	OuvrirEcheancier(ctx context.Context, e encaissement.Echeancier) error
	// Echeanciers rend au plus combien échéanciers, par numéro de contrat,
	// après le contrat apres : de quoi les parcourir par lots.
	Echeanciers(ctx context.Context, apres contrat.Numero, combien int) ([]encaissement.Echeancier, error)
	// CreerAppel écrit l'appel, et renvoie faux s'il existait déjà.
	CreerAppel(ctx context.Context, a *encaissement.Appel) (bool, error)
	// ProchainAPresenter réserve le plus ancien appel à présenter au plus
	// tard le jour donné, que n'a pas déjà réservé une autre transaction ;
	// ErrIntrouvable s'il n'y en a pas.
	ProchainAPresenter(ctx context.Context, jusqua time.Time) (*encaissement.Appel, error)
	LireAppel(ctx context.Context, ref string) (*encaissement.Appel, error)
	// Enregistrer écrit l'appel si la base contient encore la version lue ;
	// sinon ErrConflit.
	Enregistrer(ctx context.Context, a *encaissement.Appel) error
	// NoterPrelevement retient un prélèvement à envoyer au prestataire.
	NoterPrelevement(ctx context.Context, p encaissement.Prelevement) error
	// PrelevementsAEnvoyer rend les prélèvements notés et pas encore
	// acceptés par le prestataire.
	PrelevementsAEnvoyer(ctx context.Context) ([]encaissement.Prelevement, error)
	// PrelevementEnvoye note la référence que le prestataire lui a donnée.
	PrelevementEnvoye(ctx context.Context, id, chezLui string) error
	// AppelDuPrelevement rend l'appel d'un prélèvement ; ErrIntrouvable.
	AppelDuPrelevement(ctx context.Context, prelevement string) (*encaissement.Appel, error)
	// NoterLigne retient une ligne de relevé, et renvoie faux si elle
	// l'était déjà.
	NoterLigne(ctx context.Context, l encaissement.LigneReleve, issue encaissement.Issue) (bool, error)
	// ImpayesASuspendre rend les appels impayés dont la mise en demeure a
	// trente jours au jour donné.
	ImpayesASuspendre(ctx context.Context, jour time.Time) ([]*encaissement.Appel, error)
	// SansNouvelles rend les appels dont le prélèvement en cours a été
	// présenté avant l'instant donné, et dont aucun relevé n'a parlé.
	SansNouvelles(ctx context.Context, avant time.Time) ([]*encaissement.Appel, error)
}

// Prestataire est le prestataire de paiement, vu de l'encaissement : il
// prélève, et dit sous quelle référence. Il reconnaît un prélèvement déjà
// reçu à son identifiant.
type Prestataire interface {
	Prelever(ctx context.Context, p encaissement.Prelevement) (string, error)
}

// EncaissementService porte les traitements de l'encaissement. Ce sont des
// traitements par lots, lancés par l'horloge (chaque jour, chaque mois), et
// non par un événement : un appel est dû parce que la date arrive, pas
// parce que quelque chose s'est passé.
type EncaissementService struct {
	uow         UnitOfWork
	maintenant  func() time.Time
	prestataire Prestataire
	contrats    *ContratService
	// Lot : nombre d'échéanciers par transaction.
	Lot int
}

// NewEncaissementService assemble le service. contrats porte la
// suspension des contrats impayés.
func NewEncaissementService(uow UnitOfWork, maintenant func() time.Time, p Prestataire, contrats *ContratService) *EncaissementService {
	return &EncaissementService{uow: uow, maintenant: maintenant, prestataire: p, contrats: contrats, Lot: 100}
}

// Ouvrir enregistre l'échéancier d'un contrat.
func (s *EncaissementService) Ouvrir(ctx context.Context, e encaissement.Echeancier) error {
	e, err := encaissement.NouvelEcheancier(e)
	if err != nil {
		return err
	}
	return s.uow.Do(ctx, func(ctx context.Context, r Repositories) error { return r.Encaissement.OuvrirEcheancier(ctx, e) })
}

// Emission est le bilan d'une émission d'appels.
type Emission struct {
	Lots, Echeanciers, Crees, Existants int
}

// Emettre crée les appels des échéances dues jusqu'au jour donné, par lots
// d'échéanciers, une transaction par lot. Interrompue, elle se relance :
// un appel déjà créé n'est pas créé deux fois (clé contrat et échéance),
// et chaque lot validé le reste.
func (s *EncaissementService) Emettre(ctx context.Context, jusqua time.Time) (Emission, error) {
	var b Emission
	apres := contrat.Numero("")
	for {
		fini := false
		err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			lot, err := r.Encaissement.Echeanciers(ctx, apres, s.Lot)
			if err != nil || len(lot) == 0 {
				fini = true
				return err
			}
			for _, e := range lot {
				for _, ech := range e.Echeances(jusqua) {
					cree, err := r.Encaissement.CreerAppel(ctx, encaissement.NouvelAppel(e, ech))
					if err != nil {
						return err
					}
					if cree {
						b.Crees++
					} else {
						b.Existants++
					}
				}
			}
			b.Echeanciers += len(lot)
			apres = lot[len(lot)-1].Contrat
			return nil
		})
		if err != nil {
			return b, err
		}
		if fini {
			return b, nil
		}
		b.Lots++
	}
}

// Presentation est le bilan d'une présentation des appels au prélèvement.
type Presentation struct {
	Renvoyes, Presentes, Refuses int
}

// Presenter envoie au prestataire les prélèvements des appels dus au jour
// donné. Un appel est présenté en deux temps : une transaction note le
// prélèvement, puis il part chez le prestataire, hors transaction. Si
// l'envoi échoue, ou si sa réponse se perd, le prélèvement reste noté :
// le passage suivant le renvoie d'abord, avec le même identifiant, que le
// prestataire reconnaît.
func (s *EncaissementService) Presenter(ctx context.Context) (Presentation, error) {
	var b Presentation
	var enAttente []encaissement.Prelevement
	if err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		enAttente, err = r.Encaissement.PrelevementsAEnvoyer(ctx)
		return err
	}); err != nil {
		return b, err
	}
	for _, p := range enAttente {
		if err := s.envoyer(ctx, p); err != nil {
			return b, err
		}
		b.Renvoyes++
	}
	for {
		var p encaissement.Prelevement
		fini := false
		err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			a, err := r.Encaissement.ProchainAPresenter(ctx, s.maintenant())
			if errors.Is(err, ErrIntrouvable) {
				fini = true
				return nil
			}
			if err != nil {
				return err
			}
			if p, err = a.Presenter(s.maintenant()); err != nil {
				return err
			}
			if err := r.Encaissement.Enregistrer(ctx, a); err != nil {
				return err
			}
			return r.Encaissement.NoterPrelevement(ctx, p)
		})
		if err != nil || fini {
			return b, err
		}
		if err := s.envoyer(ctx, p); err != nil {
			return b, err
		}
		b.Presentes++
	}
}

func (s *EncaissementService) envoyer(ctx context.Context, p encaissement.Prelevement) error {
	chezLui, err := s.prestataire.Prelever(ctx, p)
	if err != nil {
		return fmt.Errorf("prélèvement %s : %w", p.ID, err)
	}
	return s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		return r.Encaissement.PrelevementEnvoye(ctx, p.ID, chezLui)
	})
}

// Rapprochement est le bilan d'un relevé : le nombre de lignes par issue.
type Rapprochement map[encaissement.Issue]int

// Rapprocher applique le relevé du prestataire, une ligne par transaction.
// Une ligne déjà appliquée (relevé reçu deux fois) ne compte qu'une fois ;
// une ligne inconnue ou dont le montant diffère est retenue, pour qu'on
// l'examine, et n'est pas appliquée.
func (s *EncaissementService) Rapprocher(ctx context.Context, releve []encaissement.LigneReleve) (Rapprochement, error) {
	b := Rapprochement{}
	for _, l := range releve {
		err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			a, err := r.Encaissement.AppelDuPrelevement(ctx, l.Prelevement)
			if errors.Is(err, ErrIntrouvable) {
				a, err = nil, nil
			}
			if err != nil {
				return err
			}
			issue := encaissement.Rapprocher(a, l, s.maintenant())
			neuve, err := r.Encaissement.NoterLigne(ctx, l, issue)
			if err != nil {
				return err
			}
			if !neuve {
				b[encaissement.DejaAppliquee]++
				// Rien n'a été appliqué : la transaction est annulée.
				return errLigneConnue
			}
			b[issue]++
			if issue == encaissement.Rapprochee {
				return r.Encaissement.Enregistrer(ctx, a)
			}
			return nil
		})
		if err != nil && !errors.Is(err, errLigneConnue) {
			return b, fmt.Errorf("ligne %s : %w", l.ID, err)
		}
	}
	return b, nil
}

var errLigneConnue = errors.New("ligne de relevé déjà appliquée")

// SansNouvelles rend les appels présentés depuis plus de jours jours sans
// qu'aucun relevé en ait parlé : le rapprochement cherche aussi ce qui
// manque, pas seulement ce qui arrive.
func (s *EncaissementService) SansNouvelles(ctx context.Context, jours int) ([]*encaissement.Appel, error) {
	var out []*encaissement.Appel
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		out, err = r.Encaissement.SansNouvelles(ctx, s.maintenant().AddDate(0, 0, -jours))
		return err
	})
	return out, err
}

// Suspendre suspend la garantie des contrats dont un appel est impayé
// depuis trente jours, et renvoie combien. Le contrat et l'appel sont deux
// agrégats : le contrat d'abord, puis l'appel. Interrompu entre les deux,
// le passage suivant retrouve le contrat déjà suspendu, et termine.
func (s *EncaissementService) Suspendre(ctx context.Context) (int, error) {
	var impayes []*encaissement.Appel
	if err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		impayes, err = r.Encaissement.ImpayesASuspendre(ctx, s.maintenant())
		return err
	}); err != nil {
		return 0, err
	}
	n := 0
	for _, a := range impayes {
		motif := fmt.Sprintf("cotisation %s impayée (%s), mise en demeure du %s", a.Ref, a.Motif, a.MiseEnDemeure.Format("02/01/2006"))
		_, err := s.contrats.Modifier(ctx, a.Contrat, nil, Suspendre(s.maintenant(), motif))
		if err != nil && !errors.Is(err, contrat.ErrDejaSuspendu) {
			return n, fmt.Errorf("suspendre %s : %w", a.Contrat, err)
		}
		if err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
			lu, err := r.Encaissement.LireAppel(ctx, a.Ref)
			if err != nil {
				return err
			}
			if err := lu.Suspendre(s.maintenant()); err != nil {
				return err
			}
			return r.Encaissement.Enregistrer(ctx, lu)
		}); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
