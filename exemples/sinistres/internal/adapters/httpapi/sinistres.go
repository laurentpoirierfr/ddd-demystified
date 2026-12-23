package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/acces"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// SinistreService est ce dont l'API a besoin pour les sinistres :
// app.SinistreService le satisfait.
type SinistreService interface {
	Declarer(ctx context.Context, d app.NouvelleDeclaration) (*sinistre.Sinistre, error)
	DeclarerUneFois(ctx context.Context, cle string, d app.NouvelleDeclaration) (*sinistre.Sinistre, bool, error)
	Expertiser(ctx context.Context, numero string, dommages valeur.Montant) (*sinistre.Sinistre, error)
	RectifierCoordonnees(ctx context.Context, numero, iban string) (*sinistre.Sinistre, error)
	Missionner(ctx context.Context, numero, expert string) (*sinistre.Sinistre, error)
	Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error)
	DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error)
}

// DuContratEntree filtre les sinistres par contrat.
type DuContratEntree struct {
	Contrat string `query:"contrat" required:"true" pattern:"^[HA]-[0-9]{4,10}$" doc:"Numéro du contrat" example:"H-1042"`
}

// ListeSortie est une liste de sinistres.
type ListeSortie struct {
	Body struct {
		Items []SinistreCorps `json:"items"`
	}
}

// SinistreEntree désigne un sinistre.
type SinistreEntree struct {
	Numero string `path:"numero" pattern:"^S-[0-9]{6,10}$" doc:"Numéro du sinistre" example:"S-000001"`
}

