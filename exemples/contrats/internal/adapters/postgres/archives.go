package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres/db"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
)

// archiveRepository range les documents remis (chapitre V.13). La table
// refuse elle-même toute modification : le dépôt n'a qu'à ajouter et lire.
type archiveRepository struct{ q *db.Queries }

func (r archiveRepository) Deposer(ctx context.Context, a document.Archive) (bool, error) {
	n, err := r.q.DeposerArchive(ctx, db.DeposerArchiveParams{Empreinte: a.Empreinte, Genre: a.Genre, Objet: a.Objet,
		Contenu: a.Contenu, Kid: a.Signature.Kid, SigneLe: a.Signature.Le, Signature: a.Signature.Valeur,
		ArchiveLe: a.ArchiveLe, ConserverJusqua: jour(a.ConserverJusqua, true)})
	if err != nil {
		return false, fmt.Errorf("archiver %.12s… : %w", a.Empreinte, err)
	}
	return n == 1, nil
}

func (r archiveRepository) Lire(ctx context.Context, empreinte string) (document.Archive, error) {
	l, err := r.q.LireArchive(ctx, empreinte)
	if errors.Is(err, pgx.ErrNoRows) {
		return document.Archive{}, fmt.Errorf("archive %.12s… : %w", empreinte, app.ErrIntrouvable)
	}
	if err != nil {
		return document.Archive{}, err
	}
	return versArchive(l), nil
}

func (r archiveRepository) DeLObjet(ctx context.Context, objet string) ([]document.Archive, error) {
	lignes, err := r.q.ArchivesDeLObjet(ctx, objet)
	if err != nil {
		return nil, err
	}
	out := make([]document.Archive, len(lignes))
	for i, l := range lignes {
		out[i] = versArchive(l)
	}
	return out, nil
}

func versArchive(l db.Archive) document.Archive {
	return document.Archive{Empreinte: l.Empreinte, Genre: l.Genre, Objet: l.Objet, Contenu: l.Contenu,
		Signature: document.Signature{Kid: l.Kid, Le: l.SigneLe.UTC(), Valeur: l.Signature},
		ArchiveLe: l.ArchiveLe.UTC(), ConserverJusqua: l.ConserverJusqua.Time}
}
