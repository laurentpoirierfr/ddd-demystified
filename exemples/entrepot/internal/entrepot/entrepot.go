// Package entrepot alimente l'entrepôt des actuaires (chapitre V.14) avec
// les événements publiés par Contrats et par Sinistres. Il ne lit, dans
// chaque message, que ce dont l'analyse a besoin, et remplace les numéros
// de contrat et de dossier par des pseudonymes dérivés des clés du coffre.
package entrepot

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/entrepot/internal/coffre"
)

//go:embed schema.sql
var schema string

// Usage : le nom de l'usage dans la dérivation des pseudonymes. Un autre
// usage (un autre entrepôt, un partenaire) aurait d'autres pseudonymes,
// qu'on ne pourrait pas croiser avec ceux-ci.
const Usage = "entrepot"

// Message : un événement tel qu'il arrive du topic, ses en-têtes
// CloudEvents et ses données. En production, un consommateur Watermill
// (chapitre V.4) les remet un par un.
type Message struct {
	Entetes map[string]string `json:"entetes"`
	Donnees json.RawMessage   `json:"donnees"`
}

// Pseudonymiseur : le coffre, ou ce qui en tient lieu dans un test.
type Pseudonymiseur interface {
	Pseudonyme(ctx context.Context, sujet, usage, valeur string) (string, error)
}

// Entrepot reçoit les événements et range ce qu'ils disent.
type Entrepot struct {
	pool   *pgxpool.Pool
	coffre Pseudonymiseur

	// ephemeres : les pseudonymes tirés au hasard pour les sujets oubliés,
	// le temps d'un chargement. Ils relient entre eux les événements d'un
	// même contrat, et ne sont gardés nulle part.
	mu        sync.Mutex
	ephemeres map[string]string
	Oublies   int // pseudonymes demandés pour un sujet oublié
}

// Ouvrir crée les tables si elles manquent.
func Ouvrir(ctx context.Context, pool *pgxpool.Pool, c Pseudonymiseur) (*Entrepot, error) {
	if _, err := pool.Exec(ctx, schema); err != nil {
		return nil, fmt.Errorf("entrepôt : %w", err)
	}
	return &Entrepot{pool: pool, coffre: c, ephemeres: map[string]string{}}, nil
}

// Vider efface l'entrepôt, pour le recharger depuis le début des journaux.
func (e *Entrepot) Vider(ctx context.Context) error {
	_, err := e.pool.Exec(ctx, "TRUNCATE lus, garanties, contrats, sinistres")
	e.mu.Lock()
	e.ephemeres, e.Oublies = map[string]string{}, 0
	e.mu.Unlock()
	return err
}