// DeclarerEntree est la déclaration de l'assuré.
type DeclarerEntree struct {
	Cle  string `header:"Idempotency-Key" pattern:"^[A-Za-z0-9_-]{8,64}$" doc:"Clé choisie par le client : la même déclaration rejouée avec la même clé rend le même dossier"`
	Body struct {
		Contrat     string `json:"contrat" pattern:"^[HA]-[0-9]{4,10}$" example:"H-1042"`
		Nature      string `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
		Survenu     string `json:"survenu_le" format:"date" example:"2026-03-14"`
		Description string `json:"description,omitempty" maxLength:"2000"`
		IBAN        string `json:"iban" doc:"Le compte où verser l'indemnité" example:"FR76 3000 6000 0112 3456 7890 189"`
	}
}

// ExpertiseEntree est le rapport de l'expert.
type ExpertiseEntree struct {
	SinistreEntree
	Body struct {
		Dommages int64 `json:"dommages_centimes" minimum:"0" doc:"Montant des dommages constatés"`
	}
}

// MissionEntree désigne l'expert à qui confier le dossier.
type MissionEntree struct {
	SinistreEntree
	Body struct {
		Expert string `json:"expert" minLength:"1" maxLength:"64" doc:"Identifiant de l'expert" example:"roussel"`
	}
}

// CoordonneesEntree porte un nouvel IBAN.
type CoordonneesEntree struct {
	SinistreEntree
	Body struct {
		IBAN string `json:"iban"`
	}
}

// SinistreCorps est un dossier de sinistre, et l'état de sa saga.
type SinistreCorps struct {
	Numero     string            `json:"numero" example:"S-000001"`
	Contrat    string            `json:"contrat"`
	Nature     string            `json:"nature" enum:"incendie,degat-des-eaux,vol,bris-de-glace,catastrophe-naturelle,dommages-electriques"`
	Survenu    string            `json:"survenu_le" format:"date"`
	Etat       string            `json:"etat" enum:"en_expertise,reglement_demande,coordonnees_a_rectifier,regle,sans_indemnite,refuse,annulation_demandee,a_recouvrer"`
	Motif      string            `json:"motif,omitempty"`
	Indemnite  int64             `json:"indemnite_centimes"`
	IBAN       string            `json:"iban" doc:"Masqué : seuls les quatre premiers et les quatre derniers caractères"`
	Escalade   bool              `json:"escalade" doc:"Confié à un gestionnaire senior"`
	Expert     string            `json:"expert,omitempty" doc:"L'expert missionné sur le dossier"`
	Historique []ChangementCorps `json:"historique"`
	Version    int               `json:"version"`
}

// SinistreSortie est la réponse des routes de sinistres.
type SinistreSortie struct {
	Body SinistreCorps
}

// DeclarationSortie est le dossier ouvert ; Rejouee dit qu'il l'avait été
// par une première demande sous la même clé.
type DeclarationSortie struct {
	Rejouee string `header:"Idempotent-Replayed" doc:"true si la déclaration avait déjà été traitée sous cette clé"`
	Body    SinistreCorps
}

func versSinistre(s *sinistre.Sinistre) SinistreCorps {
	b := SinistreCorps{Numero: s.Numero(), Contrat: s.Contrat(), Nature: string(s.Nature()), Survenu: s.Survenu().Format(formatJour),
		Etat: string(s.Etat()), Motif: s.Motif(), Indemnite: s.Indemnite().EnCentimes(), IBAN: s.IBAN().Masque(),
		Escalade: s.Escalade(), Expert: s.Expert(), Version: s.Version()}
	for _, t := range s.Historique() {
		b.Historique = append(b.Historique, ChangementCorps{Le: t.Le, Quoi: t.Quoi})
	}
	return b
}

func (h handlers) registerSinistres(api huma.API) {
	tags := []string{"sinistres"}
	huma.Register(api, huma.Operation{OperationID: "declarer-sinistre", Method: http.MethodPost, Path: "/v1/sinistres",
		Summary: "Déclarer un sinistre", Tags: tags, DefaultStatus: http.StatusCreated,
		Description: "Ouvre le dossier ; un sinistre que le contrat ne couvre pas est créé refusé, avec son motif."}, h.declarer)
	huma.Register(api, huma.Operation{OperationID: "lister-sinistres", Method: http.MethodGet, Path: "/v1/sinistres",
		Summary: "Les sinistres d'un contrat", Tags: tags}, h.lister)
	huma.Register(api, huma.Operation{OperationID: "lire-sinistre", Method: http.MethodGet, Path: "/v1/sinistres/{numero}",
		Summary: "Lire un sinistre et l'état de son règlement", Tags: tags}, h.lireSinistre)
	huma.Register(api, huma.Operation{OperationID: "missionner-expert", Method: http.MethodPost, Path: "/v1/sinistres/{numero}/mission",
		Summary: "Confier l'expertise à un expert", Tags: tags,
		Description: "Seul l'expert missionné pourra chiffrer les dommages ; un nouvel ordre remplace le précédent."}, h.missionner)
	huma.Register(api, huma.Operation{OperationID: "expertiser-sinistre", Method: http.MethodPost, Path: "/v1/sinistres/{numero}/expertise",
		Summary: "Enregistrer le rapport de l'expert", Tags: tags,
		Description: "Chiffre l'indemnité (franchise, puis plafond) et demande son règlement à Indemnisation."}, h.expertiser)
	huma.Register(api, huma.Operation{OperationID: "rectifier-coordonnees", Method: http.MethodPut, Path: "/v1/sinistres/{numero}/coordonnees",
		Summary: "Rectifier l'IBAN après un rejet de la banque", Tags: tags}, h.rectifier)
}

func (h handlers) declarer(ctx context.Context, in *DeclarerEntree) (*DeclarationSortie, error) {
	jour, err := time.Parse(formatJour, in.Body.Survenu)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("demande invalide", &huma.ErrorDetail{Location: "body.survenu_le", Message: "date AAAA-MM-JJ attendue"})
	}
	d := app.NouvelleDeclaration{Contrat: in.Body.Contrat, Nature: couverture.Nature(in.Body.Nature),
		Survenu: jour, Description: in.Body.Description, IBAN: in.Body.IBAN}
	var (
		s       *sinistre.Sinistre
		rejouee bool
	)
	if in.Cle == "" {
		s, err = h.sinistres.Declarer(ctx, d)
	} else {
		s, rejouee, err = h.sinistres.DeclarerUneFois(ctx, in.Cle, d)
	}
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	out := &DeclarationSortie{Body: versSinistre(s)}
	if rejouee {
		out.Rejouee = "true"
	}
	return out, nil
}

func (h handlers) lister(ctx context.Context, in *DuContratEntree) (*ListeSortie, error) {
	ss, err := h.sinistres.DuContrat(ctx, in.Contrat)
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	out := &ListeSortie{}
	out.Body.Items = []SinistreCorps{}
	for _, s := range ss {
		out.Body.Items = append(out.Body.Items, versSinistre(s))
	}
	return out, nil
}

func (h handlers) lireSinistre(ctx context.Context, in *SinistreEntree) (*SinistreSortie, error) {
	s, err := h.sinistres.Lire(ctx, in.Numero)
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	return &SinistreSortie{Body: versSinistre(s)}, nil
}

func (h handlers) expertiser(ctx context.Context, in *ExpertiseEntree) (*SinistreSortie, error) {
	d, err := valeur.Centimes(in.Body.Dommages)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity(err.Error())
	}
	s, err := h.sinistres.Expertiser(ctx, in.Numero, d)
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	return &SinistreSortie{Body: versSinistre(s)}, nil
}

func (h handlers) missionner(ctx context.Context, in *MissionEntree) (*SinistreSortie, error) {
	s, err := h.sinistres.Missionner(ctx, in.Numero, in.Body.Expert)
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	return &SinistreSortie{Body: versSinistre(s)}, nil
}

func (h handlers) rectifier(ctx context.Context, in *CoordonneesEntree) (*SinistreSortie, error) {
	s, err := h.sinistres.RectifierCoordonnees(ctx, in.Numero, in.Body.IBAN)
	if err != nil {
		return nil, h.problemeSinistre(ctx, err)
	}
	return &SinistreSortie{Body: versSinistre(s)}, nil
}

// TypeRegle préfixe le type (RFC 9457) d'un refus par une règle de
// Sinistres : urn:sinistres:regle:iban-invalide. Le type nomme la règle,
// pour l'écran ; errors[].location nomme le champ en cause ; le détail
// s'adresse à la personne.
const TypeRegle = "urn:sinistres:regle:"

// refusDeclaration : les règles qu'une déclaration peut enfreindre, avec le
// champ en cause.
var refusDeclaration = []struct {
	err      error
	code     string
	location string
}{
	{valeur.ErrIBANInvalide, "iban-invalide", "body.iban"},
	{sinistre.ErrIBANManquant, "iban-manquant", "body.iban"},
	{sinistre.ErrSurvenuFutur, "survenu-dans-le-futur", "body.survenu_le"},
	{app.ErrCleReutilisee, "cle-reutilisee", "header.Idempotency-Key"},
	{sinistre.ErrDeclaration, "declaration-invalide", "body"},
}

func (h handlers) problemeSinistre(ctx context.Context, err error) error {
	for _, r := range refusDeclaration {
		if errors.Is(err, r.err) {
			return &huma.ErrorModel{Type: TypeRegle + r.code, Title: "Déclaration refusée", Status: http.StatusUnprocessableEntity,
				Detail: err.Error(), Errors: []*huma.ErrorDetail{{Location: r.location, Message: err.Error()}}}
		}
	}
	switch {
	case errors.Is(err, acces.ErrRefuse):
		var r acces.Refus
		motif := "geste refusé"
		if errors.As(err, &r) {
			motif = r.Motif
		}
		return huma.Error403Forbidden(motif)
	case errors.Is(err, sinistre.ErrMission):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, sinistre.ErrEtat), errors.Is(err, app.ErrConflit):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, app.ErrIntrouvable):
		return huma.Error404NotFound(err.Error())
	}
	h.log.ErrorContext(ctx, "requête en échec", "err", err)
	return huma.Error500InternalServerError("erreur interne")
}
