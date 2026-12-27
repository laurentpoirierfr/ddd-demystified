package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// contratRepository convertit entre l'agrégat et les lignes générées par
// sqlc : le domaine ne voit jamais un type de db.
type contratRepository struct{ q *db.Queries }

func jour(t time.Time, ok bool) pgtype.Date { return pgtype.Date{Time: t, Valid: ok} }

func (r contratRepository) Creer(ctx context.Context, c *contrat.Contrat) error {
	e := c.Etat()
	fin, close := e.Periode.Fin()
	n, err := r.q.CreerContrat(ctx, db.CreerContratParams{
		Numero: string(e.Numero), AssureNom: e.Assure.Nom, AssureCourriel: e.Assure.Courriel,
		BienAdresse: e.Bien.Adresse, BienValeur: e.Bien.Valeur.EnCentimes(),
		Effet: jour(e.Periode.Debut(), true), Fin: jour(fin, close), Resilie: e.Resilie,
		SouscritLe: e.SouscritLe, ModifieLe: e.ModifieLe,
	})
	if err != nil {
		return fmt.Errorf("créer le contrat %s : %w", e.Numero, err)
	}
	if n == 0 {
		return fmt.Errorf("contrat %s : %w", e.Numero, app.ErrDejaExistant)
	}
	if err := r.ecrireGaranties(ctx, e); err != nil {
		return err
	}
	return r.ecrireVersions(ctx, e)
}

func (r contratRepository) ecrireGaranties(ctx context.Context, e contrat.Etat) error {
	if err := r.q.SupprimerGaranties(ctx, string(e.Numero)); err != nil {
		return err
	}
	lignes := make([]db.AjouterGarantiesParams, len(e.Garanties))
	for i, g := range e.Garanties {
		fixe, pc, mn, mx := g.Franchise.Parametres()
		lignes[i] = db.AjouterGarantiesParams{
			Numero: string(e.Numero), Rang: int32(i), Nature: string(g.Nature),
			FranchiseFixe: fixe.EnCentimes(), FranchisePourcent: int32(pc),
			FranchiseMin: mn.EnCentimes(), FranchiseMax: mx.EnCentimes(), Plafond: g.Plafond.EnCentimes(),
			VetustePourcent: int32(g.Vetuste),
		}
	}
	if _, err := r.q.AjouterGaranties(ctx, lignes); err != nil {
		return fmt.Errorf("garanties du contrat %s : %w", e.Numero, err)
	}
	return nil
}

func (r contratRepository) Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error) {
	l, err := r.q.LireContrat(ctx, string(n))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("contrat %s : %w", n, app.ErrIntrouvable)
	}
	if err != nil {
		return nil, fmt.Errorf("lire le contrat %s : %w", n, err)
	}
	cs, err := r.avecGaranties(ctx, []db.Contrat{l})
	if err != nil {
		return nil, err
	}
	return cs[0], nil
}

func (r contratRepository) Lister(ctx context.Context, f app.Filtre) ([]*contrat.Contrat, error) {
	p := db.ListerContratsParams{Limite: int32(f.Limite)}
	if f.Courriel != "" {
		p.Courriel = &f.Courriel
	}
	if f.Apres != "" {
		apres := string(f.Apres)
		p.Apres = &apres
	}
	lignes, err := r.q.ListerContrats(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("lister les contrats : %w", err)
	}
	return r.avecGaranties(ctx, lignes)
}

