// Package compose contient les API propres à l'espace assuré : ce que l'écran
// demande en une requête, et que nul backend ne sert tel quel.
//
//   - GET /api/espace/{contrat} : le contrat (Contrats) et ses sinistres
//     (Sinistres), demandés en parallèle. Sans le contrat, il n'y a pas
//     d'écran : erreur. Sans les sinistres, l'écran reste utile : la réponse
//     est dégradée (partial, warnings) ;
//   - POST /api/espace/{contrat}/sinistres : déclarer un sinistre sur ce
//     contrat. Le BFF relaie à Sinistres ce que l'assuré saisit, et rien
//     d'autre : ni l'expertise, ni la rectification, qui ne sont pas des
//     gestes de l'assuré.
//
// Le BFF ne décide rien : il choisit, renomme et assemble. Les règles
// (couvert ou non, l'indemnité, les délais) restent dans les contextes.
package compose

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/proxy"
)

// Backend est un service appelé, avec le délai de sa route.
type Backend struct {
	Name    string
	URL     *url.URL // http://contrats:8080/v1/contrats
	Timeout time.Duration
}

// Composer appelle Contrats et Sinistres.
type Composer struct {
	contrats, sinistres Backend
	client              *http.Client
	log                 *slog.Logger
}

// New crée le composeur ; transport est celui du proxy (instrumenté).
func New(contrats, sinistres Backend, transport http.RoundTripper, log *slog.Logger) *Composer {
	return &Composer{contrats: contrats, sinistres: sinistres, client: &http.Client{Transport: transport}, log: log}
}

// Register ajoute les routes au mux. Elles sont plus précises que « /api/ »
// (la réponse 404 du proxy) : le mux les choisit.
func (c *Composer) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/espace/{contrat}", c.espace)
	mux.HandleFunc("POST /api/espace/{contrat}/sinistres", c.declarer)
}

// Ce que les backends renvoient, réduit à ce que l'écran affiche. Les autres
// champs (le courriel et la valeur du bien, les versions, l'IBAN,
// l'historique, l'escalade interne) ne sont pas décodés, et ne sortent donc
// pas du BFF.
type contrat struct {
	Numero string `json:"numero"`
	Assure struct {
		Nom string `json:"nom"`
	} `json:"assure"`
	Bien struct {
		Adresse string `json:"adresse"`
	} `json:"bien"`
	Effet     string     `json:"effet"`
	Fin       string     `json:"fin,omitempty"`
	Statut    string     `json:"statut"`
	Garanties []Garantie `json:"garanties"`
}

type sinistre struct {
	Numero     string `json:"numero"`
	Nature     string `json:"nature"`
	Survenu    string `json:"survenu_le"`
	Etat       string `json:"etat"`
	Motif      string `json:"motif,omitempty"`
	Indemnite  int64  `json:"indemnite_centimes"`
	Historique []struct {
		Le   time.Time `json:"le"`
		Quoi string    `json:"quoi"`
	} `json:"historique"`
}

// Garantie est une garantie du contrat, telle que Contrats la décrit.
type Garantie struct {
	Nature    string          `json:"nature"`
	Franchise json.RawMessage `json:"franchise"`
	Plafond   int64           `json:"plafond_centimes"`
}

// Contrat est le contrat vu par son assuré.
type Contrat struct {
	Numero    string     `json:"numero"`
	Titulaire string     `json:"titulaire"`
	Adresse   string     `json:"adresse"`
	Effet     string     `json:"effet"`
	Fin       string     `json:"fin,omitempty"`
	Statut    string     `json:"statut"`
	Garanties []Garantie `json:"garanties"`
}

// Sinistre est un dossier vu par son assuré : où il en est, et depuis quand.
type Sinistre struct {
	Numero    string    `json:"numero"`
	Nature    string    `json:"nature"`
	Survenu   string    `json:"survenu_le"`
	Etat      string    `json:"etat"`
	Motif     string    `json:"motif,omitempty"`
	Indemnite int64     `json:"indemnite_centimes"`
	Depuis    time.Time `json:"depuis"` // date de la dernière étape
}

