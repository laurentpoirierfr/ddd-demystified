// Package audit est le journal des décisions (chapitre VII.4) : qui a fait,
// ou tenté, quel geste, sur quoi, quand, avec quelle décision et pour quel
// motif.
//
// Ce n'est ni un journal technique (les requêtes HTTP, rotées au bout de
// quelques jours) ni un événement du domaine (un fait publié aux autres
// contextes, sans auteur) : c'est la réponse à « qui a décidé ? », gardée
// aussi longtemps que la loi le demande.
//
// Chaque entrée est chaînée à la précédente par une empreinte SHA-256 :
// modifier, retirer ou insérer une entrée casse la chaîne à cet endroit.
package audit

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Decision est l'issue d'un geste.
type Decision string

// Les trois issues d'un contrôle d'accès (chapitre VII.3).
const (
	Permis      Decision = "permis"
	Refuse      Decision = "refusé"
	Introuvable Decision = "introuvable"
)

// Entree est une ligne du journal.
type Entree struct {
	Seq      int64     // rang dans le journal, à partir de 1
	Le       time.Time // à la microseconde, en UTC (la précision de PostgreSQL)
	ActeurID string    // le sub du jeton : stable, même si le nom change
	Acteur   string    // l'identifiant, lisible
	Roles    []string
	Geste    string // l'operationId : modifier-plafond
	Objet    string // H-1042
	Decision Decision
	Motif    string // le motif d'un refus
	Quoi     string // ce que le geste a fait, ou voulait faire
	Version  int    // la version de l'objet après le geste (0 : inchangé)

	Precedente []byte // l'empreinte de l'entrée précédente
	Empreinte  []byte // SHA-256(Precedente || Forme())
}

// Origine est l'empreinte qui précède la première entrée.
var Origine = make([]byte, sha256.Size)

// Separateur sépare les champs de la forme canonique (le caractère
// « séparateur d'unités » d'ASCII, absent des textes saisis).
const Separateur = "\x1f"

// FormatDate est la forme canonique de la date ; PostgreSQL l'écrit avec
// to_char(le AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"').
const FormatDate = "2006-01-02T15:04:05.000000Z"

// Forme est le texte que l'empreinte scelle : tous les champs, dans un
// ordre fixe.
func (e Entree) Forme() string {
	return strings.Join([]string{
		strconv.FormatInt(e.Seq, 10), e.Le.UTC().Format(FormatDate), e.ActeurID, e.Acteur,
		strings.Join(e.Roles, ","), e.Geste, e.Objet, string(e.Decision), e.Motif, e.Quoi,
		strconv.Itoa(e.Version),
	}, Separateur)
}

// Sceller donne à l'entrée son rang, sa date et ses empreintes, à la suite
// de la tête du journal (son rang et son empreinte).
func (e *Entree) Sceller(teteSeq int64, tete []byte, le time.Time) {
	e.Seq = teteSeq + 1
	e.Le = le.UTC().Truncate(time.Microsecond)
	e.Precedente = bytes.Clone(tete)
	e.Empreinte = Empreinte(tete, *e)
}

// Empreinte : SHA-256(precedente || forme).
func Empreinte(precedente []byte, e Entree) []byte {
	h := sha256.New()
	h.Write(precedente)
	h.Write([]byte(e.Forme()))
	return h.Sum(nil)
}

// Rupture dit où la chaîne est cassée, et comment.
type Rupture struct {
	Seq    int64
	Raison string
}

func (r *Rupture) Error() string { return fmt.Sprintf("entrée %d : %s", r.Seq, r.Raison) }

// Verifier relit le journal dans l'ordre : chaque entrée doit suivre la
// précédente (rang, empreinte précédente) et sceller ce qu'elle contient.
// Rend l'empreinte de la dernière entrée (la tête), ou la première rupture.
func Verifier(entrees []Entree) ([]byte, error) {
	tete := Origine
	for i, e := range entrees {
		switch {
		case e.Seq != int64(i+1):
			return nil, &Rupture{int64(i + 1), fmt.Sprintf("entrée manquante (rang %d trouvé)", e.Seq)}
		case !bytes.Equal(e.Precedente, tete):
			return nil, &Rupture{e.Seq, "ne suit pas l'entrée précédente"}
		case !bytes.Equal(e.Empreinte, Empreinte(tete, e)):
			return nil, &Rupture{e.Seq, "contenu modifié après coup"}
		}
		tete = e.Empreinte
	}
	return tete, nil
}
