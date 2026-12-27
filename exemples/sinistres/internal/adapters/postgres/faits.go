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
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// faitDoc est la forme JSON d'un fait en base : un seul document pour tous
// les types, chacun n'en remplit que ses champs. La date du fait, son type
// et sa forme sont en colonnes.
type faitDoc struct {
	Numero      string       `json:"numero,omitempty"`
	Contrat     string       `json:"contrat,omitempty"`
	Nature      string       `json:"nature,omitempty"`
	Survenu     string       `json:"survenu,omitempty"`
	Description string       `json:"description,omitempty"`
	IBAN        string       `json:"iban,omitempty"`
	Garantie    *garantieDoc `json:"garantie,omitempty"`
	Motif       string       `json:"motif,omitempty"`
	Cause       string       `json:"cause,omitempty"`
	Demande     string       `json:"demande,omitempty"`
	Expert      string       `json:"expert,omitempty"`
	Dommages    *int64       `json:"dommages_centimes,omitempty"`
	Retenus     *int64       `json:"retenus_centimes,omitempty"`
	Indemnite   *int64       `json:"indemnite_centimes,omitempty"`
	Montant     *int64       `json:"montant_centimes,omitempty"`
	Effectue    *time.Time   `json:"effectue_le,omitempty"`
	Jours       int          `json:"jours,omitempty"`
	Relance     int          `json:"relance,omitempty"`
	Relances    int          `json:"relances,omitempty"`
}

// formes : la forme courante de chaque type de fait. L'expertise est à sa
// deuxième : la vétusté (chapitre VIII.7) a ajouté le montant retenu.
var formes = map[sinistre.TypeEvenement]int32{sinistre.EvtExpertise: 2}

func formeDe(t sinistre.TypeEvenement) int32 {
	if f, ok := formes[t]; ok {
		return f
	}
	return 1
}

func centimesDe(m valeur.Montant) *int64 { c := m.EnCentimes(); return &c }

func montantDe(c *int64) valeur.Montant {
	if c == nil {
		return valeur.Montant{}
	}
	m, _ := valeur.Centimes(*c)
	return m
}

// versFaitDoc écrit un fait ; l'IBAN est scellé sous la clé du contrat,
// comme dans le document du dossier : oublier la clé l'efface aussi des
// faits, qui ne se modifient pas (chapitre VII.5).
func versFaitDoc(ctx context.Context, pd donnees, contrat string, f sinistre.Fait) ([]byte, error) {
	var d faitDoc
	switch f := f.(type) {
	case sinistre.DossierOuvert:
		d = faitDoc{Numero: f.Numero, Contrat: f.Contrat, Nature: string(f.Nature), Survenu: f.Survenu.Format(formatJour),
			Description: f.Description, IBAN: f.IBAN.Code(), Motif: f.Motif}
		if f.Garantie.Nature != "" {
			g := versGarantieDoc(f.Garantie)
			d.Garantie = &g
		}
	case sinistre.DossierRefuse:
		d = faitDoc{Motif: f.Motif, Cause: string(f.Cause), Demande: f.Demande}
	case sinistre.ExpertiseRendue:
		d = faitDoc{Dommages: centimesDe(f.Dommages), Retenus: centimesDe(f.Retenus), Indemnite: centimesDe(f.Indemnite)}
	case sinistre.ExpertMissionne:
		d = faitDoc{Expert: f.Expert}
	case sinistre.CoordonneesRectifiees:
		d = faitDoc{IBAN: f.IBAN.Code()}
	case sinistre.ReglementEnvoye:
		d = faitDoc{Demande: f.Demande, Montant: centimesDe(f.Montant), IBAN: f.IBAN.Code()}
	case sinistre.IndemnitePayee:
		d = faitDoc{Demande: f.Demande, Effectue: &f.Effectue}
	case sinistre.VirementRejete:
		d = faitDoc{Demande: f.Demande, Motif: f.Motif}
	case sinistre.AnnulationEnvoyee:
		d = faitDoc{Demande: f.Demande, Motif: f.Motif}
	case sinistre.RecoursEngage:
		d = faitDoc{Demande: f.Demande, Montant: centimesDe(f.Montant), Motif: f.Motif, Cause: string(f.Cause)}
	case sinistre.ExpertRelance:
		d = faitDoc{Jours: f.Jours}
	case sinistre.ReglementRelance:
		d = faitDoc{Demande: f.Demande, Relance: f.Relance}
	case sinistre.DossierEscalade:
		d = faitDoc{Cause: string(f.Cause), Jours: f.Jours, Demande: f.Demande, Relances: f.Relances}
	default:
		return nil, fmt.Errorf("fait %T : pas de forme en base", f)
	}
	if d.IBAN != "" {
		if err := pd.sceller(ctx, contrat, &d.IBAN); err != nil {
			return nil, err
		}
	}
	return json.Marshal(d)
}

