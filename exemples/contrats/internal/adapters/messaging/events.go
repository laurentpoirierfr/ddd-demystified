// Package messaging relie l'application à la messagerie avec Watermill :
//
//   - events.go : le format des messages (CloudEvents, mode binaire) ;
//   - outbox.go : l'outbox, écrite dans la transaction des données ;
//   - forwarder.go : le relais de l'outbox vers NATS JetStream ;
//   - nats.go : la connexion et la topologie JetStream.
package messaging

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Source identifie le producteur des événements (ce-source).
const Source = "assurance/contrats"

// Topic renvoie le sujet NATS (topic Watermill) d'un type d'événement :
// contrat.plafond-modifie.v1 est publié sur contrats.plafond-modifie. La
// version est dans le type (ce-type), pas dans le sujet : une v2 peut
// coexister avec la v1 sur le même sujet pendant une migration.
func Topic(eventType string) string {
	nom := strings.TrimPrefix(eventType, "contrat.")
	if i := strings.LastIndex(nom, ".v"); i >= 0 {
		nom = nom[:i]
	}
	return "contrats." + nom
}

// Topics liste les sujets de tous les événements publiés.
var Topics = func() []string {
	var ts []string
	for _, e := range []contrat.Evenement{contrat.ContratSouscrit{}, contrat.GarantieAjoutee{}, contrat.GarantieRetiree{},
		contrat.PlafondModifie{}, contrat.BienChange{}, contrat.ContratResilie{}} {
		ts = append(ts, Topic(e.Type()))
	}
	return ts
}()

// Les attributs CloudEvents, en mode binaire : dans les métadonnées du
// message (les en-têtes NATS), le corps ne portant que les données.
const (
	HeaderSpecVersion = "ce-specversion"
	HeaderID          = "ce-id"
	HeaderType        = "ce-type"
	HeaderSource      = "ce-source"
	HeaderSubject     = "ce-subject"
	HeaderTime        = "ce-time"
	HeaderContentType = "content-type"
)

// Les données publiées sont un contrat public, distinct des types du
// domaine : le domaine peut évoluer sans casser les consommateurs. Les
// montants sont en centimes, les dates au format ISO.

type franchiseV1 struct {
	FixeCentimes int64 `json:"fixe_centimes,omitempty"`
	Pourcent     int64 `json:"pourcent,omitempty"`
	MinCentimes  int64 `json:"min_centimes,omitempty"`
	MaxCentimes  int64 `json:"max_centimes,omitempty"`
}

type garantieV1 struct {
	Nature          string      `json:"nature"`
	Franchise       franchiseV1 `json:"franchise"`
	PlafondCentimes int64       `json:"plafond_centimes"`
}

type bienV1 struct {
	Adresse        string `json:"adresse"`
	ValeurCentimes int64  `json:"valeur_centimes"`
}

type assureV1 struct {
	Nom      string `json:"nom"`
	Courriel string `json:"courriel"`
}

type contratSouscritV1 struct {
	Contrat   string       `json:"contrat"`
	Assure    assureV1     `json:"assure"`
	Bien      bienV1       `json:"bien"`
	Effet     string       `json:"effet"`
	Garanties []garantieV1 `json:"garanties"`
	Le        time.Time    `json:"le"`
}

type garantieAjouteeV1 struct {
	Contrat  string     `json:"contrat"`
	Garantie garantieV1 `json:"garantie"`
	Le       time.Time  `json:"le"`
}

type garantieRetireeV1 struct {
	Contrat string    `json:"contrat"`
	Nature  string    `json:"nature"`
	Le      time.Time `json:"le"`
}

type plafondModifieV1 struct {
	Contrat         string    `json:"contrat"`
	Nature          string    `json:"nature"`
	AncienCentimes  int64     `json:"ancien_centimes"`
	NouveauCentimes int64     `json:"nouveau_centimes"`
	Le              time.Time `json:"le"`
}

type bienChangeV1 struct {
	Contrat string    `json:"contrat"`
	Ancien  bienV1    `json:"ancien"`
	Nouveau bienV1    `json:"nouveau"`
	Le      time.Time `json:"le"`
}

type contratResilieV1 struct {
	Contrat string    `json:"contrat"`
	Fin     string    `json:"fin"`
	Motif   string    `json:"motif,omitempty"`
	Le      time.Time `json:"le"`
}

const formatJour = "2006-01-02"

func versGarantie(g contrat.Garantie) garantieV1 {
	fixe, pc, mn, mx := g.Franchise.Parametres()
	return garantieV1{Nature: string(g.Nature), PlafondCentimes: g.Plafond.EnCentimes(), Franchise: franchiseV1{
		FixeCentimes: fixe.EnCentimes(), Pourcent: pc, MinCentimes: mn.EnCentimes(), MaxCentimes: mx.EnCentimes()}}
}

func versBien(b contrat.Bien) bienV1 {
	return bienV1{Adresse: b.Adresse, ValeurCentimes: b.Valeur.EnCentimes()}
}

