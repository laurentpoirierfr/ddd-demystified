package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/encaissement"
)

// encaissementRepository range les échéanciers et les appels de cotisation
// (chapitre V.12).
type encaissementRepository struct{ q *db.Queries }

func (r encaissementRepository) OuvrirEcheancier(ctx context.Context, e encaissement.Echeancier) error {
	err := r.q.OuvrirEcheancier(ctx, db.OuvrirEcheancierParams{Contrat: string(e.Contrat), PrimeCentimes: e.PrimeAnnuelle.EnCentimes(),
		Fois: int32(e.Fois), Debut: jour(e.Debut, true), Rum: e.Mandat.RUM, Iban: e.Mandat.IBAN})
	if err != nil {
		return fmt.Errorf("échéancier de %s : %w", e.Contrat, err)
	}
	return nil
}

func (r encaissementRepository) Echeanciers(ctx context.Context, apres contrat.Numero, combien int) ([]encaissement.Echeancier, error) {
	lignes, err := r.q.Echeanciers(ctx, db.EcheanciersParams{Apres: string(apres), Combien: int32(combien)})
	if err != nil {
		return nil, fmt.Errorf("échéanciers : %w", err)
	}
	out := make([]encaissement.Echeancier, len(lignes))
	for i, l := range lignes {
		out[i] = encaissement.Echeancier{Contrat: contrat.Numero(l.Contrat), PrimeAnnuelle: centimes(l.PrimeCentimes),
			Fois: int(l.Fois), Debut: l.Debut.Time, Mandat: encaissement.Mandat{RUM: l.Rum, IBAN: l.Iban}}
	}
	return out, nil
}

func (r encaissementRepository) CreerAppel(ctx context.Context, a *encaissement.Appel) (bool, error) {
	n, err := r.q.CreerAppel(ctx, db.CreerAppelParams{Ref: a.Ref, Contrat: string(a.Contrat), Echeance: jour(a.Echeance, true),
		MontantCentimes: a.Montant.EnCentimes(), Rum: a.Mandat.RUM, Iban: a.Mandat.IBAN, Etat: string(a.Etat),
		PresenterLe: jour(a.PresenterLe, true)})
	if err != nil {
		return false, fmt.Errorf("appel %s : %w", a.Ref, err)
	}
	return n == 1, nil
}

func versAppel(l db.Appel) *encaissement.Appel {
	return &encaissement.Appel{Ref: l.Ref, Contrat: contrat.Numero(l.Contrat), Echeance: l.Echeance.Time,
		Montant: centimes(l.MontantCentimes), Mandat: encaissement.Mandat{RUM: l.Rum, IBAN: l.Iban},
		Etat: encaissement.Etat(l.Etat), Presentations: int(l.Presentations), PresenterLe: l.PresenterLe.Time,
		Motif: l.Motif, MiseEnDemeure: l.MiseEnDemeure.Time, Version: int(l.Version)}
}

func appelOuIntrouvable(l db.Appel, err error, quoi string) (*encaissement.Appel, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("%s : %w", quoi, app.ErrIntrouvable)
	}
	if err != nil {
		return nil, fmt.Errorf("%s : %w", quoi, err)
	}
	return versAppel(l), nil
}

func (r encaissementRepository) ProchainAPresenter(ctx context.Context, jusqua time.Time) (*encaissement.Appel, error) {
	l, err := r.q.ProchainAPresenter(ctx, jour(contrat.JourDe(jusqua), true))
	return appelOuIntrouvable(l, err, "appel à présenter")
}

func (r encaissementRepository) LireAppel(ctx context.Context, ref string) (*encaissement.Appel, error) {
	l, err := r.q.LireAppel(ctx, ref)
	return appelOuIntrouvable(l, err, "appel "+ref)
}

