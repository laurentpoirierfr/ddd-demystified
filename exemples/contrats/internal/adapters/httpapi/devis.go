package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

// DevisService est ce que l'API attend des cas d'usage de la tarification
// (chapitre V.9).
type DevisService interface {
	Etablir(ctx context.Context, r tarif.Risque, effet time.Time) (tarif.Devis, error)
	Lire(ctx context.Context, id string) (tarif.Devis, error)
	Expliquer(ctx context.Context, id string) (tarif.Explication, error)
	Grilles(ctx context.Context) ([]tarif.Grille, error)
	Corriger(ctx context.Context, depuis time.Time, p tarif.Parametres, motif string) (tarif.Grille, error)
}

// RisqueCorps est ce que le prospect déclare. Rien n'y désigne une personne.
type RisqueCorps struct {
	Maison              bool     `json:"maison,omitempty" doc:"Une maison ; absent : un appartement"`
	Surface             int      `json:"surface" minimum:"1" maximum:"2000" doc:"En m²" example:"92"`
	Zone                int      `json:"zone" minimum:"1" doc:"Zone tarifaire de la commune" example:"2"`
	Inondable           bool     `json:"inondable,omitempty"`
	SinistresTroisAns   int      `json:"sinistres_trois_ans,omitempty" minimum:"0"`
	ResidencePrincipale bool     `json:"residence_principale"`
	Serrure3Points      bool     `json:"serrure_3_points,omitempty"`
	Options             []string `json:"options,omitempty" enum:"vol,bris-de-glace"`
}

// LigneCorps est une étape du calcul.
type LigneCorps struct {
	Regle         string `json:"regle" doc:"Code stable de la règle appliquée" example:"zone"`
	Texte         string `json:"texte" example:"zone 2 : × 115 %"`
	ApresCentimes int64  `json:"apres_centimes" doc:"La prime après cette règle"`
}

// DevisCorps est la représentation d'un devis.
type DevisCorps struct {
	ID            string       `json:"id" format:"uuid"`
	Effet         string       `json:"effet" format:"date"`
	Risque        RisqueCorps  `json:"risque"`
	Grille        string       `json:"grille" doc:"La grille qui a calculé le devis" example:"habitation 2027, version 1"`
	PrimeCentimes int64        `json:"prime_centimes" doc:"Prime annuelle, en centimes"`
	Lignes        []LigneCorps `json:"lignes"`
	CalculeLe     time.Time    `json:"calcule_le"`
	ExpireLe      time.Time    `json:"expire_le" doc:"Fin de l'engagement de la compagnie sur ce prix"`
}

// EtablirDevisEntree demande un devis.
type EtablirDevisEntree struct {
	Body struct {
		Risque RisqueCorps `json:"risque"`
		Effet  string      `json:"effet" format:"date" doc:"Date d'effet souhaitée" example:"2027-01-01"`
	}
}

// DevisEntree désigne un devis.
type DevisEntree struct {
	ID string `path:"id" format:"uuid"`
}

// DevisSortie rend un devis.
type DevisSortie struct {
	Body *DevisCorps
}

// ExplicationCorps : le devis refait avec sa grille, et ce qu'en dirait la
// grille d'aujourd'hui.
type ExplicationCorps struct {
	Devis                   DevisCorps `json:"devis"`
	RefaitCentimes          int64      `json:"refait_centimes" doc:"La prime recalculée avec la grille du devis"`
	AIdentique              bool       `json:"a_l_identique" doc:"Le calcul refait est celui du devis, ligne à ligne"`
	GrilleAujourdhui        string     `json:"grille_aujourdhui,omitempty" doc:"La grille qu'on choisirait aujourd'hui pour la même date d'effet"`
	PrimeAujourdhuiCentimes int64      `json:"prime_aujourdhui_centimes,omitempty"`
}

// ExplicationSortie rend l'explication d'un devis.
type ExplicationSortie struct {
	Body *ExplicationCorps
}

// ParametresCorps sont les nombres d'une grille.
type ParametresCorps struct {
	CentimesM2Maison   int64            `json:"centimes_m2_maison" minimum:"1"`
	CentimesM2Appart   int64            `json:"centimes_m2_appart" minimum:"1"`
	Zones              map[string]int64 `json:"zones" doc:"Coefficient de chaque zone, en %"`
	ParSinistre        int64            `json:"par_sinistre" minimum:"0" doc:"Majoration par sinistre, en %"`
	Secondaire         int64            `json:"secondaire" minimum:"0" doc:"Majoration d'une résidence secondaire, en %"`
	OptionVolCentimes  int64            `json:"option_vol_centimes" minimum:"0"`
	OptionBrisCentimes int64            `json:"option_bris_centimes" minimum:"0"`
	MinimumCentimes    int64            `json:"minimum_centimes" minimum:"1"`
}

