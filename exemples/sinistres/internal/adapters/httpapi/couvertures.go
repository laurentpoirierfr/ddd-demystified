package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
)

type handlers struct {
	couvertures CouvertureService
	sinistres   SinistreService
	tableau     app.LectureTableau
	log         *slog.Logger
	autoriser   bool
}

func (h handlers) register(api huma.API) {
	huma.Register(api, huma.Operation{OperationID: "lire-couverture", Method: http.MethodGet,
		Path: "/v1/couvertures/{contrat}", Summary: "Lire la couverture d'un contrat", Tags: []string{"couvertures"}}, h.lire)
	huma.Register(api, huma.Operation{OperationID: "verifier-couverture", Method: http.MethodGet,
		Path: "/v1/couvertures/{contrat}/verification", Summary: "Ce dommage est-il couvert ?", Tags: []string{"couvertures"},
		Description: "Répond oui ou non, et pourquoi ; 404 si Sinistres ne connaît pas (encore) le contrat."}, h.verifier)
}

func (h handlers) lire(ctx context.Context, in *ContratEntree) (*CouvertureSortie, error) {
	if err := h.piloter(ctx); err != nil {
		return nil, err
	}
	c, err := h.couvertures.Lire(ctx, in.Contrat)
	if err != nil {
		return nil, h.probleme(ctx, err)
	}
	return &CouvertureSortie{Body: versCorps(c)}, nil
}

func (h handlers) verifier(ctx context.Context, in *VerifierEntree) (*VerificationSortie, error) {
	if err := h.piloter(ctx); err != nil {
		return nil, err
	}
	jour, err := time.Parse(formatJour, in.Date)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("demande invalide",
			&huma.ErrorDetail{Location: "query.date", Message: "date AAAA-MM-JJ attendue"})
	}
	g, err := h.couvertures.Verifier(ctx, in.Contrat, couverture.Nature(in.Nature), jour)
	out := &VerificationSortie{}
	switch {
	case err == nil:
		corps := versGarantie(g)
		out.Body.Couvert, out.Body.Garantie = true, &corps
	case errors.Is(err, couverture.ErrHorsPeriode), errors.Is(err, couverture.ErrNonCouverte):
		out.Body.Motif = err.Error()
	default:
		return nil, h.probleme(ctx, err)
	}
	return out, nil
}

func (h handlers) probleme(ctx context.Context, err error) error {
	if errors.Is(err, app.ErrIntrouvable) {
		return huma.Error404NotFound("contrat inconnu de Sinistres")
	}
	h.log.ErrorContext(ctx, "requête en échec", "err", err)
	return huma.Error500InternalServerError("erreur interne")
}
