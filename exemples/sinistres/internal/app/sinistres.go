package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/acces"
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
	uow       UnitOfWork
	now       func() time.Time
	autoriser bool
}

// NewSinistreService assemble le service ; now donne l'heure (une horloge
// fixe en test).
func NewSinistreService(uow UnitOfWork, now func() time.Time) *SinistreService {
	return &SinistreService{uow: uow, now: now}
}

// ExigerAutorisation soumet chaque geste à la politique d'accès du domaine
// (paquet acces, chapitre VII.3) : l'acteur vient du contexte de la
// requête. Sans elle, le service fait confiance à l'appelant, comme aux
// parties V et VI.
func (s *SinistreService) ExigerAutorisation() *SinistreService {
	s.autoriser = true
	return s
}

// controler applique une règle d'accès aux faits du dossier, si
// l'autorisation est exigée. Un dossier qui ne regarde pas l'acteur est dit
// introuvable, avec le message d'un dossier qui n'existe pas.
//
// Un refus porte l'entrée du journal d'audit qui le consigne (voir
// consigner) : geste, objet et quoi la décrivent.
func (s *SinistreService) controler(ctx context.Context, geste, objet, quoi string,
	regle func(acces.Acteur, acces.Dossier) error, d acces.Dossier, introuvable string) error {
	if !s.autoriser {
		return nil
	}
	err := regle(acces.Du(ctx), d)
	if err == nil {
		return nil
	}
	e := s.entree(ctx, geste, objet, quoi)
	if errors.Is(err, acces.ErrInvisible) {
		e.Decision = audit.Introuvable
		return &refusConsigne{e, fmt.Errorf("%s : %w", introuvable, ErrIntrouvable)}
	}
	e.Decision = audit.Refuse
	var r acces.Refus
	if errors.As(err, &r) {
		e.Motif = r.Motif
	}
	return &refusConsigne{e, err}
}

// entree prépare l'entrée du journal d'audit d'un geste de l'acteur.
func (s *SinistreService) entree(ctx context.Context, geste, objet, quoi string) audit.Entree {
	a := acces.Du(ctx)
	roles := make([]string, len(a.Roles))
	for i, r := range a.Roles {
		roles[i] = string(r)
	}
	return audit.Entree{Le: s.now(), ActeurID: a.ID, Acteur: a.Identifiant, Roles: roles,
		Geste: geste, Objet: objet, Quoi: quoi}
}

// inscrire consigne un geste permis, dans sa transaction.
func (s *SinistreService) inscrire(ctx context.Context, r Repositories, geste, objet, quoi string, version int) error {
	if r.Audit == nil {
		return nil
	}
	e := s.entree(ctx, geste, objet, quoi)
	e.Decision, e.Version = audit.Permis, version
	return r.Audit.Inscrire(ctx, e)
}

// refusConsigne : un geste refusé, à consigner au journal une fois sa
// transaction annulée.
type refusConsigne struct {
	entree audit.Entree
	err    error
}

func (r *refusConsigne) Error() string { return r.err.Error() }
func (r *refusConsigne) Unwrap() error { return r.err }

// consigner inscrit au journal, dans une transaction à elle, le refus que
// porte err ; err est rendue telle quelle. Si le journal ne peut pas
// l'inscrire, l'erreur le dit : un refus non consigné ne passe pas en
// silence.
func (s *SinistreService) consigner(ctx context.Context, err error) error {
	var r *refusConsigne
	if !errors.As(err, &r) {
		return err
	}
	if e := s.uow.Do(ctx, func(ctx context.Context, rs Repositories) error {
		if rs.Audit == nil {
			return nil
		}
		return rs.Audit.Inscrire(ctx, r.entree)
	}); e != nil {
		return fmt.Errorf("consigner le refus : %w", e)
	}
	return err
}

// faits rassemble ce que le domaine sait du dossier pour décider : le
// titulaire de son contrat (la couverture), et l'expert missionné.
func faits(ctx context.Context, r Repositories, sin *sinistre.Sinistre) (acces.Dossier, error) {
	c, err := r.Couvertures.Lire(ctx, sin.Contrat())
	if err != nil {
		return acces.Dossier{}, err
	}
	return acces.Dossier{Titulaire: c.Courriel(), Expert: sin.Expert()}, nil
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
	return s.declarer(ctx, d, iban, nil)
}

