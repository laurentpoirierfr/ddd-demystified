// Package messaging relie l'application à la messagerie avec Watermill :
//
//   - events.go : la traduction des événements publiés par Contrats en faits
//     du domaine Sinistres (couche anticorruption) ;
//   - consumer.go : le consommateur, ses essais et sa file de messages morts ;
//   - redpanda.go : le journal des contrats (topic contrats) et la DLQ.
package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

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

// Les événements que publie Contrats, et que Sinistres traduit. Le nom
// (souscrit, plafond-modifie…) et la version (v1) forment le type,
// contrat.<nom>.v<n> ; tous sont dans le topic contrats. Sinistres lit
// toutes les versions qu'il connaît : la v2 de souscrit et de
// garantie-ajoutee porte la vétusté (chapitre VIII.7), et la v1 reste dans
// le journal, qu'un nouveau consommateur relit depuis le début.
var connus = map[string][]string{
	"souscrit":         {"v1", "v2"},
	"garantie-ajoutee": {"v1", "v2"},
	"garantie-retiree": {"v1"},
	"plafond-modifie":  {"v1"},
	"bien-change":      {"v1"},
	"resilie":          {"v1"},
}

// TopicContrats est le journal des événements de Contrats.
const TopicContrats = "contrats"

// Topics liste les topics lus par Sinistres.
var Topics = []string{TopicContrats}

// ErrIgnore : l'événement n'intéresse pas Sinistres. Il est acquitté sans
// traitement.
var ErrIgnore = errors.New("événement ignoré")

// Les données publiées par Contrats : le langage publié (chapitre III.3).
// Sinistres en recopie la forme, il n'importe pas le code de Contrats ; il ne
// lit que les champs dont il a besoin, et ignore les autres (lecteur
// tolérant).

// La franchise est fixe ou proportionnelle : Contrats omet les paramètres
// nuls, et leur absence veut dire zéro (attendu:"facultatif", chapitre V.10).
type franchiseV1 struct {
	FixeCentimes int64 `json:"fixe_centimes" attendu:"facultatif"`
	Pourcent     int64 `json:"pourcent" attendu:"facultatif"`
	MinCentimes  int64 `json:"min_centimes" attendu:"facultatif"`
	MaxCentimes  int64 `json:"max_centimes" attendu:"facultatif"`
}

type garantieV1 struct {
	Nature          string      `json:"nature"`
	Franchise       franchiseV1 `json:"franchise"`
	PlafondCentimes int64       `json:"plafond_centimes"`
}

// garantieV2 : la v1 et la vétusté. Une garantie v1 se lit dans cette
// structure, la vétusté à zéro : ce que la v1 voulait dire.
type garantieV2 struct {
	garantieV1
	VetustePourcent int64 `json:"vetuste_pourcent"`
}

type bienV1 struct {
	Adresse string `json:"adresse"`
}

// contratSouscrit et garantieAjoutee lisent la v1 comme la v2 : la v2 ne
// fait qu'ajouter la vétusté aux garanties.
type contratSouscrit struct {
	Contrat string `json:"contrat"`
	Assure  struct {
		Courriel string `json:"courriel"`
	} `json:"assure"`
	Bien      bienV1       `json:"bien"`
	Effet     string       `json:"effet"`
	Garanties []garantieV2 `json:"garanties"`
	Le        time.Time    `json:"le"`
}

type garantieAjoutee struct {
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
	NouveauCentimes int64     `json:"nouveau_centimes"`
	Le              time.Time `json:"le"`
}

type bienChangeV1 struct {
	Contrat string    `json:"contrat"`
	Nouveau bienV1    `json:"nouveau"`
	Le      time.Time `json:"le"`
}

type contratResilieV1 struct {
	Contrat string    `json:"contrat"`
	Fin     string    `json:"fin"`
	Le      time.Time `json:"le"`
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
	t, err := time.Parse("2006-01-02", s)
	if l.err == nil {
		l.err = err
	}
	return t
}