func (r encaissementRepository) Enregistrer(ctx context.Context, a *encaissement.Appel) error {
	n, err := r.q.EnregistrerAppel(ctx, db.EnregistrerAppelParams{Etat: string(a.Etat), Presentations: int32(a.Presentations),
		PresenterLe: jour(a.PresenterLe, true), Motif: a.Motif, MiseEnDemeure: jour(a.MiseEnDemeure, !a.MiseEnDemeure.IsZero()),
		Ref: a.Ref, Version: int32(a.Version)})
	if err != nil {
		return fmt.Errorf("enregistrer l'appel %s : %w", a.Ref, err)
	}
	if n == 0 {
		return fmt.Errorf("appel %s, version %d : %w", a.Ref, a.Version, app.ErrConflit)
	}
	return nil
}

func (r encaissementRepository) NoterPrelevement(ctx context.Context, p encaissement.Prelevement) error {
	return r.q.NoterPrelevement(ctx, db.NoterPrelevementParams{ID: p.ID, Appel: p.Appel, MontantCentimes: p.Montant.EnCentimes(),
		Rum: p.Mandat.RUM, Iban: p.Mandat.IBAN, NoteLe: p.Le})
}

func (r encaissementRepository) PrelevementsAEnvoyer(ctx context.Context) ([]encaissement.Prelevement, error) {
	lignes, err := r.q.PrelevementsAEnvoyer(ctx)
	if err != nil {
		return nil, fmt.Errorf("prélèvements à envoyer : %w", err)
	}
	out := make([]encaissement.Prelevement, len(lignes))
	for i, l := range lignes {
		out[i] = encaissement.Prelevement{ID: l.ID, Appel: l.Appel, Montant: centimes(l.MontantCentimes),
			Mandat: encaissement.Mandat{RUM: l.Rum, IBAN: l.Iban}, Le: l.NoteLe}
	}
	return out, nil
}

func (r encaissementRepository) PrelevementEnvoye(ctx context.Context, id, chezLui string) error {
	return r.q.PrelevementEnvoye(ctx, db.PrelevementEnvoyeParams{ID: id, ChezPrestataire: &chezLui})
}

func (r encaissementRepository) AppelDuPrelevement(ctx context.Context, prelevement string) (*encaissement.Appel, error) {
	l, err := r.q.AppelDuPrelevement(ctx, prelevement)
	return appelOuIntrouvable(l, err, "prélèvement "+prelevement)
}

func (r encaissementRepository) NoterLigne(ctx context.Context, l encaissement.LigneReleve, issue encaissement.Issue) (bool, error) {
	n, err := r.q.NoterLigne(ctx, db.NoterLigneParams{ID: l.ID, Prelevement: l.Prelevement, MontantCentimes: l.Montant.EnCentimes(),
		Paye: l.Paye, Motif: string(l.Motif), Issue: string(issue), Le: l.Le})
	if err != nil {
		return false, fmt.Errorf("ligne de relevé %s : %w", l.ID, err)
	}
	return n == 1, nil
}

func (r encaissementRepository) ImpayesASuspendre(ctx context.Context, le time.Time) ([]*encaissement.Appel, error) {
	// La mise en demeure doit avoir trente jours.
	lignes, err := r.q.ImpayesASuspendre(ctx, jour(contrat.JourDe(le).Add(-encaissement.DelaiSuspension), true))
	if err != nil {
		return nil, fmt.Errorf("impayés : %w", err)
	}
	out := make([]*encaissement.Appel, len(lignes))
	for i, l := range lignes {
		out[i] = versAppel(l)
	}
	return out, nil
}

func (r encaissementRepository) SansNouvelles(ctx context.Context, avant time.Time) ([]*encaissement.Appel, error) {
	lignes, err := r.q.SansNouvelles(ctx, avant)
	if err != nil {
		return nil, fmt.Errorf("prélèvements sans nouvelles : %w", err)
	}
	out := make([]*encaissement.Appel, len(lignes))
	for i, l := range lignes {
		out[i] = versAppel(l)
	}
	return out, nil
}