// Encode transforme un événement en message Watermill, et renvoie son sujet.
// id identifie le message : il devient ce-id, et l'en-tête Nats-Msg-Id qui
// permet à JetStream d'éliminer les doublons.
func Encode(e contrat.Evenement, id string, now time.Time) (string, *message.Message, error) {
	var data any
	switch ev := e.(type) {
	case contrat.ContratSouscrit:
		gs := make([]garantieV1, len(ev.Garanties))
		for i, g := range ev.Garanties {
			gs[i] = versGarantie(g)
		}
		data = contratSouscritV1{Contrat: string(ev.Contrat), Assure: assureV1(ev.Assure), Bien: versBien(ev.Bien),
			Effet: ev.Effet.Format(formatJour), Garanties: gs, Le: ev.Le}
	case contrat.GarantieAjoutee:
		data = garantieAjouteeV1{Contrat: string(ev.Contrat), Garantie: versGarantie(ev.Garantie), Le: ev.Le}
	case contrat.GarantieRetiree:
		data = garantieRetireeV1{Contrat: string(ev.Contrat), Nature: string(ev.Nature), Le: ev.Le}
	case contrat.PlafondModifie:
		data = plafondModifieV1{Contrat: string(ev.Contrat), Nature: string(ev.Nature),
			AncienCentimes: ev.Ancien.EnCentimes(), NouveauCentimes: ev.Nouveau.EnCentimes(), Le: ev.Le}
	case contrat.BienChange:
		data = bienChangeV1{Contrat: string(ev.Contrat), Ancien: versBien(ev.Ancien), Nouveau: versBien(ev.Nouveau), Le: ev.Le}
	case contrat.ContratResilie:
		data = contratResilieV1{Contrat: string(ev.Contrat), Fin: ev.Fin.Format(formatJour), Motif: ev.Motif, Le: ev.Le}
	default:
		return "", nil, fmt.Errorf("événement inconnu %T", e)
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return "", nil, err
	}
	msg := message.NewMessage(id, payload)
	msg.Metadata.Set(HeaderSpecVersion, "1.0")
	msg.Metadata.Set(HeaderID, id)
	msg.Metadata.Set(HeaderType, e.Type())
	msg.Metadata.Set(HeaderSource, Source)
	msg.Metadata.Set(HeaderSubject, string(e.Concerne()))
	msg.Metadata.Set(HeaderTime, now.UTC().Format(time.RFC3339Nano))
	msg.Metadata.Set(HeaderContentType, "application/json")
	return Topic(e.Type()), msg, nil
}

// lecteur décode les données publiques, et garde la première erreur.
type lecteur struct{ err error }

func (l *lecteur) montant(c int64) valeur.Montant {
	m, err := valeur.Centimes(c)
	if l.err == nil {
		l.err = err
	}
	return m
}

func (l *lecteur) jour(s string) time.Time {
	t, err := time.Parse(formatJour, s)
	if l.err == nil {
		l.err = err
	}
	return t
}

func (l *lecteur) garantie(g garantieV1) contrat.Garantie {
	var f valeur.Franchise
	if g.Franchise.Pourcent == 0 {
		f = valeur.FranchiseFixe(l.montant(g.Franchise.FixeCentimes))
	} else {
		var err error
		f, err = valeur.FranchiseProportionnelle(g.Franchise.Pourcent, l.montant(g.Franchise.MinCentimes), l.montant(g.Franchise.MaxCentimes))
		if l.err == nil {
			l.err = err
		}
	}
	return contrat.Garantie{Nature: contrat.Nature(g.Nature), Franchise: f, Plafond: l.montant(g.PlafondCentimes)}
}

func (l *lecteur) bien(b bienV1) contrat.Bien {
	return contrat.Bien{Adresse: b.Adresse, Valeur: l.montant(b.ValeurCentimes)}
}

// Decode reconstruit l'événement d'un message reçu. Un type inconnu est une
// erreur : le consommateur ne sait pas le traiter.
func Decode(msg *message.Message) (contrat.Evenement, error) {
	t := msg.Metadata.Get(HeaderType)
	lire := func(d any) error {
		if err := json.Unmarshal(msg.Payload, d); err != nil {
			return fmt.Errorf("décoder %s : %w", t, err)
		}
		return nil
	}
	var (
		l lecteur
		e contrat.Evenement
	)
	switch t {
	case contrat.ContratSouscrit{}.Type():
		var d contratSouscritV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		gs := make([]contrat.Garantie, len(d.Garanties))
		for i, g := range d.Garanties {
			gs[i] = l.garantie(g)
		}
		e = contrat.ContratSouscrit{Contrat: contrat.Numero(d.Contrat), Assure: contrat.Assure(d.Assure),
			Bien: l.bien(d.Bien), Effet: l.jour(d.Effet), Garanties: gs, Le: d.Le}
	case contrat.GarantieAjoutee{}.Type():
		var d garantieAjouteeV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.GarantieAjoutee{Contrat: contrat.Numero(d.Contrat), Garantie: l.garantie(d.Garantie), Le: d.Le}
	case contrat.GarantieRetiree{}.Type():
		var d garantieRetireeV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.GarantieRetiree{Contrat: contrat.Numero(d.Contrat), Nature: contrat.Nature(d.Nature), Le: d.Le}
	case contrat.PlafondModifie{}.Type():
		var d plafondModifieV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.PlafondModifie{Contrat: contrat.Numero(d.Contrat), Nature: contrat.Nature(d.Nature),
			Ancien: l.montant(d.AncienCentimes), Nouveau: l.montant(d.NouveauCentimes), Le: d.Le}
	case contrat.BienChange{}.Type():
		var d bienChangeV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.BienChange{Contrat: contrat.Numero(d.Contrat), Ancien: l.bien(d.Ancien), Nouveau: l.bien(d.Nouveau), Le: d.Le}
	case contrat.ContratResilie{}.Type():
		var d contratResilieV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.ContratResilie{Contrat: contrat.Numero(d.Contrat), Fin: l.jour(d.Fin), Motif: d.Motif, Le: d.Le}
	default:
		return nil, fmt.Errorf("type d'événement inconnu %q", t)
	}
	if l.err != nil {
		return nil, fmt.Errorf("décoder %s : %w", t, l.err)
	}
	if _, err := contrat.LireNumero(string(e.Concerne())); err != nil {
		return nil, fmt.Errorf("décoder %s : %w", t, err)
	}
	return e, nil
}
