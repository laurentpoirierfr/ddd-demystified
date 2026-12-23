// Package sinistre est le cœur du processus d'indemnisation : un sinistre
// déclaré par un assuré, expertisé, puis réglé par le contexte
// Indemnisation. Le sinistre est aussi l'orchestrateur de la saga : il sait
// où en est le processus, décide de l'étape suivante, et dit quelles
// commandes envoyer à Indemnisation et quelles échéances surveiller. Il ne
// sait ni comment elles partent, ni comment le temps passe : l'application
// les lui apporte.
package sinistre

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Etat d'un sinistre : l'étape où en est la saga.
type Etat string

const (
	// EnExpertise : déclaré et couvert ; on attend le rapport de l'expert.
	EnExpertise Etat = "en_expertise"
	// ReglementDemande : l'indemnité est chiffrée, Indemnisation doit la payer.
	ReglementDemande Etat = "reglement_demande"
	// CoordonneesARectifier : la banque a rejeté le virement ; on attend un
	// nouvel IBAN de l'assuré.
	CoordonneesARectifier Etat = "coordonnees_a_rectifier"
	// Regle : l'indemnité est payée. Fin heureuse de la saga.
	Regle Etat = "regle"
	// SansIndemnite : les dommages ne dépassent pas la franchise.
	SansIndemnite Etat = "sans_indemnite"
	// Refuse : le contrat ne couvre pas le sinistre ; rien n'est payé.
	Refuse Etat = "refuse"
	// AnnulationDemandee : le contrat a été résilié avant le sinistre alors
	// que le règlement était demandé ; on attend de savoir s'il est parti.
	AnnulationDemandee Etat = "annulation_demandee"
	// ARecouvrer : une indemnité a été payée à tort ; Indemnisation engage
	// le recours contre l'assuré.
	ARecouvrer Etat = "a_recouvrer"
)

// Délais du processus, fixés par les conditions générales et la convention
// de gestion de la compagnie.
const (
	DelaiRelanceExpert    = 10 * 24 * time.Hour
	DelaiEscalade         = 20 * 24 * time.Hour
	DelaiReponseReglement = 3 * 24 * time.Hour
	RelancesReglementMax  = 3
)

// Erreurs des commandes refusées.
var (
	// ErrEtat : la commande n'a pas de sens à cette étape.
	ErrEtat = errors.New("commande impossible à cette étape")
	// ErrDeclaration : la déclaration est incomplète ou incohérente.
	ErrDeclaration = errors.New("déclaration invalide")
	// ErrSurvenuFutur : le sinistre serait survenu après sa déclaration.
	// C'est une ErrDeclaration.
	ErrSurvenuFutur = fmt.Errorf("%w : survenu dans le futur", ErrDeclaration)
	// ErrIBANManquant : pas de compte où verser l'indemnité. C'est une
	// ErrDeclaration.
	ErrIBANManquant = fmt.Errorf("%w : IBAN manquant", ErrDeclaration)
	// ErrMission : l'ordre de mission ne désigne pas d'expert.
	ErrMission = errors.New("mission invalide")
)

// refus est une commande refusée : la règle enfreinte, pour errors.Is, et un
// message qui dit le cas précis.
type refus struct {
	regle error
	msg   string
}

func (r refus) Error() string { return r.msg }
func (r refus) Unwrap() error { return r.regle }

// Trace est une ligne de l'historique du dossier.
type Trace struct {
	Le   time.Time
	Quoi string
}

// Sinistre est un dossier de sinistre, et l'état de sa saga.
type Sinistre struct {
	numero      string
	contrat     string
	nature      couverture.Nature
	survenu     time.Time
	declareLe   time.Time
	description string
	garantie    couverture.Garantie
	iban        valeur.IBAN
	etat        Etat
	motif       string
	dommages    valeur.Montant
	indemnite   valeur.Montant
	reglements  int // numéro du dernier règlement demandé
	relances    int // relances du règlement en cours
	escalade    bool
	expert      string // l'expert missionné (chapitre VII.3)
	historique  []Trace
	version     int

	// Les effets de la dernière commande, que l'application emporte dans la
	// même transaction : les commandes pour Indemnisation, les échéances à
	// surveiller, les événements à publier.
	commandes  []Commande
	echeances  []Echeance
	evenements []Evenement
}

// Declaration est ce que l'assuré déclare.
type Declaration struct {
	Numero      string
	Contrat     string
	Nature      couverture.Nature
	Survenu     time.Time
	Description string
	IBAN        valeur.IBAN
}