// Espace est la réponse de GET /api/espace/{contrat}.
type Espace struct {
	Contrat   Contrat    `json:"contrat"`
	Sinistres []Sinistre `json:"sinistres"`          // null si Sinistres n'a pas répondu
	Partial   bool       `json:"partial"`            // vrai si une partie manque
	Warnings  []string   `json:"warnings,omitempty"` // ce qui manque, et pourquoi
}

var (
	numeroContrat = regexp.MustCompile(`^[HA]-[0-9]{4,10}$`)
	// cleIdempotence : la clé que l'application tire pour chaque déclaration
	// (un UUID), relayée à Sinistres, qui la retient avec le dossier.
	cleIdempotence = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)
)

func (c *Composer) espace(w http.ResponseWriter, r *http.Request) {
	numero := r.PathValue("contrat")
	if !numeroContrat.MatchString(numero) {
		proxy.Problem(w, http.StatusNotFound, "contract not found")
		return
	}
	var (
		ct                     contrat
		ss                     []sinistre
		contratErr, sinistrErr error
	)
	// Les deux appels partent ensemble ; l'échec de l'un n'annule pas l'autre.
	done := make(chan struct{}, 2)
	go func() { contratErr = c.get(r.Context(), c.contrats, "/"+numero, &ct, false); done <- struct{}{} }()
	go func() {
		sinistrErr = c.get(r.Context(), c.sinistres, "?contrat="+url.QueryEscape(numero), &ss, true)
		done <- struct{}{}
	}()
	<-done
	<-done
	if contratErr != nil { // sans le contrat, il n'y a pas d'espace
		c.fail(w, r, contratErr)
		return
	}
	e := Espace{Contrat: Contrat{Numero: ct.Numero, Titulaire: ct.Assure.Nom, Adresse: ct.Bien.Adresse,
		Effet: ct.Effet, Fin: ct.Fin, Statut: ct.Statut, Garanties: ct.Garanties}}
	if sinistrErr != nil {
		c.log.WarnContext(r.Context(), "partial espace", "contrat", numero, "err", sinistrErr)
		e.Partial = true
		e.Warnings = []string{public(sinistrErr)}
	} else {
		e.Sinistres = []Sinistre{}
		for _, s := range ss {
			e.Sinistres = append(e.Sinistres, versSinistre(s))
		}
	}
	reply(w, http.StatusOK, e)
}

func versSinistre(s sinistre) Sinistre {
	v := Sinistre{Numero: s.Numero, Nature: s.Nature, Survenu: s.Survenu, Etat: s.Etat, Motif: s.Motif, Indemnite: s.Indemnite}
	if n := len(s.Historique); n > 0 {
		v.Depuis = s.Historique[n-1].Le
	}
	return v
}

// Declaration est ce que l'assuré saisit ; le contrat vient du chemin.
type Declaration struct {
	Nature      string `json:"nature"`
	Survenu     string `json:"survenu_le"`
	Description string `json:"description,omitempty"`
	IBAN        string `json:"iban"`
}

func (c *Composer) declarer(w http.ResponseWriter, r *http.Request) {
	numero := r.PathValue("contrat")
	if !numeroContrat.MatchString(numero) {
		proxy.Problem(w, http.StatusNotFound, "contract not found")
		return
	}
	cle := r.Header.Get("Idempotency-Key")
	if cle != "" && !cleIdempotence.MatchString(cle) {
		proxy.Problem(w, http.StatusBadRequest, "invalid idempotency key")
		return
	}
	var d Declaration
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields() // pas de champ glissé en plus de ce que l'écran saisit
	if err := dec.Decode(&d); err != nil {
		proxy.Problem(w, http.StatusBadRequest, "invalid declaration")
		return
	}
	body, _ := json.Marshal(struct {
		Contrat string `json:"contrat"`
		Declaration
	}{numero, d})
	ctx, cancel := context.WithTimeout(r.Context(), c.sinistres.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.sinistres.URL.String(), bytes.NewReader(body))
	if err != nil {
		c.fail(w, r, err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if cle != "" {
		req.Header.Set("Idempotency-Key", cle)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.fail(w, r, callFailed(c.sinistres, err))
		return
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusCreated:
		var s sinistre
		if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
			c.fail(w, r, &callError{backend: c.sinistres.Name, err: fmt.Errorf("invalid response: %w", err)})
			return
		}
		if resp.Header.Get("Idempotent-Replayed") == "true" {
			w.Header().Set("Idempotent-Replayed", "true")
		}
		reply(w, http.StatusCreated, versSinistre(s))
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		// Le refus du métier (IBAN invalide, contrat inconnu) est la réponse
		// de Sinistres : l'écran l'affiche telle quelle.
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, io.LimitReader(resp.Body, 64<<10))
	default:
		c.fail(w, r, &callError{backend: c.sinistres.Name, code: resp.StatusCode})
	}
}