// monter amène un document écrit sous une forme ancienne à la forme
// courante (« upcasting ») : les faits en base ne changent jamais, c'est
// leur lecture qui s'adapte.
func monter(t sinistre.TypeEvenement, forme int32, d *faitDoc) error {
	courante := formeDe(t)
	for ; forme < courante; forme++ {
		switch {
		case t == sinistre.EvtExpertise && forme == 1:
			// Avant la vétusté, tout le dommage était retenu.
			d.Retenus = d.Dommages
		default:
			return fmt.Errorf("fait %s : pas de passage de la forme %d à la suivante", t, forme)
		}
	}
	return nil
}

func depuisFaitDoc(ctx context.Context, pd donnees, contrat string, t sinistre.TypeEvenement, forme int32,
	le time.Time, b []byte) (sinistre.Fait, error) {
	// Une forme plus récente que ce programme : un fait écrit par une
	// version suivante, déployée avant celle-ci. Il ne se devine pas.
	if courante := formeDe(t); forme > courante {
		return nil, fmt.Errorf("fait %s : forme %d, inconnue de ce programme (il connaît la %d)", t, forme, courante)
	}
	var d faitDoc
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("fait %s illisible : %w", t, err)
	}
	if err := monter(t, forme, &d); err != nil {
		return nil, err
	}
	if t == sinistre.EvtDeclare {
		contrat = d.Contrat
	}
	var iban valeur.IBAN
	if d.IBAN != "" {
		if err := pd.ouvrir(ctx, contrat, &d.IBAN); err != nil {
			return nil, err
		}
		// Vide : sa clé a été oubliée.
		if d.IBAN != "" {
			var err error
			if iban, err = valeur.LireIBAN(d.IBAN); err != nil {
				return nil, err
			}
		}
	}
	switch t {
	case sinistre.EvtDeclare:
		survenu, err := time.Parse(formatJour, d.Survenu)
		if err != nil {
			return nil, err
		}
		f := sinistre.DossierOuvert{Le: le, Numero: d.Numero, Contrat: d.Contrat, Nature: couverture.Nature(d.Nature),
			Survenu: survenu, Description: d.Description, IBAN: iban, Motif: d.Motif}
		if d.Garantie != nil {
			if f.Garantie, err = depuisGarantieDoc(*d.Garantie); err != nil {
				return nil, err
			}
		}
		return f, nil
	case sinistre.EvtRefuse:
		return sinistre.DossierRefuse{Le: le, Motif: d.Motif, Cause: sinistre.Cause(d.Cause), Demande: d.Demande}, nil
	case sinistre.EvtExpertise:
		return sinistre.ExpertiseRendue{Le: le, Dommages: montantDe(d.Dommages), Retenus: montantDe(d.Retenus),
			Indemnite: montantDe(d.Indemnite)}, nil
	case sinistre.EvtExpertMissionne:
		return sinistre.ExpertMissionne{Le: le, Expert: d.Expert}, nil
	case sinistre.EvtCoordonneesRectifiees:
		return sinistre.CoordonneesRectifiees{Le: le, IBAN: iban}, nil
	case sinistre.EvtReglementDemande:
		return sinistre.ReglementEnvoye{Le: le, Demande: d.Demande, Montant: montantDe(d.Montant), IBAN: iban}, nil
	case sinistre.EvtRegle:
		if d.Effectue == nil {
			return nil, fmt.Errorf("fait %s : date du virement absente", t)
		}
		return sinistre.IndemnitePayee{Le: le, Demande: d.Demande, Effectue: *d.Effectue}, nil
	case sinistre.EvtReglementRejete:
		return sinistre.VirementRejete{Le: le, Demande: d.Demande, Motif: d.Motif}, nil
	case sinistre.EvtAnnulationDemandee:
		return sinistre.AnnulationEnvoyee{Le: le, Demande: d.Demande, Motif: d.Motif}, nil
	case sinistre.EvtRecoursEngage:
		return sinistre.RecoursEngage{Le: le, Demande: d.Demande, Montant: montantDe(d.Montant), Motif: d.Motif,
			Cause: sinistre.Cause(d.Cause)}, nil
	case sinistre.EvtExpertRelance:
		return sinistre.ExpertRelance{Le: le, Jours: d.Jours}, nil
	case sinistre.EvtReglementRelance:
		return sinistre.ReglementRelance{Le: le, Demande: d.Demande, Relance: d.Relance}, nil
	case sinistre.EvtDossierEscalade:
		return sinistre.DossierEscalade{Le: le, Cause: sinistre.Cause(d.Cause), Jours: d.Jours, Demande: d.Demande,
			Relances: d.Relances}, nil
	}
	return nil, fmt.Errorf("fait %s : type inconnu", t)
}

