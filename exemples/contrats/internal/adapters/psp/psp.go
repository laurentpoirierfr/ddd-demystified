// Package psp parle au prestataire de paiement qui présente les
// prélèvements SEPA de la compagnie (chapitre V.12). C'est une couche
// anticorruption (chapitre III.5) : le prestataire a son vocabulaire
// (direct_debits, end_to_end_id, montants en centimes, codes de rejet
// SEPA comme AM04), l'encaissement a le sien (prélèvement, motif de
// rejet) ; ce paquet traduit dans les deux sens, et rien d'autre ne
// connaît le prestataire.
//
// Le prestataire est fictif ; son API ressemble à celles du marché.
package psp

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/encaissement"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// ErrRefuse : le prestataire a refusé la demande ; la renvoyer telle
// quelle ne changera rien.
var ErrRefuse = errors.New("refusé par le prestataire")

// Client présente les prélèvements au prestataire.
type Client struct {
	URL  string
	Cle  string // la clé d'API
	HTTP *http.Client
	// SansIdempotence n'envoie pas l'en-tête Idempotency-Key : la faute
	// que montre la démonstration de la page V.12.2.
	SansIdempotence bool
}

// directDebit est la demande de prélèvement, dans les mots du prestataire.
type directDebit struct {
	Amount         int64   `json:"amount"`
	Currency       string  `json:"currency"`
	Mandate        mandate `json:"mandate"`
	EndToEndID     string  `json:"end_to_end_id"`
	CollectionDate string  `json:"collection_date"`
}

type mandate struct {
	Reference string `json:"reference"`
	IBAN      string `json:"iban"`
}

type reponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Error  *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// Prelever présente un prélèvement, et rend sa référence chez le
// prestataire. L'identifiant du prélèvement est la clé d'idempotence : le
// même prélèvement présenté deux fois n'est débité qu'une fois.
func (c *Client) Prelever(ctx context.Context, p encaissement.Prelevement) (string, error) {
	corps, err := json.Marshal(directDebit{Amount: p.Montant.EnCentimes(), Currency: "EUR",
		Mandate: mandate{Reference: p.Mandat.RUM, IBAN: p.Mandat.IBAN}, EndToEndID: p.ID,
		CollectionDate: p.Le.Format(time.DateOnly)})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/v1/direct_debits", bytes.NewReader(corps))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Cle)
	if !c.SansIdempotence {
		req.Header.Set("Idempotency-Key", p.ID)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		// La demande a pu arriver, ou non : on ne sait pas. Elle se renvoie.
		// L'adresse du prestataire n'a rien à faire dans le message.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return "", fmt.Errorf("prestataire injoignable (POST /v1/direct_debits) : %w", err)
	}
	defer res.Body.Close()
	var r reponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&r); err != nil {
		return "", fmt.Errorf("réponse du prestataire illisible (HTTP %d) : %w", res.StatusCode, err)
	}
	switch {
	case res.StatusCode >= 500:
		return "", fmt.Errorf("prestataire en erreur (HTTP %d)", res.StatusCode)
	case res.StatusCode >= 400 && r.Error != nil:
		return "", fmt.Errorf("%w : %s (%s)", ErrRefuse, r.Error.Code, r.Error.Message)
	case res.StatusCode >= 400:
		return "", fmt.Errorf("%w : HTTP %d", ErrRefuse, res.StatusCode)
	}
	return r.ID, nil
}

// motifs traduit les codes de rejet SEPA (ISO 20022) en motifs de
// l'encaissement. Les autres codes gardent leur nom : un motif inconnu
// n'est jamais retentable.
var motifs = map[string]encaissement.Motif{
	"AM04": encaissement.ProvisionInsuffisante,
	"AC04": encaissement.CompteClos,
	"MD01": encaissement.MandatInvalide,
	"MD06": encaissement.Conteste,
}

// colonnes du relevé quotidien du prestataire, dans l'ordre.
var colonnes = []string{"report_line_id", "direct_debit_id", "end_to_end_id", "amount", "currency", "status", "reason_code", "value_date"}

// LireReleve traduit le relevé quotidien du prestataire (CSV) en lignes de
// relevé de l'encaissement.
func LireReleve(r io.Reader) ([]encaissement.LigneReleve, error) {
	lc := csv.NewReader(r)
	entete, err := lc.Read()
	if err != nil {
		return nil, fmt.Errorf("relevé : en-tête illisible : %w", err)
	}
	for i, c := range colonnes {
		if i >= len(entete) || entete[i] != c {
			return nil, fmt.Errorf("relevé : colonne %d %q, attendu %q", i+1, valeurOuVide(entete, i), c)
		}
	}
	var out []encaissement.LigneReleve
	for n := 2; ; n++ {
		ch, err := lc.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("relevé, ligne %d : %w", n, err)
		}
		l, err := ligne(ch)
		if err != nil {
			return nil, fmt.Errorf("relevé, ligne %d : %w", n, err)
		}
		out = append(out, l)
	}
}

func valeurOuVide(s []string, i int) string {
	if i < len(s) {
		return s[i]
	}
	return ""
}

func ligne(ch []string) (encaissement.LigneReleve, error) {
	montant, err := strconv.ParseInt(ch[3], 10, 64)
	if err != nil {
		return encaissement.LigneReleve{}, fmt.Errorf("montant %q", ch[3])
	}
	m, err := valeur.Centimes(montant)
	if err != nil {
		return encaissement.LigneReleve{}, err
	}
	if ch[4] != "EUR" {
		return encaissement.LigneReleve{}, fmt.Errorf("devise %q : la compagnie n'encaisse qu'en euros", ch[4])
	}
	le, err := time.Parse(time.DateOnly, ch[7])
	if err != nil {
		return encaissement.LigneReleve{}, fmt.Errorf("date de valeur %q", ch[7])
	}
	l := encaissement.LigneReleve{ID: ch[0], Prelevement: ch[2], Montant: m, Le: le}
	switch ch[5] {
	case "paid":
		l.Paye = true
	case "failed":
		l.Motif = motifs[ch[6]]
		if l.Motif == "" {
			l.Motif = encaissement.Motif("code " + ch[6])
		}
	default:
		return encaissement.LigneReleve{}, fmt.Errorf("statut %q", ch[5])
	}
	return l, nil
}
