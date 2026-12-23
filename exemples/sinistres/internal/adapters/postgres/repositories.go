package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// document est la forme JSON d'une couverture en base. Elle appartient à
// l'adaptateur : le domaine ne porte aucune étiquette JSON. Les montants
// sont en centimes, les jours au format ISO.
type document struct {
	Courriel    string          `json:"courriel"`
	Adresse     string          `json:"adresse"`
	Effet       string          `json:"effet"`
	Fin         string          `json:"fin,omitempty"`
	Garanties   []garantieDoc   `json:"garanties"`
	Changements []changementDoc `json:"changements"`
}

type garantieDoc struct {
	Nature       string `json:"nature"`
	FixeCentimes int64  `json:"fixe_centimes,omitempty"`
	Pourcent     int64  `json:"pourcent,omitempty"`
	MinCentimes  int64  `json:"min_centimes,omitempty"`
	MaxCentimes  int64  `json:"max_centimes,omitempty"`
	Plafond      int64  `json:"plafond_centimes"`
	// Vetuste : ajoutée au chapitre VIII.7. Un document écrit avant reste
	// lisible (zéro) ; un pod de l'ancienne version qui réécrirait un
	// document la perdrait, d'où l'ordre de déploiement du chapitre.
	Vetuste int64 `json:"vetuste_pourcent,omitempty"`
}

type changementDoc struct {
	Le   time.Time `json:"le"`
	Quoi string    `json:"quoi"`
}

const formatJour = "2006-01-02"

func versGarantieDoc(g couverture.Garantie) garantieDoc {
	fixe, pc, mn, mx := g.Franchise.Parametres()
	return garantieDoc{Nature: string(g.Nature), FixeCentimes: fixe.EnCentimes(), Pourcent: pc,
		MinCentimes: mn.EnCentimes(), MaxCentimes: mx.EnCentimes(), Plafond: g.Plafond.EnCentimes(), Vetuste: g.Vetuste}
}

func depuisGarantieDoc(g garantieDoc) (couverture.Garantie, error) {
	centimes := func(c int64) valeur.Montant { m, _ := valeur.Centimes(c); return m }
	f := valeur.FranchiseFixe(centimes(g.FixeCentimes))
	if g.Pourcent != 0 {
		var err error
		if f, err = valeur.FranchiseProportionnelle(g.Pourcent, centimes(g.MinCentimes), centimes(g.MaxCentimes)); err != nil {
			return couverture.Garantie{}, err
		}
	}
	return couverture.Garantie{Nature: couverture.Nature(g.Nature), Franchise: f, Plafond: centimes(g.Plafond), Vetuste: g.Vetuste}, nil
}

func versDocument(ctx context.Context, p donnees, e couverture.Etat) ([]byte, error) {
	if err := p.sceller(ctx, e.Contrat, &e.Courriel); err != nil {
		return nil, err
	}
	if err := p.sceller(ctx, e.Contrat, &e.Adresse); err != nil {
		return nil, err
	}
	d := document{Courriel: e.Courriel, Adresse: e.Adresse, Effet: e.Periode.Debut().Format(formatJour),
		Garanties: make([]garantieDoc, len(e.Garanties)), Changements: make([]changementDoc, len(e.Changements))}
	if fin, close := e.Periode.Fin(); close {
		d.Fin = fin.Format(formatJour)
	}
	for i, g := range e.Garanties {
		d.Garanties[i] = versGarantieDoc(g)
	}
	for i, c := range e.Changements {
		d.Changements[i] = changementDoc{Le: c.Le, Quoi: c.Quoi}
	}
	return json.Marshal(d)
}

