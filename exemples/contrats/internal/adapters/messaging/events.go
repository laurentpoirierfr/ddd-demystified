// Package messaging relie l'application à la messagerie avec Watermill :
//
//   - events.go : le format des messages (CloudEvents, mode binaire) ;
//   - outbox.go : l'outbox, écrite dans la transaction des données ;
//   - forwarder.go : le relais de l'outbox vers Redpanda ;
//   - redpanda.go : le journal des événements (topic contrats) et ses
//     consommateurs.
package messaging

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Source identifie le producteur des événements (ce_source).
const Source = "assurance/contrats"

// TopicContrats est le journal des événements du contexte : tous les
// événements de tous les contrats, dans un seul topic. La clé de partition
// est le numéro du contrat (ce_subject) : les événements d'un contrat sont
// dans une même partition, donc dans l'ordre où ils se sont produits. Un
// topic par type d'événement perdrait cet ordre : Kafka ne l'assure qu'à
// l'intérieur d'une partition.
const TopicContrats = "contrats"

// Topic renvoie le topic d'un type d'événement : le journal des contrats,
// quel que soit le type. La version est dans le type (ce_type) : une v2 peut
// coexister avec la v1 pendant une migration.
func Topic(string) string { return TopicContrats }

// Topics liste les topics des événements publiés.
var Topics = []string{TopicContrats}

