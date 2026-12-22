// Package coffre garde une clé par personne concernée, et scelle avec elle
// ses données personnelles (chapitre VII.5). Oublier la clé efface d'un
// coup toutes les copies scellées : dans un journal d'événements qui ne se
// réécrit pas, dans les projections des autres contextes, dans les
// sauvegardes. C'est l'effacement par la clé (crypto-shredding).
//
// Ici, le coffre est une base PostgreSQL à part ; en production, c'est un
// service de gestion de clés (KMS, Vault), avec ses propres droits : qui
// crée, qui lit, qui oublie.
package coffre

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Prefixe annonce une valeur scellée : « coffre:v1: », puis le nonce et le
// texte chiffré en base64. Le v1 permet de changer d'algorithme plus tard.
const Prefixe = "coffre:v1:"

// ErrOubliee : la clé a été oubliée, la valeur ne se lira plus jamais.
var ErrOubliee = errors.New("clé oubliée : donnée effacée")

// schema crée la table des clés si elle manque. Le coffre gère sa table
// lui-même : il tient la place d'un service extérieur aux contextes.
const schema = `CREATE TABLE IF NOT EXISTS cles (
    sujet   text        PRIMARY KEY,
    cle     bytea       NOT NULL CHECK (length(cle) = 32),
    cree_le timestamptz NOT NULL DEFAULT now()
)`

// Coffre scelle et ouvre des valeurs, avec une clé AES-256 par sujet.
type Coffre struct{ pool *pgxpool.Pool }

// Ouvrir se connecte au coffre, et crée sa table si elle manque. Quand
// elle existe, le coffre ne demande rien de plus que ses droits sur les
// clés : dans le cluster, la table est créée par le propriétaire de la
// base, et le compte d'un service ne peut rien créer (chapitre VIII.3).
func Ouvrir(ctx context.Context, url string) (*Coffre, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("coffre : %w", err)
	}
	// Deux services qui démarrent ensemble : un verrou sérialise la création.
	err = pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var existe bool
		if err := tx.QueryRow(ctx, "SELECT to_regclass('cles') IS NOT NULL").Scan(&existe); err != nil || existe {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(7531)"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema)
		return err
	})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("coffre : %w", err)
	}
	return &Coffre{pool: pool}, nil
}

// Fermer libère les connexions.
func (c *Coffre) Fermer() { c.pool.Close() }

// Scelle dit si une valeur est scellée.
func Scelle(v string) bool { return strings.HasPrefix(v, Prefixe) }

// Sceller chiffre clair avec la clé du sujet, créée au premier besoin. Une
// valeur vide ou déjà scellée est rendue telle quelle. Le sujet est lié au
// texte chiffré (données associées) : une valeur recopiée sous un autre
// sujet ne s'ouvre pas.
func (c *Coffre) Sceller(ctx context.Context, sujet, clair string) (string, error) {
	if clair == "" || Scelle(clair) {
		return clair, nil
	}
	cle, err := c.cle(ctx, sujet, true)
	if err != nil {
		return "", err
	}
	aead, err := gcm(cle)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	scelle := aead.Seal(nonce, nonce, []byte(clair), []byte(sujet))
	return Prefixe + base64.RawStdEncoding.EncodeToString(scelle), nil
}

// OuvrirValeur déchiffre une valeur scellée sous le sujet ; une valeur en
// clair est rendue telle quelle. ErrOubliee si la clé n'existe plus.
func (c *Coffre) OuvrirValeur(ctx context.Context, sujet, v string) (string, error) {
	if !Scelle(v) {
		return v, nil
	}
	brut, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(v, Prefixe))
	if err != nil {
		return "", fmt.Errorf("coffre : valeur illisible : %w", err)
	}
	cle, err := c.cle(ctx, sujet, false)
	if err != nil {
		return "", err
	}
	aead, err := gcm(cle)
	if err != nil {
		return "", err
	}
	if len(brut) < aead.NonceSize() {
		return "", errors.New("coffre : valeur tronquée")
	}
	clair, err := aead.Open(nil, brut[:aead.NonceSize()], brut[aead.NonceSize():], []byte(sujet))
	if err != nil {
		return "", fmt.Errorf("coffre : valeur altérée, ou scellée sous un autre sujet : %w", err)
	}
	return string(clair), nil
}

// Oublier détruit la clé du sujet : toutes ses valeurs scellées, où
// qu'elles soient, deviennent illisibles. Rend vrai si une clé existait.
func (c *Coffre) Oublier(ctx context.Context, sujet string) (bool, error) {
	t, err := c.pool.Exec(ctx, "DELETE FROM cles WHERE sujet = $1", sujet)
	if err != nil {
		return false, fmt.Errorf("coffre : %w", err)
	}
	return t.RowsAffected() == 1, nil
}

// cle lit la clé du sujet, et la crée si creer et qu'elle manque. Pas de
// cache : une clé oubliée ne doit plus servir, nulle part.
func (c *Coffre) cle(ctx context.Context, sujet string, creer bool) ([]byte, error) {
	if creer {
		neuve := make([]byte, 32)
		if _, err := rand.Read(neuve); err != nil {
			return nil, err
		}
		if _, err := c.pool.Exec(ctx, "INSERT INTO cles (sujet, cle) VALUES ($1, $2) ON CONFLICT (sujet) DO NOTHING",
			sujet, neuve); err != nil {
			return nil, fmt.Errorf("coffre : %w", err)
		}
	}
	var cle []byte
	err := c.pool.QueryRow(ctx, "SELECT cle FROM cles WHERE sujet = $1", sujet).Scan(&cle)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrOubliee
	}
	if err != nil {
		return nil, fmt.Errorf("coffre : %w", err)
	}
	return cle, nil
}

func gcm(cle []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(cle)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}
