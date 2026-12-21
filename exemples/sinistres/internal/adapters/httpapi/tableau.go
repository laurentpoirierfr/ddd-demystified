package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// Le côté lecture : le tableau de bord du gestionnaire. Les routes lisent
// le modèle de lecture tel quel, sans passer par les cas d'usage.

// CompteurCorps est une case du tableau : une nature, un état.
type CompteurCorps struct {
	Nature     string `json:"nature" example:"degat-des-eaux"`
	Etat       string `json:"etat" example:"reglement_demande"`
	Nombre     int64  `json:"nombre"`
	Indemnites int64  `json:"indemnites_centimes"`
}

// DossierTableauCorps est un dossier du tableau.
type DossierTableauCorps struct {
	Numero         string    `json:"numero" example:"S-000001"`
	Contrat        string    `json:"contrat"`
	Nature         string    `json:"nature"`
	Etat           string    `json:"etat"`
	DeclareLe      time.Time `json:"declare_le"`
	DerniereAction time.Time `json:"derniere_action"`
	Indemnite      int64     `json:"indemnite_centimes"`
}

// TableauSortie est le tableau de bord.
type TableauSortie struct {
	Body struct {
		AJourAu    *time.Time            `json:"a_jour_au" doc:"Date du dernier événement appliqué ; null si aucun"`
		Evenements int64                 `json:"evenements" doc:"Événements appliqués depuis la dernière reconstruction"`
		Compteurs  []CompteurCorps       `json:"compteurs"`
		Escalades  []DossierTableauCorps `json:"escalades" doc:"Dossiers ouverts confiés à un gestionnaire senior, les plus anciens d'abord"`
	}
}

// DelaiCorps est le délai moyen d'expertise d'un mois.
type DelaiCorps struct {
	Mois     string  `json:"mois" example:"2026-03"`
	Dossiers int64   `json:"dossiers"`
	Jours    float64 `json:"jours"`
}

// DelaisSortie liste les délais d'expertise par mois de déclaration.
type DelaisSortie struct {
	Body []DelaiCorps
}

func (h handlers) registerTableau(api huma.API) {
	tags := []string{"tableau de bord"}
	huma.Register(api, huma.Operation{OperationID: "lire-tableau", Method: http.MethodGet, Path: "/v1/tableau",
		Summary: "Le tableau de bord des sinistres", Tags: tags,
		Description: "Lu dans le modèle de lecture, tenu à jour par le journal des sinistres : il peut avoir un peu de retard, " +
			"et le dit (a_jour_au)."}, h.lireTableau)
	huma.Register(api, huma.Operation{OperationID: "lire-delais-expertise", Method: http.MethodGet, Path: "/v1/tableau/delais-expertise",
		Summary: "Le délai moyen d'expertise, par mois de déclaration", Tags: tags}, h.lireDelais)
}

func (h handlers) lireTableau(ctx context.Context, _ *struct{}) (*TableauSortie, error) {
	if err := h.piloter(ctx); err != nil {
		return nil, err
	}
	t, err := h.tableau.Tableau(ctx)
	if err != nil {
		h.log.ErrorContext(ctx, "tableau", "err", err)
		return nil, huma.Error500InternalServerError("erreur interne")
	}
	out := &TableauSortie{}
	if !t.AJourAu.IsZero() {
		out.Body.AJourAu = &t.AJourAu
	}
	out.Body.Evenements = t.Evenements
	out.Body.Compteurs = make([]CompteurCorps, 0, len(t.Compteurs))
	for _, c := range t.Compteurs {
		out.Body.Compteurs = append(out.Body.Compteurs, CompteurCorps{Nature: c.Nature, Etat: c.Etat, Nombre: c.Nombre,
			Indemnites: c.Indemnites.EnCentimes()})
	}
	out.Body.Escalades = make([]DossierTableauCorps, 0, len(t.Escalades))
	for _, d := range t.Escalades {
		out.Body.Escalades = append(out.Body.Escalades, DossierTableauCorps{Numero: d.Numero, Contrat: d.Contrat, Nature: d.Nature,
			Etat: d.Etat, DeclareLe: d.DeclareLe, DerniereAction: d.DerniereAction, Indemnite: d.Indemnite.EnCentimes()})
	}
	return out, nil
}

func (h handlers) lireDelais(ctx context.Context, _ *struct{}) (*DelaisSortie, error) {
	if err := h.piloter(ctx); err != nil {
		return nil, err
	}
	ds, err := h.tableau.DelaisExpertise(ctx)
	if err != nil {
		h.log.ErrorContext(ctx, "délais d'expertise", "err", err)
		return nil, huma.Error500InternalServerError("erreur interne")
	}
	out := &DelaisSortie{Body: make([]DelaiCorps, 0, len(ds))}
	for _, d := range ds {
		out.Body = append(out.Body, DelaiCorps{Mois: d.Mois.Format("2006-01"), Dossiers: d.Dossiers, Jours: d.Jours})
	}
	return out, nil
}
