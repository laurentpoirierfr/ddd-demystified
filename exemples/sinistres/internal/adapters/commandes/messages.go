package commandes

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
)

// Les attributs CloudEvents, en mode binaire : en en-têtes NATS, le corps ne
// portant que data. Le binding NATS de CloudEvents préfixe les en-têtes par
// « ce- » (le binding Kafka, par « ce_ ») et porte datacontenttype dans
// ce-datacontenttype.
const (
	HeaderSpecVersion     = "ce-specversion"
	HeaderID              = "ce-id"
	HeaderType            = "ce-type"
	HeaderSource          = "ce-source"
	HeaderSubject         = "ce-subject"
	HeaderTime            = "ce-time"
	HeaderDataContentType = "ce-datacontenttype"
	Source                = "assurance/sinistres"
)

// ErrIgnore : une réponse d'un type que Sinistres ne connaît pas.
var ErrIgnore = errors.New("message ignoré")

// Le contenu des commandes, tel que le lit Indemnisation : son langage
// publié. Les montants sont en centimes.
type (
	reglerV1 struct {
		Demande  string `json:"demande"`
		Sinistre string `json:"sinistre"`
		Contrat  string `json:"contrat"`
		Montant  int64  `json:"montant_centimes"`
		IBAN     string `json:"iban"`
	}
	annulerV1 struct {
		Demande  string `json:"demande"`
		Sinistre string `json:"sinistre"`
	}
	recouvrerV1 struct {
		Demande  string `json:"demande"`
		Sinistre string `json:"sinistre"`
		Montant  int64  `json:"montant_centimes"`
		Motif    string `json:"motif"`
	}
	// La réponse d'Indemnisation, la même forme pour les trois cas.
	reponseV1 struct {
		Demande string    `json:"demande"`
		Le      time.Time `json:"le,omitzero"`
		Motif   string    `json:"motif,omitempty"`
	}
)

// Sujet rend le sujet NATS d'une commande : indemnisation.regler…
func Sujet(c sinistre.Commande) string { return "indemnisation." + c.Nom() }

// Encode fait d'une commande un message.
func Encode(c sinistre.Commande, id string, now time.Time) (string, *message.Message, error) {
	var data any
	switch c := c.(type) {
	case sinistre.ReglerIndemnite:
		data = reglerV1{c.DemandeID, c.Sinistre, c.Contrat, c.Montant.EnCentimes(), c.IBAN.Code()}
	case sinistre.AnnulerReglement:
		data = annulerV1{c.DemandeID, c.Sinistre}
	case sinistre.RecouvrerIndemnite:
		data = recouvrerV1{c.DemandeID, c.Sinistre, c.Montant.EnCentimes(), c.Motif}
	default:
		return "", nil, fmt.Errorf("commande inconnue %T", c)
	}
	b, err := json.Marshal(data)
	if err != nil {
		return "", nil, err
	}
	msg := message.NewMessage(id, b)
	for k, v := range map[string]string{
		HeaderSpecVersion: "1.0", HeaderID: id, HeaderType: Sujet(c) + ".v1", HeaderSource: Source,
		HeaderSubject: c.Demande(), HeaderTime: now.UTC().Format(time.RFC3339Nano), HeaderDataContentType: "application/json",
	} {
		msg.Metadata.Set(k, v)
	}
	return Sujet(c), msg, nil
}

// Decode traduit une réponse d'Indemnisation. Un type inconnu renvoie
// ErrIgnore ; un corps illisible, une erreur.
func Decode(msg *message.Message) (sinistre.Reponse, error) {
	t := msg.Metadata.Get(HeaderType)
	var r reponseV1
	switch t {
	case "sinistres.reglement-effectue.v1", "sinistres.reglement-rejete.v1", "sinistres.reglement-annule.v1":
	default:
		return nil, fmt.Errorf("%w : type %q", ErrIgnore, t)
	}
	if err := json.Unmarshal(msg.Payload, &r); err != nil {
		return nil, fmt.Errorf("%s : %w", t, err)
	}
	if r.Demande == "" {
		return nil, fmt.Errorf("%s : demande manquante", t)
	}
	switch t {
	case "sinistres.reglement-effectue.v1":
		return sinistre.ReglementEffectue{DemandeID: r.Demande, Le: r.Le}, nil
	case "sinistres.reglement-rejete.v1":
		return sinistre.ReglementRejete{DemandeID: r.Demande, Motif: r.Motif}, nil
	default:
		return sinistre.ReglementAnnule{DemandeID: r.Demande}, nil
	}
}
