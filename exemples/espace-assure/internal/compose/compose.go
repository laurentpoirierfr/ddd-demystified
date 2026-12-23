// Package compose contient les API propres à l'espace assuré : ce que l'écran
// demande en une requête, et que nul backend ne sert tel quel.
//
// Les deux API sont décrites avec Huma, comme celles de Contrats et de
// Sinistres (chapitre V.3) : le contrat OpenAPI de l'espace assuré
// (api/openapi.yaml) est généré à partir de ces types, et l'application
// React en tire les siens (chapitre VI.3).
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
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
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

// APIVersion est la version du contrat de l'espace assuré.
const APIVersion = "1.0.0"

// Config est la configuration Huma de l'espace assuré : ni page de
// documentation ni schémas servis (le BFF sert l'application à ces
// adresses), et pas de champ $schema dans les réponses.
func Config() huma.Config {
	cfg := huma.DefaultConfig("API de l'espace assuré", APIVersion)
	cfg.Info.Description = "Ce que l'écran de l'espace assuré demande au BFF : le contrat et ses sinistres en une " +
		"requête, et la déclaration d'un sinistre. Composée à partir des API de Contrats et de Sinistres."
	cfg.OpenAPIPath, cfg.DocsPath, cfg.SchemasPath = "", "", ""
	cfg.CreateHooks = nil
	// Un tableau n'est jamais null, sauf s'il le dit (nullable:"true") : le
	// contrat, et les types qu'en tire l'application, le disent aussi.
	huma.DefaultArrayNullable = false
	return cfg
}