// callError décrit l'échec d'un appel à un backend. Error() donne le détail
// (adresse, erreur réseau), pour le journal ; public() un message sans
// détail interne, pour le client.
type callError struct {
	backend string
	timeout time.Duration // non nul : délai dépassé
	code    int           // non nul : le backend a répondu une erreur
	err     error
}

func (e *callError) Error() string {
	switch {
	case e.code != 0:
		return fmt.Sprintf("backend %s answered %d", e.backend, e.code)
	case e.timeout != 0:
		return fmt.Sprintf("backend %s did not answer within %s: %v", e.backend, e.timeout, e.err)
	}
	return fmt.Sprintf("backend %s unavailable: %v", e.backend, e.err)
}

func (e *callError) Unwrap() error { return e.err }

func (e *callError) public() string {
	switch {
	case e.code != 0:
		return fmt.Sprintf("backend %s answered %d", e.backend, e.code)
	case e.timeout != 0:
		return fmt.Sprintf("backend %s did not answer within %s", e.backend, e.timeout)
	}
	return fmt.Sprintf("backend %s unavailable", e.backend)
}

// public renvoie le message d'une erreur montrable au client.
func public(err error) string {
	var ce *callError
	if errors.As(err, &ce) {
		return ce.public()
	}
	return "backend error"
}

func callFailed(b Backend, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return &callError{backend: b.Name, timeout: b.Timeout, err: err}
	}
	return &callError{backend: b.Name, err: err}
}

// get appelle un backend, dans le délai de sa route, et décode sa réponse :
// l'objet lui-même, ou le champ items d'une liste.
func (c *Composer) get(ctx context.Context, b Backend, suffix string, out any, liste bool) error {
	ctx, cancel := context.WithTimeout(ctx, b.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, b.URL.String()+suffix, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return callFailed(b, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &callError{backend: b.Name, code: resp.StatusCode}
	}
	if liste {
		var list struct {
			Items json.RawMessage `json:"items"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return &callError{backend: b.Name, err: fmt.Errorf("invalid response: %w", err)}
		}
		err = json.Unmarshal(list.Items, out)
	} else {
		err = json.NewDecoder(resp.Body).Decode(out)
	}
	if err != nil {
		return &callError{backend: b.Name, err: fmt.Errorf("invalid response: %w", err)}
	}
	return nil
}

// fail traduit l'échec d'un appel : 404 si l'objet n'existe pas, 504 pour un
// délai dépassé, 502 sinon. Le détail (adresses, erreur réseau) reste dans le
// journal : le client reçoit un message sans information interne.
func (c *Composer) fail(w http.ResponseWriter, r *http.Request, err error) {
	var ce *callError
	switch {
	case errors.As(err, &ce) && ce.code == http.StatusNotFound:
		proxy.Problem(w, http.StatusNotFound, "not found")
		return
	case errors.As(err, &ce) && ce.timeout != 0:
		proxy.Problem(w, http.StatusGatewayTimeout, public(err))
	default:
		proxy.Problem(w, http.StatusBadGateway, public(err))
	}
	c.log.WarnContext(r.Context(), "composition failed", "err", err)
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