// formeInstantane est la forme des instantanés : le document du dossier.
// Elle change avec lui ; un instantané d'une autre forme est ignoré, et le
// dossier rejoué depuis le début.
const formeInstantane = 1

// faitsRepository range les dossiers de sinistre par leurs faits (chapitre
// V.11). Il écrit aussi, dans la même transaction, la table sinistres :
// une projection, que les échéances référencent et où se cherchent les
// dossiers d'un contrat.
type faitsRepository struct {
	q *db.Queries
	p donnees
	// instantanes : un instantané tous les n faits ; 0 : jamais.
	instantanes int
}

func (r faitsRepository) Prochain(ctx context.Context) (string, error) {
	return sinistreRepository{r.q, r.p}.Prochain(ctx)
}

func (r faitsRepository) Creer(ctx context.Context, s *sinistre.Sinistre) error {
	if err := r.ajouter(ctx, s); errors.Is(err, app.ErrConflit) {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrDejaExistant)
	} else if err != nil {
		return err
	}
	return r.projeter(ctx, s)
}

func (r faitsRepository) Enregistrer(ctx context.Context, s *sinistre.Sinistre) error {
	if s.Version() == 0 {
		return fmt.Errorf("sinistre %s : %w", s.Numero(), app.ErrIntrouvable)
	}
	if err := r.ajouter(ctx, s); err != nil {
		return err
	}
	return r.projeter(ctx, s)
}

// ajouter écrit les faits nouveaux à la suite de ceux que le dossier a lus.
func (r faitsRepository) ajouter(ctx context.Context, s *sinistre.Sinistre) error {
	for i, f := range s.Nouveaux() {
		doc, err := versFaitDoc(ctx, r.p, s.Contrat(), f)
		if err != nil {
			return err
		}
		rang := s.Version() + i + 1
		n, err := r.q.AjouterFait(ctx, db.AjouterFaitParams{Numero: s.Numero(), Sequence: int32(rang), Type: string(f.Type()),
			Forme: formeDe(f.Type()), Le: f.Date(), Donnees: doc})
		if err != nil {
			return fmt.Errorf("sinistre %s, fait %d : %w", s.Numero(), rang, err)
		}
		if n == 0 {
			return fmt.Errorf("sinistre %s, fait %d déjà écrit : %w", s.Numero(), rang, app.ErrConflit)
		}
	}
	return nil
}

// projeter écrit l'état du dossier, après ses faits nouveaux, dans la
// table sinistres ; et un instantané s'il est temps.
func (r faitsRepository) projeter(ctx context.Context, s *sinistre.Sinistre) error {
	n := len(s.Nouveaux())
	version := s.Version() + n
	p := s.Photo()
	p.Version = version
	doc, err := versSinistreDoc(ctx, r.p, p)
	if err != nil {
		return err
	}
	if err := r.q.ProjeterSinistre(ctx, db.ProjeterSinistreParams{Numero: s.Numero(), Contrat: s.Contrat(), Etat: string(s.Etat()),
		Document: doc, Version: int32(version)}); err != nil {
		return fmt.Errorf("projeter le sinistre %s : %w", s.Numero(), err)
	}
	if r.instantanes > 0 && version/r.instantanes > s.Version()/r.instantanes {
		if err := r.q.EcrireInstantane(ctx, db.EcrireInstantaneParams{Numero: s.Numero(), Sequence: int32(version),
			Forme: formeInstantane, Document: doc}); err != nil {
			return fmt.Errorf("instantané du sinistre %s : %w", s.Numero(), err)
		}
	}
	return nil
}

func (r faitsRepository) Lire(ctx context.Context, numero string) (*sinistre.Sinistre, error) {
	var depuis *sinistre.Photo
	apres := int32(0)
	contrat := ""
	if r.instantanes > 0 {
		l, err := r.q.LireInstantane(ctx, numero)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return nil, fmt.Errorf("instantané du sinistre %s : %w", numero, err)
		case l.Forme == formeInstantane:
			s, err := depuisSinistreDoc(ctx, r.p, numero, l.Sequence, l.Document)
			if err != nil {
				return nil, err
			}
			p := s.Photo()
			depuis, apres, contrat = &p, l.Sequence, p.Contrat
		}
	}
	lignes, err := r.q.FaitsDuDossier(ctx, db.FaitsDuDossierParams{Numero: numero, Apres: apres})
	if err != nil {
		return nil, fmt.Errorf("faits du sinistre %s : %w", numero, err)
	}
	if len(lignes) == 0 && depuis == nil {
		return nil, fmt.Errorf("sinistre %s : %w", numero, app.ErrIntrouvable)
	}
	faits := make([]sinistre.Fait, len(lignes))
	for i, l := range lignes {
		if faits[i], err = r.lireFait(ctx, &contrat, l.Type, l.Forme, l.Le, l.Donnees); err != nil {
			return nil, fmt.Errorf("sinistre %s, fait %d : %w", numero, l.Sequence, err)
		}
	}
	return sinistre.Poursuivre(depuis, faits)
}

