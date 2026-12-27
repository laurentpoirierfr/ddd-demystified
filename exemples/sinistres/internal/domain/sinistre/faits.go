package sinistre

import (
	"fmt"
	"slices"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Fait est ce qui est arrivé au dossier, avec tout ce qu'il faut pour le
// rejouer (chapitre V.11). Les commandes décident et enregistrent des faits ;
// seul appliquer change l'état, en lisant un fait. Rejouer les faits d'un
// dossier, dans l'ordre, le refait tel qu'il était.
//
// Un fait porte le résultat de la décision, pas de quoi la reprendre :
// l'expertise garde l'indemnité calculée ce jour-là. Rejouer un dossier
// de 2026 avec les règles de 2030 ne doit pas changer ce qui a été payé.
type Fait interface {
	Type() TypeEvenement
	Date() time.Time
}

// DossierOuvert : le dossier est ouvert. Motif n'est pas vide si la couverture a
// refusé le sinistre ; Garantie est alors nulle.
type DossierOuvert struct {
	Le          time.Time
	Numero      string
	Contrat     string
	Nature      couverture.Nature
	Survenu     time.Time
	Description string
	IBAN        valeur.IBAN
	Garantie    couverture.Garantie
	Motif       string
}

// Cause dit pourquoi un dossier est refusé, ou pourquoi un recours ou une
// escalade a lieu : la suite du dossier ne change pas, son historique si.
type Cause string

// Les causes.
const (
	ParLaCouverture    Cause = "couverture"  // la déclaration n'est pas couverte
	ParLaResiliation   Cause = "resiliation" // le contrat a pris fin avant le sinistre
	ParLeRejet         Cause = "rejet"       // le virement a été rejeté pendant l'annulation
	ParLAnnulation     Cause = "annulation"  // le virement a été annulé à temps
	ParLeVirementParti Cause = "virement"    // le virement était parti avant l'annulation
	ParLExpertise      Cause = "expertise"   // pas de rapport d'expert
	ParLeReglement     Cause = "reglement"   // pas de réponse au règlement
)

// DossierRefuse : le dossier est refusé, rien ne sera payé.
type DossierRefuse struct {
	Le      time.Time
	Motif   string
	Cause   Cause
	Demande string // la demande rejetée ou annulée, s'il y en avait une
}

// ExpertiseRendue : le rapport de l'expert, et l'indemnité calculée ce jour-là.
type ExpertiseRendue struct {
	Le        time.Time
	Dommages  valeur.Montant
	Retenus   valeur.Montant // après vétusté
	Indemnite valeur.Montant
}

// ExpertMissionne : un expert est chargé du dossier.
type ExpertMissionne struct {
	Le     time.Time
	Expert string
}

// CoordonneesRectifiees : l'assuré a donné un nouvel IBAN.
type CoordonneesRectifiees struct {
	Le   time.Time
	IBAN valeur.IBAN
}

// ReglementEnvoye : Indemnisation doit payer ce montant sur ce compte.
type ReglementEnvoye struct {
	Le      time.Time
	Demande string
	Montant valeur.Montant
	IBAN    valeur.IBAN
}

// IndemnitePayee : le virement est parti.
type IndemnitePayee struct {
	Le       time.Time
	Demande  string
	Effectue time.Time
}

// VirementRejete : la banque a rejeté le virement.
type VirementRejete struct {
	Le      time.Time
	Demande string
	Motif   string
}

// AnnulationEnvoyee : le contrat a pris fin avant le sinistre ; le
// règlement en cours doit être annulé.
type AnnulationEnvoyee struct {
	Le      time.Time
	Demande string
	Motif   string
}

// RecoursEngage : une indemnité payée à tort doit être recouvrée.
type RecoursEngage struct {
	Le      time.Time
	Demande string
	Montant valeur.Montant
	Motif   string
	Cause   Cause
}

// ExpertRelance : pas de rapport après Jours jours.
type ExpertRelance struct {
	Le    time.Time
	Jours int
}

// ReglementRelance : la demande, sans réponse, est renvoyée.
type ReglementRelance struct {
	Le      time.Time
	Demande string
	Relance int
}

// DossierEscalade : le dossier passe à un gestionnaire senior.
type DossierEscalade struct {
	Le       time.Time
	Cause    Cause
	Jours    int    // sans rapport d'expert depuis Jours jours
	Demande  string // ou : cette demande sans réponse
	Relances int    // après ce nombre de relances
}

func (f DossierOuvert) Type() TypeEvenement         { return EvtDeclare }
func (f DossierRefuse) Type() TypeEvenement         { return EvtRefuse }
func (f ExpertiseRendue) Type() TypeEvenement       { return EvtExpertise }
func (f ExpertMissionne) Type() TypeEvenement       { return EvtExpertMissionne }
func (f CoordonneesRectifiees) Type() TypeEvenement { return EvtCoordonneesRectifiees }
func (f ReglementEnvoye) Type() TypeEvenement       { return EvtReglementDemande }
func (f IndemnitePayee) Type() TypeEvenement        { return EvtRegle }
func (f VirementRejete) Type() TypeEvenement        { return EvtReglementRejete }
func (f AnnulationEnvoyee) Type() TypeEvenement     { return EvtAnnulationDemandee }
func (f RecoursEngage) Type() TypeEvenement         { return EvtRecoursEngage }
func (f ExpertRelance) Type() TypeEvenement         { return EvtExpertRelance }
func (f ReglementRelance) Type() TypeEvenement      { return EvtReglementRelance }
func (f DossierEscalade) Type() TypeEvenement       { return EvtDossierEscalade }

func (f DossierOuvert) Date() time.Time         { return f.Le }
func (f DossierRefuse) Date() time.Time         { return f.Le }
func (f ExpertiseRendue) Date() time.Time       { return f.Le }
func (f ExpertMissionne) Date() time.Time       { return f.Le }
func (f CoordonneesRectifiees) Date() time.Time { return f.Le }
func (f ReglementEnvoye) Date() time.Time       { return f.Le }
func (f IndemnitePayee) Date() time.Time        { return f.Le }
func (f VirementRejete) Date() time.Time        { return f.Le }
func (f AnnulationEnvoyee) Date() time.Time     { return f.Le }
func (f RecoursEngage) Date() time.Time         { return f.Le }
func (f ExpertRelance) Date() time.Time         { return f.Le }
func (f ReglementRelance) Date() time.Time      { return f.Le }
func (f DossierEscalade) Date() time.Time       { return f.Le }

// appliquer change l'état du dossier selon le fait, et écrit sa ligne
// d'historique. Il ne décide rien et ne refuse rien : le fait a eu lieu.
func (s *Sinistre) appliquer(f Fait) {
	var quoi string
	switch f := f.(type) {
	case DossierOuvert:
		s.numero, s.contrat, s.nature, s.survenu, s.declareLe = f.Numero, f.Contrat, f.Nature, f.Survenu, f.Le
		s.description, s.iban, s.garantie = f.Description, f.IBAN, f.Garantie
		s.etat, s.motif = EnExpertise, f.Motif
		if f.Motif != "" {
			// L'événement « déclaré » porte déjà l'issue : refusé.
			s.etat = Refuse
		}
		quoi = fmt.Sprintf("déclaration : %s le %s", f.Nature, f.Survenu.Format("02/01/2006"))
	case DossierRefuse:
		s.etat, s.motif = Refuse, f.Motif
		switch f.Cause {
		case ParLeRejet:
			quoi = fmt.Sprintf("règlement %s rejeté, rien n'a été payé : dossier refusé", f.Demande)
		case ParLAnnulation:
			quoi = fmt.Sprintf("règlement %s annulé avant le virement : dossier refusé", f.Demande)
		default:
			quoi = "refusé : " + f.Motif
		}
	case ExpertiseRendue:
		s.dommages, s.indemnite = f.Dommages, f.Indemnite
		if f.Indemnite.EstNul() {
			s.etat = SansIndemnite
		}
		vetuste := ""
		if s.garantie.Vetuste > 0 {
			vetuste = fmt.Sprintf(", vétusté %d %% → %s", s.garantie.Vetuste, f.Retenus)
		}
		quoi = fmt.Sprintf("expertise : dommages %s%s, franchise %s, plafond %s → indemnité %s",
			f.Dommages, vetuste, s.garantie.Franchise.Sur(f.Retenus), s.garantie.Plafond, f.Indemnite)
	case ExpertMissionne:
		s.expert = f.Expert
		quoi = "expert missionné : " + f.Expert
	case CoordonneesRectifiees:
		s.iban = f.IBAN
		quoi = "coordonnées rectifiées : " + masque(f.IBAN)
	case ReglementEnvoye:
		s.reglements++
		s.relances = 0
		s.etat, s.indemnite, s.iban = ReglementDemande, f.Montant, f.IBAN
		quoi = fmt.Sprintf("règlement %s demandé : %s sur %s", f.Demande, f.Montant, masque(f.IBAN))
	case IndemnitePayee:
		s.etat = Regle
		quoi = fmt.Sprintf("règlement %s effectué le %s", f.Demande, f.Effectue.Format("02/01/2006"))
	case VirementRejete:
		s.etat, s.motif = CoordonneesARectifier, f.Motif
		quoi = fmt.Sprintf("règlement %s rejeté : %s ; coordonnées à rectifier", f.Demande, f.Motif)
	case AnnulationEnvoyee:
		s.etat, s.motif = AnnulationDemandee, f.Motif
		quoi = fmt.Sprintf("%s : annulation du règlement %s demandée", f.Motif, f.Demande)
	case RecoursEngage:
		s.etat, s.motif = ARecouvrer, f.Motif
		if f.Cause == ParLeVirementParti {
			quoi = fmt.Sprintf("règlement %s effectué avant l'annulation : recours engagé pour %s", f.Demande, f.Montant)
		} else {
			quoi = fmt.Sprintf("%s : recours engagé pour %s", f.Motif, f.Montant)
		}
	case ExpertRelance:
		quoi = fmt.Sprintf("expert relancé : pas de rapport après %d jours", f.Jours)
	case ReglementRelance:
		s.relances = f.Relance
		quoi = fmt.Sprintf("règlement %s sans réponse : demande renvoyée (relance %d)", f.Demande, f.Relance)
	case DossierEscalade:
		s.escalade = true
		if f.Cause == ParLeReglement {
			quoi = fmt.Sprintf("règlement %s sans réponse après %d relances : dossier confié à un gestionnaire senior", f.Demande, f.Relances)
		} else {
			quoi = fmt.Sprintf("dossier confié à un gestionnaire senior : pas de rapport après %d jours", f.Jours)
		}
	default:
		panic(fmt.Sprintf("fait inconnu : %T", f))
	}
	s.historique = append(s.historique, Trace{f.Date(), quoi})
}

// enregistrer applique un fait nouveau, le garde pour le dépôt, et publie
// l'événement qui l'accompagne : il porte l'état nouveau du dossier.
func (s *Sinistre) enregistrer(f Fait) {
	s.appliquer(f)
	s.nouveaux = append(s.nouveaux, f)
	s.evenements = append(s.evenements, Evenement{Type: f.Type(), Sequence: len(s.historique), Le: f.Date(), Dossier: s.resume()})
}

// Rejouer refait un dossier à partir de ses faits, dans l'ordre où ils ont
// eu lieu. Rien n'est décidé, rien n'est publié, aucune commande ne part :
// tout cela a eu lieu la première fois. Sa version est le nombre de faits.
func Rejouer(faits []Fait) (*Sinistre, error) {
	return Poursuivre(nil, faits)
}

// Poursuivre rejoue les faits venus après un instantané (une photo du
// dossier prise à sa version) ; nil : depuis le début.
func Poursuivre(instantane *Photo, faits []Fait) (*Sinistre, error) {
	s := &Sinistre{}
	if instantane != nil {
		s = Reconstituer(*instantane)
	}
	for i, f := range faits {
		_, ouvre := f.(DossierOuvert)
		if attendu := i == 0 && instantane == nil; ouvre != attendu {
			return nil, fmt.Errorf("dossier %s : fait %d (%s) hors de sa place", s.numero, s.version+i+1, f.Type())
		}
		s.appliquer(f)
	}
	s.version += len(faits)
	return s, nil
}

// Nouveaux rend les faits enregistrés depuis la lecture du dossier, que le
// dépôt d'événements ajoute à la suite des anciens.
func (s *Sinistre) Nouveaux() []Fait { return slices.Clone(s.nouveaux) }

// masque rend l'IBAN masqué pour l'historique ; un IBAN effacé (sa clé a
// été oubliée, chapitre VII.5) le dit.
func masque(i valeur.IBAN) string {
	if i == (valeur.IBAN{}) {
		return "(IBAN effacé)"
	}
	return i.Masque()
}
