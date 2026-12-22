// Package httpapi expose le menu : GET /v1/menu/{application}.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/jeton"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/menu"
)

// APIVersion est la version du contrat de l'API.
const APIVersion = "1.0.0"

// Entrees lit les entrées d'une application.
type Entrees interface {
	De(ctx context.Context, application string) ([]menu.Entree, error)
}

// Lecteur lit le jeton d'un appel.
type Lecteur interface {
	Lire(ctx context.Context, authorization string) (jeton.Personne, error)
}

type menuInput struct {
	Application   string `path:"application" pattern:"^[a-z][a-z0-9-]{0,30}$" doc:"L'application dont on veut le menu" example:"espace"`
	Authorization string `header:"Authorization" doc:"Bearer, le jeton d'accès de la personne ; sans en-tête, le menu de l'anonyme"`
}

// EntreeDTO est une entrée du menu, telle que l'écran l'affiche.
type EntreeDTO struct {
	Chemin  string `json:"chemin" doc:"Chemin dans l'application, ou adresse complète si externe" example:"/contrats"`
	Libelle string `json:"libelle" example:"Mes contrats"`
	Externe bool   `json:"externe" doc:"Vrai : un lien vers une autre application"`
}

type menuOutput struct {
	CacheControl string `header:"Cache-Control"`
	Vary         string `header:"Vary"`
	Body         struct {
		Profils []menu.Profil `json:"profils" doc:"Les profils sous lesquels la personne est vue" example:"[\"authentifie\",\"assure\"]"`
		Entrees []EntreeDTO   `json:"entrees"`
	}
}

// New enregistre l'API sur mux.
func New(mux *http.ServeMux, entrees Entrees, lecteur Lecteur, log *slog.Logger) huma.API {
	cfg := huma.DefaultConfig("API du menu", APIVersion)
	cfg.Info.Description = "Le menu d'une application selon le profil de la personne (chapitre VII.7). " +
		"Le menu ne protège rien : chaque service revérifie à l'appel."
	api := humago.New(mux, cfg)
	huma.Register(api, huma.Operation{
		OperationID: "lire-menu", Method: http.MethodGet, Path: "/v1/menu/{application}",
		Summary: "Lire le menu", Tags: []string{"menu"},
		Errors: []int{http.StatusUnauthorized, http.StatusNotFound},
	}, func(ctx context.Context, in *menuInput) (*menuOutput, error) {
		p, err := lecteur.Lire(ctx, in.Authorization)
		if err != nil {
			// Un jeton présent mais faux n'est pas un anonyme : refuser, sans
			// dire pourquoi (le journal le dit).
			log.InfoContext(ctx, "token refused", "err", err)
			return nil, huma.Error401Unauthorized("invalid access token")
		}
		es, err := entrees.De(ctx, in.Application)
		if err != nil {
			log.ErrorContext(ctx, "menu read failed", "err", err)
			return nil, huma.Error500InternalServerError("menu unavailable")
		}
		if len(es) == 0 {
			return nil, huma.Error404NotFound("unknown application")
		}
		profils := menu.DesRoles(p.Connecte, p.Roles)
		out := &menuOutput{CacheControl: "private, no-store", Vary: "Authorization"}
		out.Body.Profils = profils
		out.Body.Entrees = []EntreeDTO{}
		for _, e := range menu.Composer(es, profils) {
			out.Body.Entrees = append(out.Body.Entrees, EntreeDTO{Chemin: e.Chemin, Libelle: e.Libelle, Externe: e.Externe})
		}
		return out, nil
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return api
}