// ErrCleReutilisee : la clé d'idempotence a déjà servi, pour une autre
// déclaration.
var ErrCleReutilisee = errors.New("clé d'idempotence déjà utilisée pour une autre déclaration")

// errCleRetenue : une déclaration concurrente a retenu la clé entre-temps.
var errCleRetenue = errors.New("clé retenue entre-temps")

// DeclarerUneFois déclare comme Declarer, sous la clé d'idempotence fournie
// par le client. Rejouée avec la même clé et la même déclaration, elle rend
// le dossier ouvert la première fois, sans en ouvrir un autre, et rejouee
// vaut vrai ; avec la même clé et une autre déclaration, ErrCleReutilisee.
func (s *SinistreService) DeclarerUneFois(ctx context.Context, cle string, d NouvelleDeclaration) (sin *sinistre.Sinistre, rejouee bool, err error) {
	iban, err := valeur.LireIBAN(d.IBAN)
	if err != nil {
		return nil, false, err
	}
	e := empreinte(d, iban)
	if sin, err := s.dejaDeclare(ctx, cle, e); !errors.Is(err, ErrIntrouvable) {
		return sin, err == nil, err
	}
	sin, err = s.declarer(ctx, d, iban, func(ctx context.Context, r Repositories, sin *sinistre.Sinistre) error {
		ok, err := r.Idempotence.Retenir(ctx, cle, e, sin.Numero(), s.now())
		if err == nil && !ok {
			return errCleRetenue // tout est annulé, le dossier aussi
		}
		return err
	})
	if errors.Is(err, errCleRetenue) {
		sin, err := s.dejaDeclare(ctx, cle, e)
		return sin, err == nil, err
	}
	return sin, false, err
}

// dejaDeclare rend le dossier ouvert sous la clé ; ErrIntrouvable si la clé
// n'a pas servi.
func (s *SinistreService) dejaDeclare(ctx context.Context, cle, e string) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		retenue, numero, err := r.Idempotence.Retrouver(ctx, cle)
		if err != nil {
			return err
		}
		if retenue != e {
			return ErrCleReutilisee
		}
		if sin, err = r.Sinistres.Lire(ctx, numero); err != nil {
			return err
		}
		return s.voir(ctx, r, sin)
	})
	return sin, s.consigner(ctx, err)
}

// voir : l'acteur peut-il voir ce dossier ?
func (s *SinistreService) voir(ctx context.Context, r Repositories, sin *sinistre.Sinistre) error {
	if !s.autoriser {
		return nil
	}
	d, err := faits(ctx, r, sin)
	if err != nil {
		return err
	}
	return s.controler(ctx, "lire-sinistre", sin.Numero(), "", acces.Voir, d, "sinistre "+sin.Numero())
}

// empreinte résume la déclaration : deux déclarations de même empreinte
// sont la même demande.
func empreinte(d NouvelleDeclaration, iban valeur.IBAN) string {
	h := sha256.Sum256(fmt.Appendf(nil, "%s\x00%s\x00%s\x00%s\x00%s",
		d.Contrat, d.Nature, d.Survenu.Format(time.DateOnly), d.Description, iban.Code()))
	return hex.EncodeToString(h[:])
}

