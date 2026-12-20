package postgres

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Tableau est le modèle de lecture du tableau de bord : la projection qui
// l'écrit, et les requêtes qui le lisent. Il n'utilise ni l'agrégat ni les
// dépôts : ses tables ne sont faites que pour être lues.
type Tableau struct{ pool *pgxpool.Pool }

// NewTableau crée la projection et sa lecture.
func NewTableau(pool *pgxpool.Pool) *Tableau { return &Tableau{pool} }

// Appliquer applique un événement, dans une transaction : la ligne du
// dossier, les compteurs et la position changent ensemble. Un événement de
// rang inférieur ou égal au dernier appliqué est écarté : relivré ou relu,
// il ne compte pas deux fois.
func (t *Tableau) Appliquer(ctx context.Context, e sinistre.Evenement) (bool, error) {
	var applique bool
	err := pgx.BeginTxFunc(ctx, t.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var err error
		applique, err = appliquer(ctx, db.New(tx), e)
		return err
	})
	return applique, err
}

// AppliquerLot applique des événements dans une seule transaction : pour
// remplir le tableau d'un coup (les démonstrations).
func (t *Tableau) AppliquerLot(ctx context.Context, es []sinistre.Evenement) error {
	return pgx.BeginTxFunc(ctx, t.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, e := range es {
			if _, err := appliquer(ctx, q, e); err != nil {
				return err
			}
		}
		return nil
	})
}

func appliquer(ctx context.Context, q *db.Queries, e sinistre.Evenement) (bool, error) {
	d := e.Dossier
	avant, err := q.DossierDuTableau(ctx, d.Numero)
	existe := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	if existe && int(avant.Sequence) >= e.Sequence {
		return false, nil
	}
	if err := q.EcrireDossierDuTableau(ctx, db.EcrireDossierDuTableauParams{
		Numero: d.Numero, Contrat: d.Contrat, Nature: string(d.Nature), Etat: string(d.Etat), DeclareLe: d.DeclareLe,
		IndemniteCentimes: d.Indemnite.EnCentimes(), Escalade: d.Escalade, DerniereAction: e.Le, Sequence: int32(e.Sequence),
	}); err != nil {
		return false, err
	}
	// Le dossier quitte son ancien compteur et rejoint le nouveau. Les
	// événements de partitions différentes s'appliquent en parallèle : les
	// deux lignes sont toujours modifiées dans l'ordre de leur clé, pour que
	// deux transactions ne s'attendent jamais l'une l'autre (interblocage).
	changements := []db.AjouterAuCompteurParams{{Nature: string(d.Nature), Etat: string(d.Etat),
		Nombre: 1, IndemnitesCentimes: d.Indemnite.EnCentimes()}}
	if existe {
		changements = append(changements, db.AjouterAuCompteurParams{Nature: avant.Nature, Etat: avant.Etat,
			Nombre: -1, IndemnitesCentimes: -avant.IndemniteCentimes})
	}
	slices.SortFunc(changements, func(a, b db.AjouterAuCompteurParams) int {
		return cmp.Or(cmp.Compare(a.Nature, b.Nature), cmp.Compare(a.Etat, b.Etat))
	})
	for _, c := range changements {
		if err := q.AjouterAuCompteur(ctx, c); err != nil {
			return false, err
		}
	}
	return true, q.AvancerPosition(ctx, pgtype.Timestamptz{Time: e.Le, Valid: true})
}

// Vider remet le tableau à zéro, avant de le reconstruire en relisant le
// journal.
func (t *Tableau) Vider(ctx context.Context) error {
	return pgx.BeginTxFunc(ctx, t.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.ViderTableau(ctx); err != nil {
			return err
		}
		return q.RemettrePosition(ctx)
	})
}

// Tableau lit le tableau de bord : quelques dizaines de lignes, déjà
// comptées.
func (t *Tableau) Tableau(ctx context.Context) (app.Tableau, error) {
	q := db.New(t.pool)
	var out app.Tableau
	pos, err := q.PositionDuTableau(ctx)
	if err != nil {
		return out, fmt.Errorf("position du tableau : %w", err)
	}
	out.AJourAu, out.Evenements = pos.AJourAu.Time, pos.Evenements
	compteurs, err := q.CompteursDuTableau(ctx)
	if err != nil {
		return out, err
	}
	for _, c := range compteurs {
		out.Compteurs = append(out.Compteurs, app.Compteur{Nature: c.Nature, Etat: c.Etat, Nombre: c.Nombre,
			Indemnites: montant(c.IndemnitesCentimes)})
	}
	escalades, err := q.DossiersEscalades(ctx, 10)
	if err != nil {
		return out, err
	}
	for _, d := range escalades {
		out.Escalades = append(out.Escalades, app.DossierTableau{Numero: d.Numero, Contrat: d.Contrat, Nature: d.Nature,
			Etat: d.Etat, DeclareLe: d.DeclareLe, DerniereAction: d.DerniereAction, Indemnite: montant(d.IndemniteCentimes)})
	}
	return out, nil
}

// DelaisExpertise lit la seconde projection : le délai moyen d'expertise,
// par mois de déclaration.
func (t *Tableau) DelaisExpertise(ctx context.Context) ([]app.DelaiExpertise, error) {
	rows, err := db.New(t.pool).DelaisExpertiseParMois(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]app.DelaiExpertise, 0, len(rows))
	for _, r := range rows {
		out = append(out, app.DelaiExpertise{Mois: r.Mois.Time, Dossiers: r.Dossiers, Jours: r.Jours})
	}
	return out, nil
}

// DelaisExpertise est la seconde projection, ajoutée après coup : elle ne
// retient que les rapports d'expertise. Un dossier n'a qu'un rapport ; le
// relire ne change rien (ON CONFLICT DO NOTHING).
type DelaisExpertise struct{ pool *pgxpool.Pool }

// NewDelaisExpertise crée la projection.
func NewDelaisExpertise(pool *pgxpool.Pool) *DelaisExpertise { return &DelaisExpertise{pool} }

// Appliquer note la date du rapport ; les autres événements ne
// l'intéressent pas.
func (p *DelaisExpertise) Appliquer(ctx context.Context, e sinistre.Evenement) (bool, error) {
	if e.Type != sinistre.EvtExpertise {
		return false, nil
	}
	return true, db.New(p.pool).NoterExpertise(ctx, db.NoterExpertiseParams{Numero: e.Dossier.Numero,
		DeclareLe: e.Dossier.DeclareLe, ExpertiseLe: e.Le})
}

// montant lit des centimes de la base, toujours positifs.
func montant(c int64) valeur.Montant { m, _ := valeur.Centimes(c); return m }