// GrilleCorps est une version publiée d'une grille.
type GrilleCorps struct {
	Ref        string          `json:"ref" example:"habitation 2027, version 2"`
	Version    int             `json:"version"`
	Depuis     string          `json:"depuis" format:"date"`
	PublieeLe  time.Time       `json:"publiee_le"`
	Motif      string          `json:"motif"`
	Parametres ParametresCorps `json:"parametres"`
}

// GrillesSortie liste les grilles publiées.
type GrillesSortie struct {
	Body struct {
		Grilles []GrilleCorps `json:"grilles"`
	}
}

// CorrigerGrilleEntree publie la version suivante d'une grille.
type CorrigerGrilleEntree struct {
	Body struct {
		Depuis     string          `json:"depuis" format:"date" doc:"Le jour à partir duquel la grille corrigée s'applique" example:"2027-01-01"`
		Motif      string          `json:"motif" minLength:"1" maxLength:"500"`
		Parametres ParametresCorps `json:"parametres"`
	}
}

// GrilleSortie rend une grille.
type GrilleSortie struct {
	Body *GrilleCorps
}

type devisHandlers struct {
	devis DevisService
	h     handlers
}

// EnregistrerDevis ajoute à l'API les routes de la tarification : le devis,
// ouvert à l'anonyme, son explication, et les grilles.
func EnregistrerDevis(api huma.API, s DevisService, log *slog.Logger) {
	d := devisHandlers{devis: s, h: handlers{log: log}}
	op := func(id, method, path, resume, desc string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: resume, Description: desc, Tags: []string{"tarif"}}
	}
	etablir := op("etablir-devis", http.MethodPost, "/v1/devis", "Demander un devis",
		"Ouvert sans compte. Le devis garde la grille qui l'a calculé.")
	etablir.DefaultStatus = http.StatusCreated
	huma.Register(api, etablir, d.etablir)
	huma.Register(api, op("lire-devis", http.MethodGet, "/v1/devis/{id}", "Lire un devis", ""), d.lire)
	huma.Register(api, op("expliquer-devis", http.MethodGet, "/v1/devis/{id}/explication", "Expliquer un devis",
		"Refait le calcul avec la grille du devis, et donne ce qu'en dirait la grille d'aujourd'hui."), d.expliquer)
	huma.Register(api, op("lister-grilles", http.MethodGet, "/v1/grilles", "Lister les grilles de tarif",
		"Toutes les versions publiées, dans l'ordre. Réservé aux gestionnaires."), d.lister)
	corriger := op("corriger-grille", http.MethodPost, "/v1/grilles/corrections", "Corriger une grille",
		"Publie la version suivante ; les devis déjà établis gardent la leur. Réservé aux gestionnaires.")
	corriger.DefaultStatus = http.StatusCreated
	huma.Register(api, corriger, d.corriger)
}

func versRisque(c RisqueCorps) tarif.Risque {
	r := tarif.Risque{Maison: c.Maison, Surface: c.Surface, Zone: c.Zone, Inondable: c.Inondable,
		SinistresTroisAns: c.SinistresTroisAns, ResidencePrincipale: c.ResidencePrincipale, Serrure3Points: c.Serrure3Points}
	for _, o := range c.Options {
		r.Options = append(r.Options, contrat.Nature(o))
	}
	return r
}

func devisCorps(d tarif.Devis) DevisCorps {
	c := DevisCorps{ID: d.ID, Effet: d.Effet.Format(formatJour), Grille: d.GrilleRef, PrimeCentimes: d.Prime.EnCentimes(),
		CalculeLe: d.CalculeLe, ExpireLe: d.ExpireLe, Lignes: make([]LigneCorps, len(d.Lignes)),
		Risque: RisqueCorps{Maison: d.Risque.Maison, Surface: d.Risque.Surface, Zone: d.Risque.Zone, Inondable: d.Risque.Inondable,
			SinistresTroisAns: d.Risque.SinistresTroisAns, ResidencePrincipale: d.Risque.ResidencePrincipale,
			Serrure3Points: d.Risque.Serrure3Points}}
	for _, o := range d.Risque.Options {
		c.Risque.Options = append(c.Risque.Options, string(o))
	}
	for i, l := range d.Lignes {
		c.Lignes[i] = LigneCorps{Regle: l.Regle, Texte: l.Texte, ApresCentimes: l.Apres.EnCentimes()}
	}
	return c
}

