// Package app contient les cas d'usage du contexte Contrats, et les ports
// (interfaces) dont ils ont besoin. Il ne dépend que du domaine : les
// adaptateurs (PostgreSQL, mémoire, Watermill…) implémentent ces
// interfaces, et cmd/ les assemble.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
)

// Erreurs des ports et des cas d'usage, reconnues par errors.Is.
var (
	ErrIntrouvable = errors.New("introuvable")
	// ErrConflit signale une modification concurrente : la version lue n'est
	// plus celle de la base (verrou optimiste).
	ErrConflit = errors.New("modification concurrente")
	// ErrDejaExistant : un contrat de ce numéro existe déjà.
	ErrDejaExistant = errors.New("déjà existant")
	// ErrVersionPerimee : l'appelant a fondé sa demande sur une version qui
	// n'est plus celle du contrat (en-tête If-Match).
	ErrVersionPerimee = errors.New("version périmée")
)

// ContratRepository range les contrats.
type ContratRepository interface {
	Creer(ctx context.Context, c *contrat.Contrat) error
	Lire(ctx context.Context, n contrat.Numero) (*contrat.Contrat, error)
	Lister(ctx context.Context, f Filtre) ([]*contrat.Contrat, error)
	// Enregistrer écrit le contrat modifié, si la base contient encore la
	// version lue (c.Version()), et l'incrémente ; sinon ErrConflit.
	Enregistrer(ctx context.Context, c *contrat.Contrat) error
}

// Filtre filtre et pagine une liste de contrats, par numéro croissant.
type Filtre struct {
	Courriel string         // vide : tous les assurés
	Apres    contrat.Numero // curseur : les contrats de numéro supérieur ; vide : depuis le début
	Limite   int
}

// Outbox enregistre les événements à publier, dans la même transaction que
// les données : un événement n'est publié que si la donnée est enregistrée,
// et il n'est jamais perdu.
type Outbox interface {
	Add(ctx context.Context, evenements ...contrat.Evenement) error
}

// Courrier est l'effet du worker : un courrier envoyé à l'assuré quand son
// contrat change.
type Courrier struct {
	ID           string
	Contrat      contrat.Numero
	Sorte        string // le type de l'événement qui l'a produit
	Destinataire string
	CreeLe       time.Time
}

// CourrierRepository range les courriers envoyés.
type CourrierRepository interface {
	Creer(ctx context.Context, c Courrier) error
	ListerParContrat(ctx context.Context, n contrat.Numero) ([]Courrier, error)
}

// Inbox rend un consommateur idempotent : un message livré deux fois n'est
// traité qu'une fois.
type Inbox interface {
	// MarkProcessed enregistre le message, et renvoie faux s'il l'était déjà.
	MarkProcessed(ctx context.Context, consumer, messageID string) (bool, error)
}

// Repositories donne accès aux dépôts, tous dans la même transaction.
type Repositories struct {
	Contrats  ContratRepository
	Outbox    Outbox
	Courriers CourrierRepository
	Inbox     Inbox
	// Audit : le journal des décisions (chapitre VII.4). Nul : rien n'est
	// inscrit (la base en mémoire des tests).
	Audit Audit
	// Tarifs : les grilles et les devis (chapitre V.9).
	Tarifs TarifRepository
	// Encaissement : les échéanciers et les appels de cotisation (chapitre
	// V.12). Nul dans la base en mémoire.
	Encaissement EncaissementRepository
	// Archives : les documents remis, tels quels (chapitre V.13). Nul dans
	// la base en mémoire.
	Archives ArchiveRepository
}

// ArchiveRepository garde les documents remis : on y ajoute, on y lit,
// rien ne s'y modifie.
type ArchiveRepository interface {
	// Deposer archive le document ; faux s'il l'était déjà (même empreinte).
	Deposer(ctx context.Context, a document.Archive) (bool, error)
	Lire(ctx context.Context, empreinte string) (document.Archive, error)
	DeLObjet(ctx context.Context, objet string) ([]document.Archive, error)
}

// TarifRepository range les grilles de tarif, jamais modifiées, et les
// devis.
type TarifRepository interface {
	ListerGrilles(ctx context.Context, nom string) ([]tarif.Grille, error)
	LireGrille(ctx context.Context, id int64) (tarif.Grille, error)
	PublierGrille(ctx context.Context, g tarif.Grille) (int64, error)
	CreerDevis(ctx context.Context, d tarif.Devis) error
	LireDevis(ctx context.Context, id string) (tarif.Devis, error)
}

// Audit inscrit une décision au journal, dans la transaction du geste.
type Audit interface {
	Inscrire(ctx context.Context, e audit.Entree) error
}

// UnitOfWork exécute f dans une transaction : tout ce que f écrit est
// enregistré si f réussit, et rien sinon.
type UnitOfWork interface {
	Do(ctx context.Context, f func(ctx context.Context, r Repositories) error) error
}
