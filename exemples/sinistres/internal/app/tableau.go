package app

import (
	"context"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// Le côté lecture (chapitre V.6). Il ne passe ni par l'agrégat, ni par
// l'unité de travail : une projection écrit un modèle fait pour la lecture,
// à partir du journal des sinistres, et l'API le lit tel quel. Il n'y a
// rien à protéger ici, aucune règle à faire respecter : les décisions ont
// été prises du côté écriture.

// Les consommateurs du journal des sinistres : chacun a son groupe, et lit
// le journal à son rythme.
const (
	ConsommateurTableau = "tableau"
	ConsommateurDelais  = "delais-expertise"
)

// Projection applique un événement du journal à un modèle de lecture.
// Elle renvoie faux si l'événement était déjà appliqué (relivré, ou relu).
type Projection interface {
	Appliquer(ctx context.Context, e sinistre.Evenement) (bool, error)
}

// Tableau est le tableau de bord du gestionnaire de sinistres.
type Tableau struct {
	// AJourAu est la date du dernier événement appliqué : le tableau dit
	// de quand il date.
	AJourAu    time.Time
	Evenements int64
	Compteurs  []Compteur
	// Escalades : les dossiers ouverts confiés à un gestionnaire senior,
	// du plus ancien au plus récent.
	Escalades []DossierTableau
}

// Compteur : le nombre de dossiers d'une nature à un état, et leurs
// indemnités.
type Compteur struct {
	Nature, Etat string
	Nombre       int64
	Indemnites   valeur.Montant
}

// DossierTableau est une ligne du tableau.
type DossierTableau struct {
	Numero, Contrat, Nature, Etat string
	DeclareLe, DerniereAction     time.Time
	Indemnite                     valeur.Montant
}

// DelaiExpertise : le délai moyen entre la déclaration et le rapport de
// l'expert, pour les dossiers déclarés un mois donné.
type DelaiExpertise struct {
	Mois     time.Time
	Dossiers int64
	Jours    float64
}

// LectureTableau lit le modèle de lecture.
type LectureTableau interface {
	Tableau(ctx context.Context) (Tableau, error)
	DelaisExpertise(ctx context.Context) ([]DelaiExpertise, error)
}

// Journal publie les événements des sinistres, dans la transaction qui les
// produit (une outbox, relayée vers le topic sinistres).
type Journal interface {
	Publier(ctx context.Context, evenements ...sinistre.Evenement) error
}
