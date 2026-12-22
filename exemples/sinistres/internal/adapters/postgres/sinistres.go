package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// sinistreDoc est la forme JSON d'un sinistre en base.
type sinistreDoc struct {
	Contrat     string          `json:"contrat"`
	Nature      string          `json:"nature"`
	Survenu     string          `json:"survenu"`
	DeclareLe   time.Time       `json:"declare_le"`
	Description string          `json:"description,omitempty"`
	Garantie    *garantieDoc    `json:"garantie,omitempty"`
	IBAN        string          `json:"iban"`
	Etat        string          `json:"etat"`
	Motif       string          `json:"motif,omitempty"`
	Dommages    int64           `json:"dommages_centimes"`
	Indemnite   int64           `json:"indemnite_centimes"`
	Reglements  int             `json:"reglements"`
	Relances    int             `json:"relances"`
	Escalade    bool            `json:"escalade"`
	Expert      string          `json:"expert,omitempty"`
	Historique  []changementDoc `json:"historique"`
}

func versSinistreDoc(ctx context.Context, pd donnees, p sinistre.Photo) ([]byte, error) {
	d := sinistreDoc{Contrat: p.Contrat, Nature: string(p.Nature), Survenu: p.Survenu.Format(formatJour), DeclareLe: p.DeclareLe,
		Description: p.Description, IBAN: p.IBAN.Code(), Etat: string(p.Etat), Motif: p.Motif,
		Dommages: p.Dommages.EnCentimes(), Indemnite: p.Indemnite.EnCentimes(), Reglements: p.Reglements,
		Relances: p.Relances, Escalade: p.Escalade, Expert: p.Expert, Historique: make([]changementDoc, len(p.Historique))}
	if p.Garantie.Nature != "" {
		g := versGarantieDoc(p.Garantie)
		d.Garantie = &g
	}
	for i, t := range p.Historique {
		d.Historique[i] = changementDoc{Le: t.Le, Quoi: t.Quoi}
	}
	if err := pd.sceller(ctx, p.Contrat, &d.IBAN); err != nil {
		return nil, err
	}
	return json.Marshal(d)
}

func depuisSinistreDoc(ctx context.Context, pd donnees, numero string, version int32, b []byte) (*sinistre.Sinistre, error) {
	var d sinistreDoc
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("sinistre %s : document illisible : %w", numero, err)
	}
	survenu, err := time.Parse(formatJour, d.Survenu)
	if err != nil {
		return nil, err
	}
	if err := pd.ouvrir(ctx, d.Contrat, &d.IBAN); err != nil {
		return nil, err
	}
	// Un IBAN vide : sa clé a été oubliée (chapitre VII.5).
	var iban valeur.IBAN
	if d.IBAN != "" {
		if iban, err = valeur.LireIBAN(d.IBAN); err != nil {
			return nil, err
		}
	}
	centimes := func(c int64) valeur.Montant { m, _ := valeur.Centimes(c); return m }
	p := sinistre.Photo{Numero: numero, Contrat: d.Contrat, Nature: couverture.Nature(d.Nature), Survenu: survenu,
		DeclareLe: d.DeclareLe, Description: d.Description, IBAN: iban, Etat: sinistre.Etat(d.Etat), Motif: d.Motif,
		Dommages: centimes(d.Dommages), Indemnite: centimes(d.Indemnite), Reglements: d.Reglements, Relances: d.Relances,
		Escalade: d.Escalade, Expert: d.Expert, Version: int(version)}
	if d.Garantie != nil {
		if p.Garantie, err = depuisGarantieDoc(*d.Garantie); err != nil {
			return nil, err
		}
	}
	for _, t := range d.Historique {
		p.Historique = append(p.Historique, sinistre.Trace{Le: t.Le, Quoi: t.Quoi})
	}
	return sinistre.Reconstituer(p), nil
}

type sinistreRepository struct {
	q *db.Queries
	p donnees
}