func depuisDocument(ctx context.Context, p donnees, contrat string, version int32, b []byte) (*couverture.Couverture, error) {
	var d document
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("couverture %s : document illisible : %w", contrat, err)
	}
	if err := p.ouvrir(ctx, contrat, &d.Courriel); err != nil {
		return nil, err
	}
	if err := p.ouvrir(ctx, contrat, &d.Adresse); err != nil {
		return nil, err
	}
	effet, err := time.Parse(formatJour, d.Effet)
	if err != nil {
		return nil, err
	}
	periode := valeur.NouvellePeriode(effet)
	if d.Fin != "" {
		fin, err := time.Parse(formatJour, d.Fin)
		if err != nil {
			return nil, err
		}
		if periode, err = valeur.PeriodeDu(effet, fin); err != nil {
			return nil, err
		}
	}
	e := couverture.Etat{Contrat: contrat, Courriel: d.Courriel, Adresse: d.Adresse, Periode: periode, Version: int(version)}
	for _, d := range d.Garanties {
		g, err := depuisGarantieDoc(d)
		if err != nil {
			return nil, err
		}
		e.Garanties = append(e.Garanties, g)
	}
	for _, c := range d.Changements {
		e.Changements = append(e.Changements, couverture.Changement{Le: c.Le, Quoi: c.Quoi})
	}
	return couverture.Reconstituer(e), nil
}

type couvertureRepository struct {
	q *db.Queries
	p donnees
}

func (r couvertureRepository) Creer(ctx context.Context, c *couverture.Couverture) error {
	doc, err := versDocument(ctx, r.p, c.Etat())
	if err != nil {
		return err
	}
	n, err := r.q.CreerCouverture(ctx, db.CreerCouvertureParams{Contrat: c.Contrat(), Document: doc})
	if err != nil {
		return fmt.Errorf("créer la couverture %s : %w", c.Contrat(), err)
	}
	if n == 0 {
		return fmt.Errorf("couverture %s : %w", c.Contrat(), app.ErrDejaExistant)
	}
	return nil
}

func (r couvertureRepository) Lire(ctx context.Context, contrat string) (*couverture.Couverture, error) {
	l, err := r.q.LireCouverture(ctx, contrat)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("couverture %s : %w", contrat, app.ErrIntrouvable)
	}
	if err != nil {
		return nil, fmt.Errorf("lire la couverture %s : %w", contrat, err)
	}
	return depuisDocument(ctx, r.p, l.Contrat, l.Version, l.Document)
}

func (r couvertureRepository) Enregistrer(ctx context.Context, c *couverture.Couverture) error {
	doc, err := versDocument(ctx, r.p, c.Etat())
	if err != nil {
		return err
	}
	n, err := r.q.EnregistrerCouverture(ctx, db.EnregistrerCouvertureParams{Contrat: c.Contrat(), Document: doc, Version: int32(c.Version())})
	if err != nil {
		return fmt.Errorf("enregistrer la couverture %s : %w", c.Contrat(), err)
	}
	if n == 0 {
		if _, err := r.q.LireCouverture(ctx, c.Contrat()); errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("couverture %s : %w", c.Contrat(), app.ErrIntrouvable)
		}
		return fmt.Errorf("couverture %s, version %d : %w", c.Contrat(), c.Version(), app.ErrConflit)
	}
	return nil
}

type idempotence struct{ q *db.Queries }

func (i idempotence) Retenir(ctx context.Context, cle, empreinte, numero string, le time.Time) (bool, error) {
	n, err := i.q.RetenirCle(ctx, db.RetenirCleParams{Cle: cle, Empreinte: empreinte, Sinistre: numero, RetenueLe: le})
	return n == 1, err
}

func (i idempotence) Retrouver(ctx context.Context, cle string) (string, string, error) {
	r, err := i.q.RetrouverCle(ctx, cle)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", fmt.Errorf("clé %s : %w", cle, app.ErrIntrouvable)
	}
	return r.Empreinte, r.Sinistre, err
}

type inbox struct{ q *db.Queries }

func (i inbox) MarkProcessed(ctx context.Context, consumer, messageID string) (bool, error) {
	n, err := i.q.MarkProcessed(ctx, db.MarkProcessedParams{Consumer: consumer, MessageID: messageID})
	return n == 1, err
}