// Declarer ouvre un dossier. La couverture du contrat (la vue locale du
// chapitre V.4) décide : un sinistre non couvert est refusé tout de suite,
// avec son motif ; un sinistre couvert part en expertise, et deux échéances
// surveillent le rapport de l'expert.
func Declarer(d Declaration, c *couverture.Couverture, maintenant time.Time) (*Sinistre, error) {
	if d.Survenu.After(maintenant) {
		return nil, refus{ErrSurvenuFutur, fmt.Sprintf("%v : survenu le %s, dans le futur", ErrDeclaration, d.Survenu.Format(time.DateOnly))}
	}
	if d.IBAN == (valeur.IBAN{}) {
		return nil, ErrIBANManquant
	}
	s := &Sinistre{numero: d.Numero, contrat: d.Contrat, nature: d.Nature, survenu: d.Survenu,
		declareLe: maintenant, description: d.Description, iban: d.IBAN}
	// L'état est décidé avant d'écrire la déclaration : l'événement
	// « déclaré » porte déjà l'issue (en expertise, ou refusé).
	g, err := c.Couvre(d.Nature, d.Survenu)
	switch {
	case errors.Is(err, couverture.ErrHorsPeriode), errors.Is(err, couverture.ErrNonCouverte):
		s.etat, s.motif = Refuse, err.Error()
		s.tracer(maintenant, EvtDeclare, "déclaration : %s le %s", d.Nature, d.Survenu.Format("02/01/2006"))
		s.tracer(maintenant, EvtRefuse, "refusé : %s", err)
		return s, nil
	case err != nil:
		return nil, err
	}
	s.garantie, s.etat = g, EnExpertise
	s.tracer(maintenant, EvtDeclare, "déclaration : %s le %s", d.Nature, d.Survenu.Format("02/01/2006"))
	s.planifier(RelanceExpert, maintenant.Add(DelaiRelanceExpert), "")
	s.planifier(EscaladeExpertise, maintenant.Add(DelaiEscalade), "")
	return s, nil
}

// EnregistrerExpertise chiffre l'indemnité à partir des dommages constatés
// par l'expert : la franchise, puis le plafond de la garantie retenue à la
// déclaration. Une indemnité nulle clôt le dossier ; sinon, le règlement
// est demandé à Indemnisation.
func (s *Sinistre) EnregistrerExpertise(dommages valeur.Montant, maintenant time.Time) error {
	if s.etat != EnExpertise {
		return s.refuser("expertise")
	}
	s.dommages = dommages
	retenus := valeur.ApresVetuste(dommages, s.garantie.Vetuste)
	s.indemnite = valeur.Indemnite(retenus, s.garantie.Franchise, s.garantie.Plafond)
	if s.indemnite.EstNul() {
		s.etat = SansIndemnite
	}
	vetuste := ""
	if s.garantie.Vetuste > 0 {
		vetuste = fmt.Sprintf(", vétusté %d %% → %s", s.garantie.Vetuste, retenus)
	}
	s.tracer(maintenant, EvtExpertise, "expertise : dommages %s%s, franchise %s, plafond %s → indemnité %s",
		dommages, vetuste, s.garantie.Franchise.Sur(retenus), s.garantie.Plafond, s.indemnite)
	if s.etat == EnExpertise {
		s.demanderReglement(maintenant)
	}
	return nil
}

// Missionner confie l'expertise du dossier à un expert, désigné par son
// identifiant. Tant que le dossier attend son rapport ; un nouvel ordre de
// mission remplace le précédent.
func (s *Sinistre) Missionner(expert string, maintenant time.Time) error {
	if s.etat != EnExpertise {
		return s.refuser("mission d'expertise")
	}
	if expert == "" {
		return fmt.Errorf("%w : expert non désigné", ErrMission)
	}
	s.expert = expert
	s.tracer(maintenant, EvtExpertMissionne, "expert missionné : %s", expert)
	return nil
}

// RectifierCoordonnees reprend le règlement avec le nouvel IBAN de l'assuré,
// après un rejet de la banque. C'est une nouvelle demande : l'ancienne est
// close.
func (s *Sinistre) RectifierCoordonnees(iban valeur.IBAN, maintenant time.Time) error {
	if s.etat != CoordonneesARectifier {
		return s.refuser("rectification des coordonnées")
	}
	s.iban = iban
	s.tracer(maintenant, EvtCoordonneesRectifiees, "coordonnées rectifiées : %s", iban.Masque())
	s.demanderReglement(maintenant)
	return nil
}

func (s *Sinistre) demanderReglement(maintenant time.Time) {
	s.reglements++
	s.relances = 0
	s.etat = ReglementDemande
	s.commandes = append(s.commandes, s.reglement())
	s.planifier(RelanceReglement, maintenant.Add(DelaiReponseReglement), s.Demande())
	s.tracer(maintenant, EvtReglementDemande, "règlement %s demandé : %s sur %s", s.Demande(), s.indemnite, s.iban.Masque())
}

