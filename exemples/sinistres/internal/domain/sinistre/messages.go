package sinistre

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Commande est une demande adressée au contexte Indemnisation. Elle a un
// destinataire, et attend une réponse : c'est de la messagerie, pas un fait
// publié pour qui veut.
type Commande interface {
	Demande() string
	Nom() string
}

// ReglerIndemnite demande de virer l'indemnité sur le compte de l'assuré.
// Renvoyée avec le même identifiant, elle ne doit pas payer deux fois.
type ReglerIndemnite struct {
	DemandeID string
	Sinistre  string
	Contrat   string
	Montant   valeur.Montant
	IBAN      valeur.IBAN
}

// AnnulerReglement demande d'annuler un règlement qui n'est pas encore
// parti.
type AnnulerReglement struct {
	DemandeID string
	Sinistre  string
}

// RecouvrerIndemnite demande d'engager le recours contre l'assuré pour une
// indemnité payée à tort.
type RecouvrerIndemnite struct {
	DemandeID string
	Sinistre  string
	Montant   valeur.Montant
	Motif     string
}

func (c ReglerIndemnite) Demande() string    { return c.DemandeID }
func (c AnnulerReglement) Demande() string   { return c.DemandeID }
func (c RecouvrerIndemnite) Demande() string { return c.DemandeID }
func (ReglerIndemnite) Nom() string          { return "regler" }
func (AnnulerReglement) Nom() string         { return "annuler" }
func (RecouvrerIndemnite) Nom() string       { return "recouvrer" }

// Reponse est ce qu'Indemnisation répond à une commande.
type Reponse interface {
	Demande() string
}

// ReglementEffectue : le virement est parti.
type ReglementEffectue struct {
	DemandeID string
	Le        time.Time
}

// ReglementRejete : la banque a refusé le virement (compte clos, IBAN
// inconnu).
type ReglementRejete struct {
	DemandeID string
	Motif     string
}

// ReglementAnnule : le règlement a été annulé avant le virement.
type ReglementAnnule struct {
	DemandeID string
}

func (r ReglementEffectue) Demande() string { return r.DemandeID }
func (r ReglementRejete) Demande() string   { return r.DemandeID }
func (r ReglementAnnule) Demande() string   { return r.DemandeID }

// TypeEcheance dit ce qu'une échéance surveille.
type TypeEcheance string

const (
	// RelanceExpert : relancer l'expert dont le rapport se fait attendre.
	RelanceExpert TypeEcheance = "relance_expert"
	// EscaladeExpertise : confier le dossier à un gestionnaire senior.
	EscaladeExpertise TypeEcheance = "escalade_expertise"
	// RelanceReglement : renvoyer une demande de règlement restée sans réponse.
	RelanceReglement TypeEcheance = "relance_reglement"
)

// Echeance est un rendez-vous : à la date Le, le sinistre est réveillé pour
// vérifier que ce qui devait arriver est arrivé. Ref précise l'objet
// surveillé (la demande de règlement).
type Echeance struct {
	Sinistre string
	Type     TypeEcheance
	Le       time.Time
	Ref      string
}