func (r sinistreRepository) Prochain(ctx context.Context) (string, error) {
	n, err := r.q.ProchainNumero(ctx)
	if err != nil {
		return "", fmt.Errorf("numéro de sinistre : %w", err)
	}
	return fmt.Sprintf("S-%06d", n), nil
}

func (r sinistreRepository) Creer(ctx context.Context, s *sinistre.Sinistre) error {
	doc, err := versSinistreDoc(ctx, r.p, s.Photo())
	if err != nil {
		return err
	}
	n, err := r.q.CreerSinistre(ctx, db.CreerSinistreParams{Numero: s.Numero(), Contrat: s.Contrat(), Etat: string(s.Etat()), Document: doc})
	if err != nil {
		return fmt.Errorf("créer le sinistre %s : %w", s.Numero(), err)
	}
	if n == 0 {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrDejaExistant)
	}
	return nil
}

func (r sinistreRepository) Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error) {
	l, err := r.q.LireSinistre(ctx, numero)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("sinistre %s : %w", numero, app.ErrIntrouvable)
	}
	if err != nil {
		return nil, fmt.Errorf("lire le sinistre %s : %w", numero, err)
	}
	return depuisSinistreDoc(ctx, r.p, l.Numero, l.Version, l.Document)
}

func (r sinistreRepository) Enregistrer(ctx context.Context, s *sinistre.Sinistre) error {
	doc, err := versSinistreDoc(ctx, r.p, s.Photo())
	if err != nil {
		return err
	}
	n, err := r.q.EnregistrerSinistre(ctx, db.EnregistrerSinistreParams{Numero: s.Numero(), Etat: string(s.Etat()),
		Document: doc, Version: int32(s.Version())})
	if err != nil {
		return fmt.Errorf("enregistrer le sinistre %s : %w", s.Numero(), err)
	}
	if n == 0 {
		if _, err := r.q.LireSinistre(ctx, s.Numero()); errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrIntrouvable)
		}
		return fmt.Errorf("sinistre %s, version %d : %w", s.Numero(), s.Version(), app.ErrConflit)
	}
	return nil
}

func (r sinistreRepository) DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error) {
	rows, err := r.q.SinistresDuContrat(ctx, contrat)
	if err != nil {
		return nil, fmt.Errorf("sinistres du contrat %s : %w", contrat, err)
	}
	out := make([]*sinistre.Sinistre, 0, len(rows))
	for _, l := range rows {
		s, err := depuisSinistreDoc(ctx, r.p, l.Numero, l.Version, l.Document)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

type echeancier struct{ q *db.Queries }

func (e echeancier) Planifier(ctx context.Context, es ...sinistre.Echeance) error {
	for _, x := range es {
		err := e.q.PlanifierEcheance(ctx, db.PlanifierEcheanceParams{Sinistre: x.Sinistre, Type: string(x.Type), DueLe: x.Le, Ref: x.Ref})
		if err != nil {
			return fmt.Errorf("planifier %s de %s : %w", x.Type, x.Sinistre, err)
		}
	}
	return nil
}

func (e echeancier) ProchaineDue(ctx context.Context, maintenant time.Time) (app.EcheanceDue, error) {
	l, err := e.q.ProchaineEcheanceDue(ctx, maintenant)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.EcheanceDue{}, app.ErrIntrouvable
	}
	if err != nil {
		return app.EcheanceDue{}, fmt.Errorf("prochaine échéance : %w", err)
	}
	return app.EcheanceDue{ID: l.ID, Echeance: sinistre.Echeance{Sinistre: l.Sinistre, Type: sinistre.TypeEcheance(l.Type), Le: l.DueLe, Ref: l.Ref}}, nil
}

func (e echeancier) Traitee(ctx context.Context, id int64, le time.Time) error {
	return e.q.EcheanceTraitee(ctx, db.EcheanceTraiteeParams{ID: id, Le: pgtype.Timestamptz{Time: le, Valid: true}})
}
