// Package httpapi expose les cas d'usage en HTTP avec Huma : les routes, les
// DTO et la traduction des erreurs en réponses RFC 9457. Le contrat OpenAPI
// 3.1 est généré à partir de ces types.
package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

// APIVersion est la version du contrat HTTP.
const APIVersion = "1.0.0"

// CouvertureService est ce dont l'API a besoin : app.CouvertureService le
// satisfait.
type CouvertureService interface {
	Lire(ctx context.Context, contrat string) (*couverture.Couverture, error)
	Verifier(ctx context.Context, contrat string, n couverture.Nature, jour time.Time) (couverture.Garantie, error)
}

// erreurHuma est le constructeur d'erreurs d'origine de Huma.
var erreurHuma = huma.NewError

func erreur(status int, msg string, errs ...error) huma.StatusError {
	if msg == "validation failed" {
		msg = "demande invalide"
	}
	return erreurHuma(status, msg, errs...)
}

// New enregistre l'API sur mux.
func New(mux *http.ServeMux, couvertures CouvertureService, sinistres SinistreService, tableau app.LectureTableau, log *slog.Logger, opts ...Option) huma.API {
	cfg := huma.DefaultConfig("API Sinistres", APIVersion)
	cfg.Info.Description = "Les couvertures des contrats, vues de Sinistres : tenues à jour par les événements de Contrats, " +
		"elles répondent sans interroger Contrats. Les sinistres : déclaration, expertise, et règlement par Indemnisation. " +
		"Le tableau de bord : un modèle de lecture, tenu à jour par le journal des sinistres."
	huma.NewError = erreur
	api := humago.New(mux, cfg)
	h := handlers{couvertures: couvertures, sinistres: sinistres, tableau: tableau, log: log}
	for _, o := range opts {
		o(&h)
	}
	h.register(api)
	h.registerSinistres(api)
	h.registerTableau(api)
	return api
}