func (s *Sinistre) reglement() ReglerIndemnite {
	return ReglerIndemnite{DemandeID: s.Demande(), Sinistre: s.numero, Contrat: s.contrat, Montant: s.indemnite, IBAN: s.iban}
}

// Recevoir applique une réponse d'Indemnisation. Une réponse qui ne porte
// pas sur la demande en cours (une demande remplacée, un doublon) est
// périmée : elle ne change rien, et Recevoir renvoie faux.
func (s *Sinistre) Recevoir(r Reponse, maintenant time.Time) bool {
	if r.Demande() != s.Demande() {
		return false
	}
	switch r := r.(type) {
	case ReglementEffectue:
		switch s.etat {
		case ReglementDemande:
			s.etat = Regle
			s.tracer(maintenant, EvtRegle, "règlement %s effectué le %s", r.DemandeID, r.Le.Format("02/01/2006"))
			return true
		case AnnulationDemandee:
			// Trop tard : le virement était parti. La compensation change de
			// nature : on ne peut plus annuler, il faut recouvrer.
			s.etat = ARecouvrer
			s.commandes = append(s.commandes, RecouvrerIndemnite{DemandeID: r.DemandeID, Sinistre: s.numero, Montant: s.indemnite, Motif: s.motif})
			s.tracer(maintenant, EvtRecoursEngage, "règlement %s effectué avant l'annulation : recours engagé pour %s", r.DemandeID, s.indemnite)
			return true
		}
	case ReglementRejete:
		switch s.etat {
		case ReglementDemande:
			s.etat, s.motif = CoordonneesARectifier, r.Motif
			s.tracer(maintenant, EvtReglementRejete, "règlement %s rejeté : %s ; coordonnées à rectifier", r.DemandeID, r.Motif)
			return true
		case AnnulationDemandee:
			s.etat = Refuse
			s.tracer(maintenant, EvtRefuse, "règlement %s rejeté, rien n'a été payé : dossier refusé", r.DemandeID)
			return true
		}
	case ReglementAnnule:
		if s.etat == AnnulationDemandee {
			s.etat = Refuse
			s.tracer(maintenant, EvtRefuse, "règlement %s annulé avant le virement : dossier refusé", r.DemandeID)
			return true
		}
	}
	return false
}

// ContratClos applique la résiliation du contrat. Si le contrat a pris fin
// avant le sinistre, celui-ci n'était pas couvert : la saga est compensée
// selon l'étape atteinte. Rien à faire si le sinistre est survenu avant la
// fin, ni si le dossier est déjà clos. Renvoie vrai si le dossier a changé.
func (s *Sinistre) ContratClos(fin time.Time, maintenant time.Time) bool {
	if s.survenu.Before(fin) {
		return false
	}
	motif := fmt.Sprintf("contrat résilié au %s, avant le sinistre", fin.Format("02/01/2006"))
	switch s.etat {
	case EnExpertise, CoordonneesARectifier:
		s.etat, s.motif = Refuse, motif
		s.tracer(maintenant, EvtRefuse, "refusé : %s", motif)
	case ReglementDemande:
		s.etat, s.motif = AnnulationDemandee, motif
		s.commandes = append(s.commandes, AnnulerReglement{DemandeID: s.Demande(), Sinistre: s.numero})
		s.tracer(maintenant, EvtAnnulationDemandee, "%s : annulation du règlement %s demandée", motif, s.Demande())
	case Regle:
		s.etat, s.motif = ARecouvrer, motif
		s.commandes = append(s.commandes, RecouvrerIndemnite{DemandeID: s.Demande(), Sinistre: s.numero, Montant: s.indemnite, Motif: motif})
		s.tracer(maintenant, EvtRecoursEngage, "%s : recours engagé pour %s", motif, s.indemnite)
	default:
		return false
	}
	return true
}

// Echoir applique une échéance arrivée à son terme. Une échéance devenue
// sans objet (le rapport est arrivé, le règlement a répondu) ne fait rien,
// et Echoir renvoie faux : les échéances ne sont jamais annulées, elles
// vérifient en échéant si elles ont encore un sens.
func (s *Sinistre) Echoir(e Echeance, maintenant time.Time) bool {
	switch e.Type {
	case RelanceExpert:
		if s.etat == EnExpertise {
			s.tracer(maintenant, EvtExpertRelance, "expert relancé : pas de rapport après %d jours", jours(maintenant.Sub(s.declareLe)))
			return true
		}
	case EscaladeExpertise:
		if s.etat == EnExpertise && !s.escalade {
			s.escalade = true
			s.tracer(maintenant, EvtDossierEscalade, "dossier confié à un gestionnaire senior : pas de rapport après %d jours", jours(maintenant.Sub(s.declareLe)))
			return true
		}
	case RelanceReglement:
		if s.etat != ReglementDemande || e.Ref != s.Demande() {
			return false
		}
		if s.relances >= RelancesReglementMax {
			if s.escalade {
				return false
			}
			s.escalade = true
			s.tracer(maintenant, EvtDossierEscalade, "règlement %s sans réponse après %d relances : dossier confié à un gestionnaire senior", s.Demande(), s.relances)
			return true
		}
		// La même demande, renvoyée telle quelle : Indemnisation reconnaît
		// son identifiant et ne paie pas deux fois.
		s.relances++
		s.commandes = append(s.commandes, s.reglement())
		s.planifier(RelanceReglement, maintenant.Add(DelaiReponseReglement), s.Demande())
		s.tracer(maintenant, EvtReglementRelance, "règlement %s sans réponse : demande renvoyée (relance %d)", s.Demande(), s.relances)
		return true
	}
	return false
}