func grilleCorps(g tarif.Grille) GrilleCorps {
	zones := make(map[string]int64, len(g.Zones))
	for z, c := range g.Zones {
		zones[string(rune('0'+z))] = c
	}
	return GrilleCorps{Ref: g.Ref(), Version: g.Version, Depuis: g.Depuis.Format(formatJour), PublieeLe: g.PublieeLe, Motif: g.Motif,
		Parametres: ParametresCorps{CentimesM2Maison: g.CentimesM2Maison, CentimesM2Appart: g.CentimesM2Appart, Zones: zones,
			ParSinistre: g.ParSinistre, Secondaire: g.Secondaire, OptionVolCentimes: g.OptionVol.EnCentimes(),
			OptionBrisCentimes: g.OptionBris.EnCentimes(), MinimumCentimes: g.Minimum.EnCentimes()}}
}

// probleme : un devis ou une grille introuvable n'est pas un contrat
// introuvable ; le reste suit les règles de l'API des contrats.
func (d devisHandlers) probleme(ctx context.Context, err error, quoi string) error {
	switch {
	case errors.Is(err, app.ErrIntrouvable):
		return huma.Error404NotFound(quoi + " introuvable")
	case errors.Is(err, tarif.ErrAucuneGrille):
		return huma.Error409Conflict("aucune grille de tarif ne s'applique à cette date d'effet")
	default:
		return d.h.probleme(ctx, err, "body")
	}
}

func (d devisHandlers) etablir(ctx context.Context, in *EtablirDevisEntree) (*DevisSortie, error) {
	effet, err := jour("effet", in.Body.Effet)
	if err != nil {
		return nil, d.probleme(ctx, err, "devis")
	}
	dv, err := d.devis.Etablir(ctx, versRisque(in.Body.Risque), effet)
	if err != nil {
		return nil, d.probleme(ctx, err, "devis")
	}
	c := devisCorps(dv)
	return &DevisSortie{Body: &c}, nil
}

func (d devisHandlers) lire(ctx context.Context, in *DevisEntree) (*DevisSortie, error) {
	dv, err := d.devis.Lire(ctx, in.ID)
	if err != nil {
		return nil, d.probleme(ctx, err, "devis")
	}
	c := devisCorps(dv)
	return &DevisSortie{Body: &c}, nil
}

func (d devisHandlers) expliquer(ctx context.Context, in *DevisEntree) (*ExplicationSortie, error) {
	e, err := d.devis.Expliquer(ctx, in.ID)
	if err != nil {
		return nil, d.probleme(ctx, err, "devis")
	}
	return &ExplicationSortie{Body: &ExplicationCorps{Devis: devisCorps(e.Devis), RefaitCentimes: e.Refait.EnCentimes(),
		AIdentique: e.AIdentique, GrilleAujourdhui: e.Aujourdhui, PrimeAujourdhuiCentimes: e.PrimeAujour.EnCentimes()}}, nil
}

func (d devisHandlers) lister(ctx context.Context, _ *struct{}) (*GrillesSortie, error) {
	gs, err := d.devis.Grilles(ctx)
	if err != nil {
		return nil, d.probleme(ctx, err, "grille")
	}
	out := &GrillesSortie{}
	out.Body.Grilles = make([]GrilleCorps, len(gs))
	for i, g := range gs {
		out.Body.Grilles[i] = grilleCorps(g)
	}
	return out, nil
}

func (d devisHandlers) corriger(ctx context.Context, in *CorrigerGrilleEntree) (*GrilleSortie, error) {
	depuis, err := jour("depuis", in.Body.Depuis)
	if err != nil {
		return nil, d.probleme(ctx, err, "grille")
	}
	p := in.Body.Parametres
	zones := make(map[int]int64, len(p.Zones))
	for z, c := range p.Zones {
		if len(z) != 1 || z[0] < '1' || z[0] > '9' {
			return nil, d.probleme(ctx, &contrat.ErreurValidation{Champs: []contrat.ErreurChamp{
				{Champ: "parametres.zones", Message: "zones numérotées de 1 à 9"}}}, "grille")
		}
		zones[int(z[0]-'0')] = c
	}
	g, err := d.devis.Corriger(ctx, depuis, tarif.Parametres{CentimesM2Maison: p.CentimesM2Maison, CentimesM2Appart: p.CentimesM2Appart,
		Zones: zones, ParSinistre: p.ParSinistre, Secondaire: p.Secondaire, OptionVol: montant(p.OptionVolCentimes),
		OptionBris: montant(p.OptionBrisCentimes), Minimum: montant(p.MinimumCentimes)}, in.Body.Motif)
	if err != nil {
		return nil, d.probleme(ctx, err, "grille")
	}
	c := grilleCorps(g)
	return &GrilleSortie{Body: &c}, nil
}
