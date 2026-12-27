// Package httpapi expose les cas d'usage en HTTP avec Huma : les routes, les
// DTO (structures d'entrée et de sortie) et la traduction des erreurs du
// domaine en réponses RFC 9457 (application/problem+json). Le contrat OpenAPI
// 3.1 est généré à partir de ces types.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// APIVersion est la version du contrat HTTP, distincte de celle du binaire :
// elle ne change qu'avec le contrat.
const APIVersion = "1.0.0"

// ContratService est ce dont l'API a besoin : app.ContratService le
// satisfait.
type ContratService interface {
	Souscrire(ctx context.Context, cmd app.Souscription) (*contrat.Contrat, error)
	Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error)
	Lister(ctx context.Context, f app.Filtre) (app.Page, error)
	Modifier(ctx context.Context, n contrat.Numero, attendue *int, cmd app.Commande) (*contrat.Contrat, error)
	Couverture(ctx context.Context, n contrat.Numero, jour, connuLe time.Time) (contrat.Version, time.Time, error)
}

// TypeRegle préfixe le type (RFC 9457) d'un refus par une règle du contrat :
// urn:contrats:regle:plafond-superieur.
const TypeRegle = "urn:contrats:regle:"

// erreurHuma est le constructeur d'erreurs d'origine de Huma.
var erreurHuma = huma.NewError

// erreur traduit le message des refus du schéma, pour qu'ils ressemblent à
// ceux du domaine.
func erreur(status int, msg string, errs ...error) huma.StatusError {
	if msg == "validation failed" {
		msg = "demande invalide"
	}
	return erreurHuma(status, msg, errs...)
}

// New enregistre l'API sur mux : les routes /v1/…, le contrat (/openapi.json,
// /openapi.yaml) et sa documentation (/docs).
func New(mux *http.ServeMux, contrats ContratService, log *slog.Logger) huma.API {
	cfg := huma.DefaultConfig("API Contrats", APIVersion)
	cfg.Info.Description = "Souscrire, consulter et faire évoluer les contrats d'assurance habitation. " +
		"Chaque route de modification est une commande du métier ; chacune publie un événement (contrat.*.v1)."
	huma.NewError = erreur
	api := humago.New(mux, cfg)
	h := handlers{contrats: contrats, log: log}
	h.register(api)
	return api
}