// Les attributs CloudEvents, en mode binaire : les attributs de contexte
// dans les métadonnées du message (les en-têtes Kafka), le corps ne portant
// que data. Le binding Kafka de CloudEvents préfixe les en-têtes par ce_
// (ce- est celui du binding HTTP) ; datacontenttype passe par content-type.
const (
	HeaderSpecVersion = "ce_specversion"
	HeaderID          = "ce_id"
	HeaderType        = "ce_type"
	HeaderSource      = "ce_source"
	HeaderSubject     = "ce_subject"
	HeaderTime        = "ce_time"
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

// garantieV2 : la v1 et la vétusté (chapitre VIII.7). Le champ embarqué
// garde les noms JSON de la v1 au même niveau.
type garantieV2 struct {
	garantieV1
	VetustePourcent int64 `json:"vetuste_pourcent"`
}

type bienV1 struct {
	Adresse        string `json:"adresse"`
	ValeurCentimes int64  `json:"valeur_centimes"`
}

type assureV1 struct {
	Nom      string `json:"nom"`
	Courriel string `json:"courriel"`
}

// Les v2 de contrat.souscrit et contrat.garantie-ajoutee : la forme de la
// v1, avec des garanties v2. Les v1 se lisent encore, dans ces structures
// (la vétusté reste à zéro) : le journal en contient, et un consommateur
// qui le relit depuis le début doit pouvoir les lire.
type contratSouscritV2 struct {
	Contrat   string       `json:"contrat"`
	Assure    assureV1     `json:"assure"`
	Bien      bienV1       `json:"bien"`
	Effet     string       `json:"effet"`
	Garanties []garantieV2 `json:"garanties"`
	Le        time.Time    `json:"le"`
}

type garantieAjouteeV2 struct {
	Contrat  string     `json:"contrat"`
	Garantie garantieV2 `json:"garantie"`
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

// Les événements des avenants datés (chapitre V.8). La suspension et sa
// levée portent leur date d'effet. contrat.avenant-retroactif dit ce qui
// s'applique désormais depuis la date d'effet, version par version : un
// lecteur peut refaire son passé sans rien demander à Contrats.
type contratSuspenduV1 struct {
	Contrat string    `json:"contrat"`
	Effet   string    `json:"effet"`
	Motif   string    `json:"motif,omitempty"`
	Le      time.Time `json:"le"`
}

type contratRemisEnVigueurV1 struct {
	Contrat string    `json:"contrat"`
	Effet   string    `json:"effet"`
	Le      time.Time `json:"le"`
}

type versionV1 struct {
	Du        string       `json:"du"`
	Au        string       `json:"au,omitempty"` // absent : sans fin
	Garanties []garantieV2 `json:"garanties"`
	Suspendu  bool         `json:"suspendu"`
}

type avenantRetroactifV1 struct {
	Contrat  string      `json:"contrat"`
	Effet    string      `json:"effet"`
	Quoi     string      `json:"quoi"`
	Versions []versionV1 `json:"versions"`
	Le       time.Time   `json:"le"`
}

const formatJour = "2006-01-02"

func versGarantie(g contrat.Garantie) garantieV2 {
	fixe, pc, mn, mx := g.Franchise.Parametres()
	return garantieV2{garantieV1: garantieV1{Nature: string(g.Nature), PlafondCentimes: g.Plafond.EnCentimes(), Franchise: franchiseV1{
		FixeCentimes: fixe.EnCentimes(), Pourcent: pc, MinCentimes: mn.EnCentimes(), MaxCentimes: mx.EnCentimes()}},
		VetustePourcent: g.Vetuste}
}

func versBien(b contrat.Bien) bienV1 {
	return bienV1{Adresse: b.Adresse, ValeurCentimes: b.Valeur.EnCentimes()}
}

// Encode transforme un événement en message Watermill, et renvoie son sujet.
// id identifie le message : il devient ce_id, que les consommateurs gardent
// dans leur boîte de réception pour écarter les doublons.
func Encode(e contrat.Evenement, id string, now time.Time) (string, *message.Message, error) {
	var data any
	switch ev := e.(type) {
	case contrat.ContratSouscrit:
		gs := make([]garantieV2, len(ev.Garanties))
		for i, g := range ev.Garanties {
			gs[i] = versGarantie(g)
		}
		data = contratSouscritV2{Contrat: string(ev.Contrat), Assure: assureV1(ev.Assure), Bien: versBien(ev.Bien),
			Effet: ev.Effet.Format(formatJour), Garanties: gs, Le: ev.Le}
	case contrat.GarantieAjoutee:
		data = garantieAjouteeV2{Contrat: string(ev.Contrat), Garantie: versGarantie(ev.Garantie), Le: ev.Le}
	case contrat.GarantieRetiree:
		data = garantieRetireeV1{Contrat: string(ev.Contrat), Nature: string(ev.Nature), Le: ev.Le}
	case contrat.PlafondModifie:
		data = plafondModifieV1{Contrat: string(ev.Contrat), Nature: string(ev.Nature),
			AncienCentimes: ev.Ancien.EnCentimes(), NouveauCentimes: ev.Nouveau.EnCentimes(), Le: ev.Le}
	case contrat.BienChange:
		data = bienChangeV1{Contrat: string(ev.Contrat), Ancien: versBien(ev.Ancien), Nouveau: versBien(ev.Nouveau), Le: ev.Le}
	case contrat.ContratResilie:
		data = contratResilieV1{Contrat: string(ev.Contrat), Fin: ev.Fin.Format(formatJour), Motif: ev.Motif, Le: ev.Le}
	case contrat.ContratSuspendu:
		data = contratSuspenduV1{Contrat: string(ev.Contrat), Effet: ev.Effet.Format(formatJour), Motif: ev.Motif, Le: ev.Le}
	case contrat.ContratRemisEnVigueur:
		data = contratRemisEnVigueurV1{Contrat: string(ev.Contrat), Effet: ev.Effet.Format(formatJour), Le: ev.Le}
	case contrat.AvenantRetroactif:
		vs := make([]versionV1, len(ev.Versions))
		for i, v := range ev.Versions {
			gs := make([]garantieV2, len(v.Garanties))
			for k, g := range v.Garanties {
				gs[k] = versGarantie(g)
			}
			vs[i] = versionV1{Du: v.Du.Format(formatJour), Garanties: gs, Suspendu: v.Suspendu}
			if !v.Au.IsZero() {
				vs[i].Au = v.Au.Format(formatJour)
			}
		}
		data = avenantRetroactifV1{Contrat: string(ev.Contrat), Effet: ev.Effet.Format(formatJour), Quoi: ev.Quoi, Versions: vs, Le: ev.Le}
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

// garantie lit une garantie v2 ; une garantie v1 est une v2 sans vétusté.
func (l *lecteur) garantie(g garantieV2) contrat.Garantie {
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
	return contrat.Garantie{Nature: contrat.Nature(g.Nature), Franchise: f, Plafond: l.montant(g.PlafondCentimes),
		Vetuste: g.VetustePourcent}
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
	// Les v1 se lisent dans les structures v2 : leurs champs sont les mêmes,
	// la vétusté en moins, qui reste à zéro.
	switch t {
	case "contrat.souscrit.v1", contrat.ContratSouscrit{}.Type():
		var d contratSouscritV2
		if err := lire(&d); err != nil {
			return nil, err
		}
		gs := make([]contrat.Garantie, len(d.Garanties))
		for i, g := range d.Garanties {
			gs[i] = l.garantie(g)
		}
		e = contrat.ContratSouscrit{Contrat: contrat.Numero(d.Contrat), Assure: contrat.Assure(d.Assure),
			Bien: l.bien(d.Bien), Effet: l.jour(d.Effet), Garanties: gs, Le: d.Le}
	case "contrat.garantie-ajoutee.v1", contrat.GarantieAjoutee{}.Type():
		var d garantieAjouteeV2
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
	case contrat.ContratSuspendu{}.Type():
		var d contratSuspenduV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.ContratSuspendu{Contrat: contrat.Numero(d.Contrat), Effet: l.jour(d.Effet), Motif: d.Motif, Le: d.Le}
	case contrat.ContratRemisEnVigueur{}.Type():
		var d contratRemisEnVigueurV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		e = contrat.ContratRemisEnVigueur{Contrat: contrat.Numero(d.Contrat), Effet: l.jour(d.Effet), Le: d.Le}
	case contrat.AvenantRetroactif{}.Type():
		var d avenantRetroactifV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		vs := make([]contrat.Version, len(d.Versions))
		for i, v := range d.Versions {
			gs := make([]contrat.Garantie, len(v.Garanties))
			for k, g := range v.Garanties {
				gs[k] = l.garantie(g)
			}
			vs[i] = contrat.Version{Du: l.jour(v.Du), Garanties: gs, Suspendu: v.Suspendu}
			if v.Au != "" {
				vs[i].Au = l.jour(v.Au)
			}
		}
		e = contrat.AvenantRetroactif{Contrat: contrat.Numero(d.Contrat), Effet: l.jour(d.Effet), Quoi: d.Quoi, Versions: vs, Le: d.Le}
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