// lireFait décode un fait ; le contrat, qui scelle l'IBAN, est celui de la
// déclaration.
func (r faitsRepository) lireFait(ctx context.Context, contrat *string, t string, forme int32, le time.Time, b []byte) (sinistre.Fait, error) {
	// pgx rend l'heure dans le fuseau de la machine ; le dossier la garde
	// en UTC, comme son document.
	f, err := depuisFaitDoc(ctx, r.p, *contrat, sinistre.TypeEvenement(t), forme, le.UTC(), b)
	if err != nil {
		return nil, err
	}
	if o, ok := f.(sinistre.DossierOuvert); ok {
		*contrat = o.Contrat
	}
	return f, nil
}

func (r faitsRepository) DuContrat(ctx context.Context, contrat string) ([]*sinistre.Sinistre, error) {
	numeros, err := r.q.NumerosDuContrat(ctx, contrat)
	if err != nil {
		return nil, fmt.Errorf("sinistres du contrat %s : %w", contrat, err)
	}
	out := make([]*sinistre.Sinistre, 0, len(numeros))
	for _, n := range numeros {
		s, err := r.Lire(ctx, n)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// Faits rend les faits d'un dossier, dans l'ordre : sa vie entière, telle
// qu'elle a eu lieu, pour qui doit la relire (un médiateur, un auditeur).
func (u *UnitOfWork) Faits(ctx context.Context, numero string) ([]sinistre.Fait, error) {
	r := faitsRepository{q: db.New(u.pool), p: donnees{u.coffre}}
	lignes, err := r.q.FaitsDuDossier(ctx, db.FaitsDuDossierParams{Numero: numero})
	if err != nil {
		return nil, fmt.Errorf("faits du sinistre %s : %w", numero, err)
	}
	contrat := ""
	faits := make([]sinistre.Fait, len(lignes))
	for i, l := range lignes {
		if faits[i], err = r.lireFait(ctx, &contrat, l.Type, l.Forme, l.Le, l.Donnees); err != nil {
			return nil, fmt.Errorf("sinistre %s, fait %d : %w", numero, l.Sequence, err)
		}
	}
	return faits, nil
}

// ReconstruireSinistres réécrit la table sinistres, la projection, à partir
// des seuls faits : elle les lit tous, dans l'ordre d'écriture, par lots,
// rejoue chaque dossier, et l'écrit. Elle garde les faits en mémoire : de
// quoi reconstruire quelques milliers de dossiers, pas des millions (il
// faudrait alors projeter dossier par dossier, ou par plages de numéros).
// Elle rend le nombre de dossiers et de faits relus.
func (u *UnitOfWork) ReconstruireSinistres(ctx context.Context) (dossiers, faits int, err error) {
	r := faitsRepository{q: db.New(u.pool), p: donnees{u.coffre}}
	parDossier := map[string][]sinistre.Fait{}
	contrats := map[string]string{}
	var ordre []string
	for apres := int64(0); ; {
		lot, err := r.q.TousLesFaits(ctx, db.TousLesFaitsParams{Apres: apres, Combien: 1000})
		if err != nil {
			return 0, 0, fmt.Errorf("relire les faits : %w", err)
		}
		if len(lot) == 0 {
			break
		}
		for _, l := range lot {
			if _, vu := parDossier[l.Numero]; !vu {
				ordre = append(ordre, l.Numero)
			}
			c := contrats[l.Numero]
			f, err := r.lireFait(ctx, &c, l.Type, l.Forme, l.Le, l.Donnees)
			if err != nil {
				return 0, 0, fmt.Errorf("sinistre %s, fait %d : %w", l.Numero, l.Sequence, err)
			}
			contrats[l.Numero] = c
			parDossier[l.Numero] = append(parDossier[l.Numero], f)
			apres = l.Position
			faits++
		}
	}
	for debut := 0; debut < len(ordre); debut += 100 {
		lot := ordre[debut:min(debut+100, len(ordre))]
		err := pgx.BeginTxFunc(ctx, u.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
			w := faitsRepository{q: db.New(tx), p: r.p}
			for _, n := range lot {
				s, err := sinistre.Rejouer(parDossier[n])
				if err != nil {
					return err
				}
				if err := w.projeter(ctx, s); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return 0, 0, err
		}
	}
	return len(ordre), faits, nil
}