// declarer ouvre le dossier ; aussi, si elle n'est pas nulle, est appelée
// dans la même transaction, après la création.
func (s *SinistreService) declarer(ctx context.Context, d NouvelleDeclaration, iban valeur.IBAN,
	aussi func(context.Context, Repositories, *sinistre.Sinistre) error) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		c, err := r.Couvertures.Lire(ctx, d.Contrat)
		if err != nil {
			return fmt.Errorf("contrat %s : %w", d.Contrat, err)
		}
		quoi := fmt.Sprintf("%s du %s sur %s", d.Nature, d.Survenu.Format(time.DateOnly), d.Contrat)
		if err := s.controler(ctx, "declarer-sinistre", d.Contrat, quoi, acces.Declarer, acces.Dossier{Titulaire: c.Courriel()},
			fmt.Sprintf("contrat %s : couverture %s", d.Contrat, d.Contrat)); err != nil {
			return err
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
		if err := s.inscrire(ctx, r, "declarer-sinistre", sin.Numero(),
			fmt.Sprintf("%s du %s sur %s, IBAN %s", d.Nature, d.Survenu.Format(time.DateOnly), d.Contrat, iban.Masque()),
			1); err != nil {
			return err
		}
		if aussi != nil {
			if err := aussi(ctx, r, sin); err != nil {
				return err
			}
		}
		return emporter(ctx, r, sin)
	})
	return sin, s.consigner(ctx, err)
}

// Expertiser enregistre le rapport de l'expert.
func (s *SinistreService) Expertiser(ctx context.Context, numero string, dommages valeur.Montant) (*sinistre.Sinistre, error) {
	return s.modifier(ctx, numero, "expertiser-sinistre", "dommages "+dommages.String(), acces.Expertiser, func(sin *sinistre.Sinistre) error {
		return sin.EnregistrerExpertise(dommages, s.now())
	})
}

// Missionner confie l'expertise du dossier à un expert.
func (s *SinistreService) Missionner(ctx context.Context, numero, expert string) (*sinistre.Sinistre, error) {
	return s.modifier(ctx, numero, "missionner-expert", "expert "+expert, acces.Missionner, func(sin *sinistre.Sinistre) error {
		return sin.Missionner(expert, s.now())
	})
}

// RectifierCoordonnees reprend le règlement avec un nouvel IBAN.
func (s *SinistreService) RectifierCoordonnees(ctx context.Context, numero, iban string) (*sinistre.Sinistre, error) {
	i, err := valeur.LireIBAN(iban)
	if err != nil {
		return nil, err
	}
	return s.modifier(ctx, numero, "rectifier-coordonnees", "IBAN "+i.Masque(), acces.Rectifier, func(sin *sinistre.Sinistre) error {
		return sin.RectifierCoordonnees(i, s.now())
	})
}

// Lire rend un sinistre.
func (s *SinistreService) Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		if sin, err = r.Sinistres.Lire(ctx, numero); err != nil {
			return err
		}
		return s.voir(ctx, r, sin)
	})
	return sin, s.consigner(ctx, err)
}

// DuContrat rend les sinistres d'un contrat, par numéro.
func (s *SinistreService) DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error) {
	var out []*sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		if s.autoriser {
			c, err := r.Couvertures.Lire(ctx, contrat)
			if err != nil {
				return err
			}
			if err := s.controler(ctx, "lister-sinistres", contrat, "", acces.Voir, acces.Dossier{Titulaire: c.Courriel()}, "couverture "+contrat); err != nil {
				return err
			}
		}
		var err error
		out, err = r.Sinistres.DuContrat(ctx, contrat)
		return err
	})
	return out, s.consigner(ctx, err)
}

// modifier charge le dossier, contrôle le geste (regle) sur les faits du
// dossier, puis applique la commande f, dans une seule transaction : la
// décision porte sur l'état même que la commande modifie.
func (s *SinistreService) modifier(ctx context.Context, numero, geste, quoi string, regle func(acces.Acteur, acces.Dossier) error,
	f func(*sinistre.Sinistre) error) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		if sin, err = r.Sinistres.Lire(ctx, numero); err != nil {
			return err
		}
		if s.autoriser {
			d, err := faits(ctx, r, sin)
			if err != nil {
				return err
			}
			if err := s.controler(ctx, geste, numero, quoi, regle, d, "sinistre "+numero); err != nil {
				return err
			}
		}
		if err := f(sin); err != nil {
			return err
		}
		if err := r.Sinistres.Enregistrer(ctx, sin); err != nil {
			return err
		}
		if err := s.inscrire(ctx, r, geste, numero, quoi, sin.Version()+1); err != nil {
			return err
		}
		return emporter(ctx, r, sin)
	})
	return sin, s.consigner(ctx, err)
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
