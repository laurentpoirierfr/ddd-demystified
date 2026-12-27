// Package coffre est le coffre du chapitre VII.5, vu de l'entrepôt de
// données (chapitre V.14) : l'entrepôt ne scelle ni n'ouvre rien. Il
// demande seulement, pour un sujet, un pseudonyme dérivé de la clé de ce
// sujet. Oublier la clé (le droit à l'effacement) rend le pseudonyme
// impossible à recalculer : les lignes de l'entrepôt ne se rattachent plus
// à personne.
//
// Ici, l'entrepôt lit la clé dans la base du coffre et dérive lui-même. En
// production, la dérivation se fait dans le service de gestion de clés
// (une opération HMAC qui ne livre pas la clé) : qui lit la clé pourrait
// aussi ouvrir les données scellées.
package coffre

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrOubliee : la clé du sujet a été oubliée, ou n'a jamais existé.
var ErrOubliee = errors.New("coffre : clé oubliée")

// Coffre dérive des pseudonymes des clés des sujets.
type Coffre struct{ pool *pgxpool.Pool }

// Ouvrir se connecte au coffre.
func Ouvrir(ctx context.Context, url string) (*Coffre, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("coffre : %w", err)
	}
	return &Coffre{pool: pool}, nil
}

// Fermer libère les connexions.
func (c *Coffre) Fermer() { c.pool.Close() }

// Pseudonyme dérive, de la clé du sujet, le pseudonyme d'une valeur pour
// un usage donné (« entrepot ») : HMAC-SHA256(HMAC-SHA256(clé, usage),
// valeur), sur 16 caractères hexadécimaux. Le même sujet, le même usage et
// la même valeur donnent toujours le même pseudonyme ; sans la clé, on ne
// le recalcule pas. L'entrepôt ne crée jamais de clé.
func (c *Coffre) Pseudonyme(ctx context.Context, sujet, usage, valeur string) (string, error) {
	var cle []byte
	err := c.pool.QueryRow(ctx, "SELECT cle FROM cles WHERE sujet = $1", sujet).Scan(&cle)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrOubliee
	}
	if err != nil {
		return "", fmt.Errorf("coffre : %w", err)
	}
	m := hmac.New(sha256.New, cle)
	m.Write([]byte(usage))
	p := hmac.New(sha256.New, m.Sum(nil))
	p.Write([]byte(valeur))
	return hex.EncodeToString(p.Sum(nil))[:16], nil
}
