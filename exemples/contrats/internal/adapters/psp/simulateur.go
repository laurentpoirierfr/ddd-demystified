package psp

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"sync"
)

// Simulateur joue le prestataire de paiement pour les tests et les
// démonstrations : il accepte les prélèvements, reconnaît une clé
// d'idempotence déjà vue, peut perdre ses réponses, et écrit le relevé.
type Simulateur struct {
	mu     sync.Mutex
	debits []Debit
	parCle map[string]int // clé d'idempotence → rang dans debits
	perdre int
	issues map[string]string // end_to_end_id → code de rejet ; absent : payé
}

// Debit est un prélèvement reçu par le simulateur.
type Debit struct {
	ID         string
	EndToEndID string
	Montant    int64
	IBAN       string
	Cle        string
	Corps      string // la demande, telle que reçue
}

// NouveauSimulateur crée un simulateur vide.
func NouveauSimulateur() *Simulateur {
	return &Simulateur{parCle: map[string]int{}, issues: map[string]string{}}
}

// PerdreReponses fait perdre au simulateur les réponses des n demandes
// suivantes : il enregistre le prélèvement, puis coupe la connexion sans
// répondre, comme un réseau qui tombe au mauvais moment.
func (s *Simulateur) PerdreReponses(n int) { s.mu.Lock(); s.perdre = n; s.mu.Unlock() }

// Rejeter fera rejeter le prélèvement, dans le relevé, avec ce code SEPA.
func (s *Simulateur) Rejeter(endToEndID, code string) {
	s.mu.Lock()
	s.issues[endToEndID] = code
	s.mu.Unlock()
}

// Debits rend les prélèvements reçus.
func (s *Simulateur) Debits() []Debit {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.debits)
}

// ServeHTTP répond à POST /v1/direct_debits.
func (s *Simulateur) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/direct_debits" {
		http.NotFound(w, r)
		return
	}
	corps, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		erreur(w, http.StatusBadRequest, "invalid_request", "corps illisible")
		return
	}
	var d directDebit
	if err := json.Unmarshal(corps, &d); err != nil || d.Currency != "EUR" || d.Amount <= 0 {
		erreur(w, http.StatusBadRequest, "invalid_request", "montant, devise ou corps invalide")
		return
	}
	cle := r.Header.Get("Idempotency-Key")
	s.mu.Lock()
	var dd Debit
	if i, vu := s.parCle[cle]; vu && cle != "" {
		dd = s.debits[i]
		if dd.EndToEndID != d.EndToEndID || dd.Montant != d.Amount {
			s.mu.Unlock()
			erreur(w, http.StatusUnprocessableEntity, "idempotency_key_reused", "clé déjà utilisée pour une autre demande")
			return
		}
		w.Header().Set("Idempotent-Replayed", "true")
	} else {
		dd = Debit{ID: fmt.Sprintf("dd_%06d", len(s.debits)+1), EndToEndID: d.EndToEndID, Montant: d.Amount, IBAN: d.Mandate.IBAN, Cle: cle, Corps: string(corps)}
		s.debits = append(s.debits, dd)
		if cle != "" {
			s.parCle[cle] = len(s.debits) - 1
		}
	}
	perdre := s.perdre > 0
	if perdre {
		s.perdre--
	}
	s.mu.Unlock()
	if perdre {
		if hj, ok := w.(http.Hijacker); ok {
			if conn, _, err := hj.Hijack(); err == nil {
				_ = conn.Close()
				return
			}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(reponse{ID: dd.ID, Status: "pending_submission"})
}

func erreur(w http.ResponseWriter, code int, c, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": c, "message": msg}})
}

// Releve écrit le relevé des prélèvements reçus, au format CSV du
// prestataire, avec la date de valeur donnée (AAAA-MM-JJ). Les lignes
// sont numérotées à partir de premiere.
func (s *Simulateur) Releve(dateValeur string, premiere int) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	_ = w.Write(colonnes)
	for i, d := range s.debits {
		statut, code := "paid", ""
		if c, ok := s.issues[d.EndToEndID]; ok {
			statut, code = "failed", c
		}
		_ = w.Write([]string{fmt.Sprintf("rl_%06d", premiere+i), d.ID, d.EndToEndID, strconv.FormatInt(d.Montant, 10), "EUR", statut, code, dateValeur})
	}
	w.Flush()
	return b.Bytes()
}
