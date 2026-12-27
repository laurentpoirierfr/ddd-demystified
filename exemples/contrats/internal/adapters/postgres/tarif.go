package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

// tarifRepository range les grilles et les devis (chapitre V.9). Les
// paramètres d'une grille, le risque et les lignes d'un devis sont des
// documents jsonb, dans une forme propre à la base : les montants en
// centimes.
type tarifRepository struct{ q *db.Queries }

type parametresJSON struct {
	CentimesM2Maison int64            `json:"centimes_m2_maison"`
	CentimesM2Appart int64            `json:"centimes_m2_appart"`
	Zones            map[string]int64 `json:"zones"`
	ParSinistre      int64            `json:"par_sinistre"`
	Secondaire       int64            `json:"secondaire"`
	OptionVol        int64            `json:"option_vol"`
	OptionBris       int64            `json:"option_bris"`
	Minimum          int64            `json:"minimum"`
}

type risqueJSON struct {
	Maison              bool     `json:"maison"`
	Surface             int      `json:"surface"`
	Zone                int      `json:"zone"`
	Inondable           bool     `json:"inondable"`
	SinistresTroisAns   int      `json:"sinistres_trois_ans"`
	ResidencePrincipale bool     `json:"residence_principale"`
	Serrure3Points      bool     `json:"serrure_3_points"`
	Options             []string `json:"options"`
}

type ligneJSON struct {
	Regle string `json:"regle"`
	Texte string `json:"texte"`
	Apres int64  `json:"apres"`
}

func versGrille(l db.Grille) (tarif.Grille, error) {
	var p parametresJSON
	if err := json.Unmarshal(l.Parametres, &p); err != nil {
		return tarif.Grille{}, fmt.Errorf("grille %d : %w", l.ID, err)
	}
	zones := make(map[int]int64, len(p.Zones))
	for z, c := range p.Zones {
		var n int
		if _, err := fmt.Sscan(z, &n); err != nil {
			return tarif.Grille{}, fmt.Errorf("grille %d, zone %q : %w", l.ID, z, err)
		}
		zones[n] = c
	}
	return tarif.Grille{ID: l.ID, Nom: l.Nom, Version: int(l.Version), Depuis: l.Depuis.Time, PublieeLe: l.PublieeLe,
		Motif: l.Motif, Parametres: tarif.Parametres{CentimesM2Maison: p.CentimesM2Maison, CentimesM2Appart: p.CentimesM2Appart,
			Zones: zones, ParSinistre: p.ParSinistre, Secondaire: p.Secondaire, OptionVol: centimes(p.OptionVol),
			OptionBris: centimes(p.OptionBris), Minimum: centimes(p.Minimum)}}, nil
}

func (r tarifRepository) ListerGrilles(ctx context.Context, nom string) ([]tarif.Grille, error) {
	lignes, err := r.q.ListerGrilles(ctx, nom)
	if err != nil {
		return nil, fmt.Errorf("lister les grilles : %w", err)
	}
	res := make([]tarif.Grille, len(lignes))
	for i, l := range lignes {
		if res[i], err = versGrille(l); err != nil {
			return nil, err
		}
	}
	return res, nil
}

func (r tarifRepository) LireGrille(ctx context.Context, id int64) (tarif.Grille, error) {
	l, err := r.q.LireGrille(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return tarif.Grille{}, fmt.Errorf("grille %d : %w", id, app.ErrIntrouvable)
	}
	if err != nil {
		return tarif.Grille{}, err
	}
	return versGrille(l)
}