// avecGaranties charge l'historique de tous les contrats en une requête
// (pas de N+1), et reconstitue les agrégats, invariants vérifiés. Les
// garanties d'aujourd'hui sont celles de la version courante sans fin : la
// table garanties en garde une photographie pour les requêtes, mais
// l'historique fait foi (chapitre V.8).
func (r contratRepository) avecGaranties(ctx context.Context, lignes []db.Contrat) ([]*contrat.Contrat, error) {
	numeros := make([]string, len(lignes))
	for i, l := range lignes {
		numeros[i] = l.Numero
	}
	historiques, err := r.lireVersions(ctx, numeros)
	if err != nil {
		return nil, err
	}
	res := make([]*contrat.Contrat, len(lignes))
	for i, l := range lignes {
		var garanties []contrat.Garantie
		for _, v := range historiques[l.Numero] {
			if v.Courante() && v.Au.IsZero() {
				garanties = v.Garanties
			}
		}
		periode := valeur.NouvellePeriode(l.Effet.Time)
		if l.Fin.Valid {
			if periode, err = valeur.PeriodeDu(l.Effet.Time, l.Fin.Time); err != nil {
				return nil, err
			}
		}
		if res[i], err = contrat.Reconstituer(contrat.Etat{
			Numero: contrat.Numero(l.Numero), Assure: contrat.Assure{Nom: l.AssureNom, Courriel: l.AssureCourriel},
			Bien: contrat.Bien{Adresse: l.BienAdresse, Valeur: centimes(l.BienValeur)}, Periode: periode,
			Garanties: garanties, Historique: historiques[l.Numero], Resilie: l.Resilie, Version: int(l.Version),
			SouscritLe: l.SouscritLe, ModifieLe: l.ModifieLe,
		}); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// centimes : la base garantit par CHECK qu'aucun montant n'est négatif.
func centimes(c int64) valeur.Montant {
	m, _ := valeur.Centimes(c)
	return m
}

func franchise(g db.Garantie) (valeur.Franchise, error) {
	if g.FranchisePourcent == 0 {
		return valeur.FranchiseFixe(centimes(g.FranchiseFixe)), nil
	}
	return valeur.FranchiseProportionnelle(int64(g.FranchisePourcent), centimes(g.FranchiseMin), centimes(g.FranchiseMax))
}

func (r contratRepository) Enregistrer(ctx context.Context, c *contrat.Contrat) error {
	e := c.Etat()
	fin, close := e.Periode.Fin()
	n, err := r.q.EnregistrerContrat(ctx, db.EnregistrerContratParams{
		Numero: string(e.Numero), AssureNom: e.Assure.Nom, AssureCourriel: e.Assure.Courriel,
		BienAdresse: e.Bien.Adresse, BienValeur: e.Bien.Valeur.EnCentimes(),
		Fin: jour(fin, close), Resilie: e.Resilie, ModifieLe: e.ModifieLe, Version: int32(e.Version),
	})
	if err != nil {
		return fmt.Errorf("enregistrer le contrat %s : %w", e.Numero, err)
	}
	if n == 0 {
		// Aucune ligne : le contrat n'existe pas, ou sa version a changé.
		if _, err := r.q.LireContrat(ctx, string(e.Numero)); errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("contrat %s : %w", e.Numero, app.ErrIntrouvable)
		}
		return fmt.Errorf("contrat %s, version %d : %w", e.Numero, e.Version, app.ErrConflit)
	}
	if err := r.ecrireGaranties(ctx, e); err != nil {
		return err
	}
	return r.ecrireVersions(ctx, e)
}

type courrierRepository struct{ q *db.Queries }

func (r courrierRepository) Creer(ctx context.Context, c app.Courrier) error {
	id, err := uuid.Parse(c.ID)
	if err != nil {
		return fmt.Errorf("identifiant de courrier %q : %w", c.ID, err)
	}
	return r.q.CreerCourrier(ctx, db.CreerCourrierParams{
		ID: id, Numero: string(c.Contrat), Sorte: c.Sorte, Destinataire: c.Destinataire, CreeLe: c.CreeLe,
	})
}

func (r courrierRepository) ListerParContrat(ctx context.Context, n contrat.Numero) ([]app.Courrier, error) {
	lignes, err := r.q.ListerCourriersParContrat(ctx, string(n))
	if err != nil {
		return nil, err
	}
	res := make([]app.Courrier, len(lignes))
	for i, l := range lignes {
		res[i] = app.Courrier{ID: l.ID.String(), Contrat: contrat.Numero(l.Numero), Sorte: l.Sorte, Destinataire: l.Destinataire, CreeLe: l.CreeLe}
	}
	return res, nil
}

type inbox struct{ q *db.Queries }

func (i inbox) MarkProcessed(ctx context.Context, consumer, messageID string) (bool, error) {
	n, err := i.q.MarkProcessed(ctx, db.MarkProcessedParams{Consumer: consumer, MessageID: messageID})
	return n == 1, err
}
