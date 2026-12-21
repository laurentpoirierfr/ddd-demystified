package sinistre

import (
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// TypeEvenement nomme ce qui est arrivé au dossier, au passé.
type TypeEvenement string

// Les événements d'un sinistre. Chacun accompagne une ligne de l'historique.
const (
	EvtDeclare               TypeEvenement = "declare"
	EvtRefuse                TypeEvenement = "refuse"
	EvtExpertise             TypeEvenement = "expertise"
	EvtReglementDemande      TypeEvenement = "reglement-demande"
	EvtRegle                 TypeEvenement = "regle"
	EvtReglementRejete       TypeEvenement = "reglement-rejete"
	EvtCoordonneesRectifiees TypeEvenement = "coordonnees-rectifiees"
	EvtAnnulationDemandee    TypeEvenement = "annulation-demandee"
	EvtRecoursEngage         TypeEvenement = "recours-engage"
	EvtExpertRelance         TypeEvenement = "expert-relance"
	EvtReglementRelance      TypeEvenement = "reglement-relance"
	EvtDossierEscalade       TypeEvenement = "dossier-escalade"
	EvtExpertMissionne       TypeEvenement = "expert-missionne"
)

// Evenement est publié dans le journal des sinistres, pour qui veut lire
// les dossiers autrement que Sinistres ne les écrit (le tableau de bord du
// chapitre V.6). Il porte l'état du dossier après le changement, et pas
// seulement le changement : un lecteur n'a pas besoin des événements
// précédents pour le comprendre.
type Evenement struct {
	Type TypeEvenement
	// Sequence est le rang de l'événement dans la vie du dossier (1 pour la
	// déclaration) : un lecteur écarte ce qu'il a déjà appliqué.
	Sequence int
	Le       time.Time
	Dossier  Resume
}

// Resume est l'état d'un dossier, tel qu'il est publié : sans l'IBAN, ni
// la description, ni l'historique.
type Resume struct {
	Numero, Contrat string
	Nature          couverture.Nature
	Survenu         time.Time
	DeclareLe       time.Time
	Etat            Etat
	Motif           string
	Indemnite       valeur.Montant
	Escalade        bool
}

func (s *Sinistre) resume() Resume {
	return Resume{Numero: s.numero, Contrat: s.contrat, Nature: s.nature, Survenu: s.survenu, DeclareLe: s.declareLe,
		Etat: s.etat, Motif: s.motif, Indemnite: s.indemnite, Escalade: s.escalade}
}