func (l *lecteur) garantie(g garantieV2) couverture.Garantie {
	f := valeur.FranchiseFixe(l.montant(g.Franchise.FixeCentimes))
	if g.Franchise.Pourcent != 0 {
		var err error
		f, err = valeur.FranchiseProportionnelle(g.Franchise.Pourcent, l.montant(g.Franchise.MinCentimes), l.montant(g.Franchise.MaxCentimes))
		if l.err == nil {
			l.err = err
		}
	}
	return couverture.Garantie{Nature: couverture.Nature(g.Nature), Franchise: f, Plafond: l.montant(g.PlafondCentimes),
		Vetuste: g.VetustePourcent}
}

// Decode traduit un message de Contrats en fait du domaine Sinistres.
// Un événement d'un nom inconnu est ignoré (ErrIgnore) : Contrats peut
// publier de nouveaux faits sans que Sinistres s'arrête. Une version
// inconnue d'un événement connu est une erreur : elle peut changer le sens
// des données, il faut l'apprendre avant de la lire.
func Decode(msg *message.Message) (couverture.Fait, error) {
	t := msg.Metadata.Get(HeaderType)
	reste, ok := strings.CutPrefix(t, "contrat.")
	i := strings.LastIndex(reste, ".")
	if !ok || i < 0 {
		return nil, fmt.Errorf("%w : type %q", ErrIgnore, t)
	}
	nom, version := reste[:i], reste[i+1:]
	versions, connu := connus[nom]
	if !connu {
		return nil, fmt.Errorf("%w : type %q", ErrIgnore, t)
	}
	if !slices.Contains(versions, version) {
		return nil, fmt.Errorf("version inconnue %q de contrat.%s (connues : %s)", version, nom, strings.Join(versions, ", "))
	}
	lire := func(d any) error {
		if err := json.Unmarshal(msg.Payload, d); err != nil {
			return fmt.Errorf("décoder %s : %w", t, err)
		}
		return nil
	}
	var (
		l lecteur
		f couverture.Fait
	)
	switch nom {
	case "souscrit":
		var d contratSouscrit
		if err := lire(&d); err != nil {
			return nil, err
		}
		gs := make([]couverture.Garantie, len(d.Garanties))
		for i, g := range d.Garanties {
			gs[i] = l.garantie(g)
		}
		f = couverture.ContratOuvert{Numero: d.Contrat, Courriel: d.Assure.Courriel, Adresse: d.Bien.Adresse,
			Effet: l.jour(d.Effet), Garanties: gs, Le: d.Le}
	case "garantie-ajoutee":
		var d garantieAjoutee
		if err := lire(&d); err != nil {
			return nil, err
		}
		f = couverture.GarantieAjoutee{Numero: d.Contrat, Garantie: l.garantie(d.Garantie), Le: d.Le}
	case "garantie-retiree":
		var d garantieRetireeV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		f = couverture.GarantieRetiree{Numero: d.Contrat, Nature: couverture.Nature(d.Nature), Le: d.Le}
	case "plafond-modifie":
		var d plafondModifieV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		f = couverture.PlafondChange{Numero: d.Contrat, Nature: couverture.Nature(d.Nature), Plafond: l.montant(d.NouveauCentimes), Le: d.Le}
	case "bien-change":
		var d bienChangeV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		f = couverture.BienDeplace{Numero: d.Contrat, Adresse: d.Nouveau.Adresse, Le: d.Le}
	case "resilie":
		var d contratResilieV1
		if err := lire(&d); err != nil {
			return nil, err
		}
		f = couverture.ContratClos{Numero: d.Contrat, Fin: l.jour(d.Fin), Le: d.Le}
	}
	if l.err != nil {
		return nil, fmt.Errorf("décoder %s : %w", t, l.err)
	}
	if f.Contrat() == "" {
		return nil, fmt.Errorf("décoder %s : numéro de contrat absent", t)
	}
	return f, nil
}