func (r tarifRepository) PublierGrille(ctx context.Context, g tarif.Grille) (int64, error) {
	zones := make(map[string]int64, len(g.Zones))
	for z, c := range g.Zones {
		zones[fmt.Sprint(z)] = c
	}
	doc, err := json.Marshal(parametresJSON{CentimesM2Maison: g.CentimesM2Maison, CentimesM2Appart: g.CentimesM2Appart,
		Zones: zones, ParSinistre: g.ParSinistre, Secondaire: g.Secondaire, OptionVol: g.OptionVol.EnCentimes(),
		OptionBris: g.OptionBris.EnCentimes(), Minimum: g.Minimum.EnCentimes()})
	if err != nil {
		return 0, err
	}
	return r.q.PublierGrille(ctx, db.PublierGrilleParams{Nom: g.Nom, Version: int32(g.Version), Depuis: jour(g.Depuis, true),
		PublieeLe: g.PublieeLe, Motif: g.Motif, Parametres: doc})
}

func (r tarifRepository) CreerDevis(ctx context.Context, d tarif.Devis) error {
	id, err := uuid.Parse(d.ID)
	if err != nil {
		return fmt.Errorf("identifiant de devis %q : %w", d.ID, err)
	}
	opts := make([]string, len(d.Risque.Options))
	for i, o := range d.Risque.Options {
		opts[i] = string(o)
	}
	risque, err := json.Marshal(risqueJSON{Maison: d.Risque.Maison, Surface: d.Risque.Surface, Zone: d.Risque.Zone,
		Inondable: d.Risque.Inondable, SinistresTroisAns: d.Risque.SinistresTroisAns,
		ResidencePrincipale: d.Risque.ResidencePrincipale, Serrure3Points: d.Risque.Serrure3Points, Options: opts})
	if err != nil {
		return err
	}
	ls := make([]ligneJSON, len(d.Lignes))
	for i, l := range d.Lignes {
		ls[i] = ligneJSON{l.Regle, l.Texte, l.Apres.EnCentimes()}
	}
	lignes, err := json.Marshal(ls)
	if err != nil {
		return err
	}
	return r.q.CreerDevis(ctx, db.CreerDevisParams{ID: id, Risque: risque, Effet: jour(d.Effet, true), GrilleID: d.GrilleID,
		Prime: d.Prime.EnCentimes(), Lignes: lignes, CalculeLe: d.CalculeLe, ExpireLe: d.ExpireLe})
}

func (r tarifRepository) LireDevis(ctx context.Context, id string) (tarif.Devis, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return tarif.Devis{}, fmt.Errorf("devis %s : %w", id, app.ErrIntrouvable)
	}
	l, err := r.q.LireDevis(ctx, u)
	if errors.Is(err, pgx.ErrNoRows) {
		return tarif.Devis{}, fmt.Errorf("devis %s : %w", id, app.ErrIntrouvable)
	}
	if err != nil {
		return tarif.Devis{}, err
	}
	var rj risqueJSON
	if err := json.Unmarshal(l.Risque, &rj); err != nil {
		return tarif.Devis{}, err
	}
	var ls []ligneJSON
	if err := json.Unmarshal(l.Lignes, &ls); err != nil {
		return tarif.Devis{}, err
	}
	d := tarif.Devis{ID: l.ID.String(), Effet: l.Effet.Time, GrilleID: l.GrilleID, Prime: centimes(l.Prime),
		CalculeLe: l.CalculeLe, ExpireLe: l.ExpireLe, Risque: tarif.Risque{Maison: rj.Maison, Surface: rj.Surface,
			Zone: rj.Zone, Inondable: rj.Inondable, SinistresTroisAns: rj.SinistresTroisAns,
			ResidencePrincipale: rj.ResidencePrincipale, Serrure3Points: rj.Serrure3Points}}
	for _, o := range rj.Options {
		d.Risque.Options = append(d.Risque.Options, contrat.Nature(o))
	}
	for _, x := range ls {
		d.Lignes = append(d.Lignes, tarif.Ligne{Regle: x.Regle, Texte: x.Texte, Apres: centimes(x.Apres)})
	}
	g, err := r.LireGrille(ctx, l.GrilleID)
	if err != nil {
		return tarif.Devis{}, err
	}
	d.GrilleRef = g.Ref()
	return d, nil
}