func jours(d time.Duration) int { return int(d.Hours() / 24) }

func (s *Sinistre) refuser(quoi string) error {
	return fmt.Errorf("%w : %s d'un sinistre à l'état %s", ErrEtat, quoi, s.etat)
}

// tracer écrit une ligne de l'historique, et l'événement qui l'accompagne.
// Il s'appelle après le changement d'état : l'événement porte l'état
// nouveau.
func (s *Sinistre) tracer(le time.Time, t TypeEvenement, format string, args ...any) {
	s.historique = append(s.historique, Trace{le, fmt.Sprintf(format, args...)})
	s.evenements = append(s.evenements, Evenement{Type: t, Sequence: len(s.historique), Le: le, Dossier: s.resume()})
}

func (s *Sinistre) planifier(t TypeEcheance, le time.Time, ref string) {
	s.echeances = append(s.echeances, Echeance{Sinistre: s.numero, Type: t, Le: le, Ref: ref})
}

// Demande identifie le règlement en cours : S-000001/R2 pour le deuxième.
func (s *Sinistre) Demande() string {
	if s.reglements == 0 {
		return ""
	}
	return fmt.Sprintf("%s/R%d", s.numero, s.reglements)
}

// Effets renvoie les commandes, les échéances et les événements produits
// depuis le dernier appel, et les oublie.
func (s *Sinistre) Effets() ([]Commande, []Echeance, []Evenement) {
	c, e, v := s.commandes, s.echeances, s.evenements
	s.commandes, s.echeances, s.evenements = nil, nil, nil
	return c, e, v
}

// Accesseurs.
func (s *Sinistre) Numero() string                { return s.numero }
func (s *Sinistre) Contrat() string               { return s.contrat }
func (s *Sinistre) Nature() couverture.Nature     { return s.nature }
func (s *Sinistre) Survenu() time.Time            { return s.survenu }
func (s *Sinistre) Etat() Etat                    { return s.etat }
func (s *Sinistre) Motif() string                 { return s.motif }
func (s *Sinistre) Indemnite() valeur.Montant     { return s.indemnite }
func (s *Sinistre) IBAN() valeur.IBAN             { return s.iban }
func (s *Sinistre) Escalade() bool                { return s.escalade }
func (s *Sinistre) Expert() string                { return s.expert }
func (s *Sinistre) Historique() []Trace           { return slices.Clone(s.historique) }
func (s *Sinistre) Version() int                  { return s.version }
func (s *Sinistre) Garantie() couverture.Garantie { return s.garantie }

// Photo est l'état complet d'un sinistre, pour la persistance.
type Photo struct {
	Numero, Contrat     string
	Nature              couverture.Nature
	Survenu, DeclareLe  time.Time
	Description         string
	Garantie            couverture.Garantie
	IBAN                valeur.IBAN
	Etat                Etat
	Motif               string
	Dommages, Indemnite valeur.Montant
	Reglements          int
	Relances            int
	Escalade            bool
	Expert              string
	Historique          []Trace
	Version             int
}

// Photo renvoie l'état du sinistre.
func (s *Sinistre) Photo() Photo {
	return Photo{s.numero, s.contrat, s.nature, s.survenu, s.declareLe, s.description, s.garantie, s.iban,
		s.etat, s.motif, s.dommages, s.indemnite, s.reglements, s.relances, s.escalade, s.expert, s.Historique(), s.version}
}

// Reconstituer refait un sinistre lu en base.
func Reconstituer(p Photo) *Sinistre {
	return &Sinistre{numero: p.Numero, contrat: p.Contrat, nature: p.Nature, survenu: p.Survenu, declareLe: p.DeclareLe,
		description: p.Description, garantie: p.Garantie, iban: p.IBAN, etat: p.Etat, motif: p.Motif,
		dommages: p.Dommages, indemnite: p.Indemnite, reglements: p.Reglements, relances: p.Relances,
		escalade: p.Escalade, expert: p.Expert, historique: slices.Clone(p.Historique), version: p.Version}
}