// pseudonyme du contrat (le sujet du coffre) ou d'une valeur qui lui est
// rattachée (un numéro de dossier).
func (e *Entrepot) pseudonyme(ctx context.Context, contrat, valeur string) (string, error) {
	p, err := e.coffre.Pseudonyme(ctx, contrat, Usage, valeur)
	if !errors.Is(err, coffre.ErrOubliee) {
		return p, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.Oublies++
	cle := contrat + "\x1f" + valeur
	if p, ok := e.ephemeres[cle]; ok {
		return p, nil
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	p = hex.EncodeToString(b)
	e.ephemeres[cle] = p
	return p, nil
}

// ErrVersion : une version d'événement que l'entrepôt ne sait pas lire.
var ErrVersion = errors.New("version inconnue")

// Recevoir range un message, une seule fois. Un type que l'entrepôt
// n'analyse pas est noté comme lu, et ignoré.
func (e *Entrepot) Recevoir(ctx context.Context, m Message) error {
	return pgx.BeginTxFunc(ctx, e.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		t, err := tx.Exec(ctx, "INSERT INTO lus (id) VALUES ($1) ON CONFLICT DO NOTHING", m.Entetes["ce_id"])
		if err != nil || t.RowsAffected() == 0 {
			return err
		}
		typ := m.Entetes["ce_type"]
		nom, version := typ, ""
		if i := strings.LastIndex(typ, "."); i > 0 {
			nom, version = typ[:i], typ[i+1:]
		}
		switch nom {
		case "contrat.souscrit":
			return e.souscrit(ctx, tx, version, m.Donnees)
		case "contrat.garantie-ajoutee":
			return e.garantieAjoutee(ctx, tx, version, m.Donnees)
		case "contrat.garantie-retiree":
			return e.garantieRetiree(ctx, tx, version, m.Donnees)
		case "contrat.resilie":
			return e.resilie(ctx, tx, version, m.Donnees)
		}
		if strings.HasPrefix(nom, "sinistre.") {
			return e.sinistre(ctx, tx, version, m.Donnees)
		}
		return nil
	})
}

// Ce que l'entrepôt lit des événements : un lecteur tolérant, qui ignore
// le reste (le nom, le courriel, l'adresse, scellés ou non).
type garantie struct {
	Nature          string `json:"nature"`
	PlafondCentimes int64  `json:"plafond_centimes"`
}

func lire(version string, accepte []string, donnees []byte, v any) error {
	for _, a := range accepte {
		if version == a {
			return json.Unmarshal(donnees, v)
		}
	}
	return fmt.Errorf("%w : %s", ErrVersion, version)
}

func jour(s string) (time.Time, error) { return time.Parse(time.DateOnly, s) }

func (e *Entrepot) souscrit(ctx context.Context, tx pgx.Tx, version string, donnees []byte) error {
	var d struct {
		Contrat string `json:"contrat"`
		Bien    struct {
			ValeurCentimes int64 `json:"valeur_centimes"`
		} `json:"bien"`
		Effet     string     `json:"effet"`
		Garanties []garantie `json:"garanties"`
	}
	if err := lire(version, []string{"v1", "v2"}, donnees, &d); err != nil {
		return err
	}
	effet, err := jour(d.Effet)
	if err != nil {
		return err
	}
	p, err := e.pseudonyme(ctx, d.Contrat, d.Contrat)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO contrats (contrat_p, effet, tranche) VALUES ($1, $2, $3)`,
		p, effet, Tranche(d.Bien.ValeurCentimes)); err != nil {
		return err
	}
	for _, g := range d.Garanties {
		if _, err := tx.Exec(ctx, `INSERT INTO garanties (contrat_p, nature, du, plafond_centimes) VALUES ($1, $2, $3, $4)`,
			p, g.Nature, effet, g.PlafondCentimes); err != nil {
			return err
		}
	}
	return nil
}

func (e *Entrepot) garantieAjoutee(ctx context.Context, tx pgx.Tx, version string, donnees []byte) error {
	var d struct {
		Contrat  string    `json:"contrat"`
		Garantie garantie  `json:"garantie"`
		Le       time.Time `json:"le"`
	}
	if err := lire(version, []string{"v1", "v2"}, donnees, &d); err != nil {
		return err
	}
	p, err := e.pseudonyme(ctx, d.Contrat, d.Contrat)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO garanties (contrat_p, nature, du, plafond_centimes) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, p, d.Garantie.Nature, d.Le.UTC().Format(time.DateOnly), d.Garantie.PlafondCentimes)
	return err
}

func (e *Entrepot) garantieRetiree(ctx context.Context, tx pgx.Tx, version string, donnees []byte) error {
	var d struct {
		Contrat string    `json:"contrat"`
		Nature  string    `json:"nature"`
		Le      time.Time `json:"le"`
	}
	if err := lire(version, []string{"v1"}, donnees, &d); err != nil {
		return err
	}
	p, err := e.pseudonyme(ctx, d.Contrat, d.Contrat)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE garanties SET au = $3 WHERE contrat_p = $1 AND nature = $2 AND au IS NULL`,
		p, d.Nature, d.Le.UTC().Format(time.DateOnly))
	return err
}

func (e *Entrepot) resilie(ctx context.Context, tx pgx.Tx, version string, donnees []byte) error {
	var d struct {
		Contrat string `json:"contrat"`
		Fin     string `json:"fin"`
	}
	if err := lire(version, []string{"v1"}, donnees, &d); err != nil {
		return err
	}
	fin, err := jour(d.Fin)
	if err != nil {
		return err
	}
	p, err := e.pseudonyme(ctx, d.Contrat, d.Contrat)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE contrats SET fin = $2 WHERE contrat_p = $1`, p, fin)
	return err
}

func (e *Entrepot) sinistre(ctx context.Context, tx pgx.Tx, version string, donnees []byte) error {
	var d struct {
		Sinistre  string `json:"sinistre"`
		Sequence  int    `json:"sequence"`
		Contrat   string `json:"contrat"`
		Nature    string `json:"nature"`
		Survenu   string `json:"survenu"`
		Etat      string `json:"etat"`
		Indemnite int64  `json:"indemnite_centimes"`
	}
	if err := lire(version, []string{"v1"}, donnees, &d); err != nil {
		return err
	}
	survenu, err := jour(d.Survenu)
	if err != nil {
		return err
	}
	cp, err := e.pseudonyme(ctx, d.Contrat, d.Contrat)
	if err != nil {
		return err
	}
	sp, err := e.pseudonyme(ctx, d.Contrat, d.Sinistre)
	if err != nil {
		return err
	}
	// Le dernier état gagne : un message en retard ne revient pas en arrière.
	_, err = tx.Exec(ctx, `INSERT INTO sinistres (sinistre_p, contrat_p, nature, survenu, etat, indemnite_centimes, sequence)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (sinistre_p) DO UPDATE SET etat = excluded.etat, indemnite_centimes = excluded.indemnite_centimes,
			sequence = excluded.sequence WHERE sinistres.sequence < excluded.sequence`,
		sp, cp, d.Nature, survenu, d.Etat, d.Indemnite, d.Sequence)
	return err
}