// Register ajoute les routes au mux et rend l'API, dont on tire le contrat
// OpenAPI. Les routes sont plus précises que « /api/ » (la réponse 404 du
// proxy) : le mux les choisit. c peut être nul pour ne tirer que le contrat.
func (c *Composer) Register(mux *http.ServeMux) huma.API {
	api := humago.New(mux, Config())
	tags := []string{"Espace"}
	huma.Register(api, huma.Operation{OperationID: "lire-espace", Method: http.MethodGet, Path: "/api/espace/{contrat}",
		Summary: "Le contrat et ses sinistres", Tags: tags,
		Description: "Contrats et Sinistres appelés en parallèle. Sans Sinistres, la réponse est partielle (partial, warnings) ; " +
			"sans Contrats, il n'y a pas d'écran : 502."}, c.espace)
	huma.Register(api, huma.Operation{OperationID: "declarer-sinistre", Method: http.MethodPost, Path: "/api/espace/{contrat}/sinistres",
		Summary: "Déclarer un sinistre", Tags: tags, DefaultStatus: http.StatusCreated, MaxBodyBytes: 16 << 10,
		Description: "Relayée à Sinistres, qui décide : un sinistre que le contrat ne couvre pas est déclaré refusé, avec son motif ; " +
			"les refus du métier sont ceux de Sinistres, tels quels."}, c.declarer)
	huma.Register(api, huma.Operation{OperationID: "rectifier-coordonnees", Method: http.MethodPut,
		Path:    "/api/espace/{contrat}/sinistres/{numero}/coordonnees",
		Summary: "Changer l'IBAN de l'indemnité", Tags: tags, MaxBodyBytes: 4 << 10,
		Description: "Un geste sensible (chapitre VII.3) : il demande une authentification récente, sinon 401 de type " +
			"urn:espace-assure:reauthentification. Sinistres décide qui peut changer l'IBAN : le titulaire du contrat seul."}, c.rectifier)
	return api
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
	Contrat    string `json:"contrat"` // vérifié, jamais renvoyé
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

// Les natures et les états (les étiquettes enum de Sinistre et de
// Declaration) sont le langage publié par Sinistres, dans son contrat
// OpenAPI : recopiés ici pour que le contrat de l'espace assuré les publie à
// son tour. TestLangagePublie vérifie qu'ils sont encore ceux de Sinistres.

// Franchise est la franchise d'une garantie : fixe, ou proportionnelle avec
// un minimum et un maximum.
type Franchise struct {
	Fixe     int64 `json:"fixe_centimes,omitempty" doc:"Franchise fixe, en centimes"`
	Pourcent int64 `json:"pourcent,omitempty" doc:"Franchise proportionnelle aux dommages"`
	Min      int64 `json:"min_centimes,omitempty"`
	Max      int64 `json:"max_centimes,omitempty"`
}

// Garantie est une garantie du contrat, telle que Contrats la décrit.
type Garantie struct {
	Nature    string    `json:"nature"`
	Franchise Franchise `json:"franchise"`
	Plafond   int64     `json:"plafond_centimes"`
	// Vetuste : la part retirée des dommages pour l'âge des biens, en pour
	// cent (chapitre VIII.7). Absente : aucune.
	Vetuste int64 `json:"vetuste_pourcent,omitempty"`
}

// Contrat est le contrat vu par son assuré.
type Contrat struct {
	Numero    string     `json:"numero" example:"H-1042"`
	Titulaire string     `json:"titulaire"`
	Adresse   string     `json:"adresse"`
	Effet     string     `json:"effet" format:"date"`
	Fin       string     `json:"fin,omitempty" format:"date"`
	Statut    string     `json:"statut"`
	Garanties []Garantie `json:"garanties"`
}

// Sinistre est un dossier vu par son assuré : où il en est, et depuis quand.
type Sinistre struct {
	Numero    string    `json:"numero" example:"S-000001"`
	Nature    string    `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Survenu   string    `json:"survenu_le" format:"date"`
	Etat      string    `json:"etat" enum:"en_expertise,reglement_demande,coordonnees_a_rectifier,regle,sans_indemnite,refuse,annulation_demandee,a_recouvrer"`
	Motif     string    `json:"motif,omitempty" doc:"Pourquoi le dossier est refusé, dans les mots de Sinistres"`
	Indemnite int64     `json:"indemnite_centimes"`
	Depuis    time.Time `json:"depuis" doc:"Date de la dernière étape"`
}

// Espace est la réponse de GET /api/espace/{contrat}.
type Espace struct {
	Contrat   Contrat    `json:"contrat"`
	Sinistres []Sinistre `json:"sinistres" nullable:"true" doc:"null si Sinistres n'a pas répondu, ce qui n'est pas « aucun sinistre »"`
	Partial   bool       `json:"partial" doc:"Vrai si une partie manque"`
	Warnings  []string   `json:"warnings,omitempty" doc:"Ce qui manque, et pourquoi"`
}

// EspaceEntree désigne le contrat.
type EspaceEntree struct {
	Contrat string `path:"contrat" pattern:"^[HA]-[0-9]{4,10}$" example:"H-1042"`
}

// EspaceSortie est l'écran « mon contrat ».
type EspaceSortie struct {
	Body Espace
}

func (c *Composer) espace(ctx context.Context, in *EspaceEntree) (*EspaceSortie, error) {
	numero := in.Contrat
	var (
		ct                     contrat
		ss                     []sinistre
		contratErr, sinistrErr error
	)
	// Les deux appels partent ensemble ; l'échec de l'un n'annule pas l'autre.
	done := make(chan struct{}, 2)
	go func() { contratErr = c.get(ctx, c.contrats, "/"+numero, &ct, false); done <- struct{}{} }()
	go func() {
		sinistrErr = c.get(ctx, c.sinistres, "?contrat="+url.QueryEscape(numero), &ss, true)
		done <- struct{}{}
	}()
	<-done
	<-done
	if contratErr != nil { // sans le contrat, il n'y a pas d'espace
		return nil, c.fail(ctx, contratErr)
	}
	e := Espace{Contrat: Contrat{Numero: ct.Numero, Titulaire: ct.Assure.Nom, Adresse: ct.Bien.Adresse,
		Effet: ct.Effet, Fin: ct.Fin, Statut: ct.Statut, Garanties: ct.Garanties}}
	if e.Contrat.Garanties == nil { // le contrat de l'espace promet un tableau, jamais null
		e.Contrat.Garanties = []Garantie{}
	}
	if sinistrErr != nil {
		c.log.WarnContext(ctx, "partial espace", "contrat", numero, "err", sinistrErr)
		e.Partial = true
		e.Warnings = []string{public(sinistrErr)}
	} else {
		e.Sinistres = []Sinistre{}
		for _, s := range ss {
			e.Sinistres = append(e.Sinistres, versSinistre(s))
		}
	}
	return &EspaceSortie{Body: e}, nil
}

func versSinistre(s sinistre) Sinistre {
	v := Sinistre{Numero: s.Numero, Nature: s.Nature, Survenu: s.Survenu, Etat: s.Etat, Motif: s.Motif, Indemnite: s.Indemnite}
	if n := len(s.Historique); n > 0 {
		v.Depuis = s.Historique[n-1].Le
	}
	return v
}

// Declaration est ce que l'assuré saisit ; le contrat vient du chemin. Un
// champ de plus (un autre contrat, glissé dans la saisie) est refusé.
type Declaration struct {
	Nature      string `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Survenu     string `json:"survenu_le" format:"date" example:"2026-03-14"`
	Description string `json:"description,omitempty" maxLength:"2000"`
	IBAN        string `json:"iban" example:"FR76 3000 6000 0112 3456 7890 189"`
}

// DeclarerEntree est la déclaration, et sa clé d'idempotence.
type DeclarerEntree struct {
	Contrat string `path:"contrat" pattern:"^[HA]-[0-9]{4,10}$" example:"H-1042"`
	// La clé que l'application tire pour chaque déclaration (un UUID),
	// relayée à Sinistres, qui la retient avec le dossier.
	Cle  string `header:"Idempotency-Key" pattern:"^[A-Za-z0-9_-]{8,64}$" doc:"La même déclaration renvoyée sous la même clé rend le même dossier"`
	Body Declaration
}

// DeclarerSortie est le dossier ouvert ; Rejouee dit qu'il l'avait été par
// un premier envoi sous la même clé.
type DeclarerSortie struct {
	Rejouee string `header:"Idempotent-Replayed" doc:"true si la déclaration avait déjà été traitée sous cette clé"`
	Body    Sinistre
}

func (c *Composer) declarer(ctx context.Context, in *DeclarerEntree) (*DeclarerSortie, error) {
	body, _ := json.Marshal(struct {
		Contrat string `json:"contrat"`
		Declaration
	}{in.Contrat, in.Body})
	ctx, cancel := context.WithTimeout(ctx, c.sinistres.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.sinistres.URL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, c.fail(ctx, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if in.Cle != "" {
		req.Header.Set("Idempotency-Key", in.Cle)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, c.fail(ctx, callFailed(c.sinistres, err))
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusCreated:
		var s sinistre
		if err := json.NewDecoder(resp.Body).Decode(&s); err != nil {
			return nil, c.fail(ctx, &callError{backend: c.sinistres.Name, err: fmt.Errorf("invalid response: %w", err)})
		}
		out := &DeclarerSortie{Body: versSinistre(s)}
		if resp.Header.Get("Idempotent-Replayed") == "true" {
			out.Rejouee = "true"
		}
		return out, nil
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		// Le refus du métier (IBAN invalide, déclaration dans le futur) est
		// la réponse de Sinistres : son type, son titre et son détail passent
		// tels quels, et l'écran les affiche.
		p := &huma.ErrorModel{}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(p); err != nil {
			return nil, c.fail(ctx, &callError{backend: c.sinistres.Name, err: fmt.Errorf("invalid problem: %w", err)})
		}
		p.Status = resp.StatusCode
		p.Instance = ""
		return nil, p
	default:
		return nil, c.fail(ctx, &callError{backend: c.sinistres.Name, code: resp.StatusCode})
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
func (c *Composer) fail(ctx context.Context, err error) error {
	var ce *callError
	if errors.As(err, &ce) && ce.code == http.StatusNotFound {
		return huma.Error404NotFound("not found")
	}
	c.log.WarnContext(ctx, "composition failed", "err", err)
	if errors.As(err, &ce) && ce.timeout != 0 {
		return huma.Error504GatewayTimeout(public(err))
	}
	return huma.Error502BadGateway(public(err))
}

// RectifierEntree : le nouvel IBAN d'un dossier du contrat.
type RectifierEntree struct {
	Contrat string `path:"contrat" pattern:"^[HA]-[0-9]{4,10}$" example:"H-1042"`
	Numero  string `path:"numero" pattern:"^S-[0-9]{6,10}$" example:"S-000001"`
	Body    struct {
		IBAN string `json:"iban" example:"FR76 3000 6000 0112 3456 7890 189"`
	}
}

// RectifierSortie est le dossier, avec son nouvel état.
type RectifierSortie struct {
	Body Sinistre
}

// rectifier relaie le nouvel IBAN à Sinistres, après avoir vérifié que le
// dossier est bien un dossier du contrat de l'adresse : l'écran ne mélange
// pas deux contrats. Qui peut changer l'IBAN, c'est Sinistres qui le dit.
func (c *Composer) rectifier(ctx context.Context, in *RectifierEntree) (*RectifierSortie, error) {
	ctx, cancel := context.WithTimeout(ctx, c.sinistres.Timeout)
	defer cancel()
	dossier := c.sinistres.URL.JoinPath(in.Numero)
	var s sinistre
	if err := c.relayer(ctx, http.MethodGet, dossier.String(), nil, &s); err != nil {
		return nil, err
	}
	if s.Contrat != in.Contrat {
		return nil, huma.Error404NotFound("sinistre introuvable")
	}
	body, _ := json.Marshal(in.Body)
	if err := c.relayer(ctx, http.MethodPut, dossier.JoinPath("coordonnees").String(), body, &s); err != nil {
		return nil, err
	}
	return &RectifierSortie{Body: versSinistre(s)}, nil
}

// relayer appelle Sinistres et décode la réponse dans out ; un refus (4xx)
// est rendu tel quel, comme pour la déclaration.
func (c *Composer) relayer(ctx context.Context, method, url string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return c.fail(ctx, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return c.fail(ctx, callFailed(c.sinistres, err))
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK:
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return c.fail(ctx, &callError{backend: c.sinistres.Name, err: fmt.Errorf("invalid response: %w", err)})
		}
		return nil
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		p := &huma.ErrorModel{}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(p); err != nil {
			return c.fail(ctx, &callError{backend: c.sinistres.Name, err: fmt.Errorf("invalid problem: %w", err)})
		}
		p.Status = resp.StatusCode
		p.Instance = ""
		return p
	default:
		return c.fail(ctx, &callError{backend: c.sinistres.Name, code: resp.StatusCode})
	}
}
