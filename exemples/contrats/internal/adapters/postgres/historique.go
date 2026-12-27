package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// garantieJSON est la forme d'une garantie dans le document d'une version
// (colonne garanties, jsonb) : les noms des colonnes de la table garanties.
type garantieJSON struct {
	Nature            string `json:"nature"`
	Plafond           int64  `json:"plafond"`
	FranchiseFixe     int64  `json:"franchise_fixe"`
	FranchisePourcent int64  `json:"franchise_pourcent"`
	FranchiseMin      int64  `json:"franchise_min"`
	FranchiseMax      int64  `json:"franchise_max"`
	VetustePourcent   int64  `json:"vetuste_pourcent"`
}

func versDocument(gs []contrat.Garantie) ([]byte, error) {
	doc := make([]garantieJSON, len(gs))
	for i, g := range gs {
		fixe, pc, mn, mx := g.Franchise.Parametres()
		doc[i] = garantieJSON{Nature: string(g.Nature), Plafond: g.Plafond.EnCentimes(),
			FranchiseFixe: fixe.EnCentimes(), FranchisePourcent: pc, FranchiseMin: mn.EnCentimes(),
			FranchiseMax: mx.EnCentimes(), VetustePourcent: g.Vetuste}
	}
	return json.Marshal(doc)
}

func depuisDocument(b []byte) ([]contrat.Garantie, error) {
	var doc []garantieJSON
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, err
	}
	gs := make([]contrat.Garantie, len(doc))
	for i, g := range doc {
		f, err := franchise(db.Garantie{FranchiseFixe: g.FranchiseFixe, FranchisePourcent: int32(g.FranchisePourcent),
			FranchiseMin: g.FranchiseMin, FranchiseMax: g.FranchiseMax})
		if err != nil {
			return nil, err
		}
		gs[i] = contrat.Garantie{Nature: contrat.Nature(g.Nature), Franchise: f, Plafond: centimes(g.Plafond), Vetuste: g.VetustePourcent}
	}
	return gs, nil
}

func instant(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()} }

// lireVersions charge l'historique de plusieurs contrats, par numéro.
func (r contratRepository) lireVersions(ctx context.Context, numeros []string) (map[string][]contrat.Version, error) {
	lignes, err := r.q.ListerVersions(ctx, numeros)
	if err != nil {
		return nil, fmt.Errorf("lire l'historique : %w", err)
	}
	res := make(map[string][]contrat.Version, len(numeros))
	for _, l := range lignes {
		gs, err := depuisDocument(l.Garanties)
		if err != nil {
			return nil, fmt.Errorf("historique du contrat %s, version %d : %w", l.Numero, l.ID, err)
		}
		v := contrat.Version{ID: l.ID, Du: l.Du.Time, Garanties: gs, Suspendu: l.Suspendu, SaisieLe: l.SaisieLe}
		if l.Au.Valid {
			v.Au = l.Au.Time
		}
		if l.RemplaceeLe.Valid {
			v.RemplaceeLe = l.RemplaceeLe.Time
		}
		res[l.Numero] = append(res[l.Numero], v)
	}
	return res, nil
}

// ecrireVersions note d'abord les versions que la commande a remplacées
// (leur fin de validité est l'instant de la modification ; les plus
// anciennes sont déjà closes en base), puis ajoute les nouvelles : dans l'autre ordre, la contrainte d'exclusion refuserait la
// nouvelle version, qui recouvre l'ancienne tant que celle-ci n'est pas
// close.
func (r contratRepository) ecrireVersions(ctx context.Context, e contrat.Etat) error {
	for _, v := range e.Historique {
		if v.ID != 0 && v.RemplaceeLe.Equal(e.ModifieLe) {
			if err := r.q.RemplacerVersion(ctx, db.RemplacerVersionParams{ID: v.ID, RemplaceeLe: instant(v.RemplaceeLe)}); err != nil {
				return fmt.Errorf("historique du contrat %s : %w", e.Numero, err)
			}
		}
	}
	for _, v := range e.Historique {
		if v.ID != 0 {
			continue
		}
		doc, err := versDocument(v.Garanties)
		if err != nil {
			return err
		}
		if err := r.q.AjouterVersion(ctx, db.AjouterVersionParams{Numero: string(e.Numero), Du: jour(v.Du, true),
			Au: jour(v.Au, !v.Au.IsZero()), Garanties: doc, Suspendu: v.Suspendu, SaisieLe: v.SaisieLe}); err != nil {
			return fmt.Errorf("historique du contrat %s : %w", e.Numero, err)
		}
		// Une version ajoutée puis remplacée dans le même avenant n'existe
		// pas : reecrire ne remplace que des versions déjà là.
	}
	return nil
}
