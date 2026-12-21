package postgres_test

import (
	"context"

	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/testenv"
)

var (
	lefebvre = acces.Acteur{ID: "u-lefebvre", Identifiant: "lefebvre", Roles: []acces.Role{acces.Gestionnaire}}
	garnier  = acces.Acteur{ID: "u-garnier", Identifiant: "garnier", Roles: []acces.Role{acces.Gestionnaire, acces.Senior}}
	durand   = acces.Acteur{ID: "u-durand", Identifiant: "durand", Courriel: "durand@example.com", Roles: []acces.Role{acces.Assure}}
)

func outbox(tx pgx.Tx) app.Outbox { return messaging.NewOutbox(tx, watermill.NopLogger{}) }

func comme(a acces.Acteur) context.Context { return acces.DansContexte(context.Background(), a) }

// Les gestes permis sont inscrits avec leur transaction, les refus dans la
// leur ; le journal se relit, se vérifie, et ne se réécrit pas.
func TestAudit(t *testing.T) {
	pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := app.NewContratService(postgres.NewUnitOfWork(pool, outbox).AvecAudit(), time.Now).ExigerAutorisation()

	if _, err := s.Souscrire(comme(lefebvre), souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Modifier(comme(lefebvre), "H-1042", nil, app.ModifierPlafond(contrat.Incendie, valeur.Euros(200_000))); !errors.Is(err, acces.ErrRefuse) {
		t.Fatalf("hors délégation : %v", err)
	}
	if _, err := s.Modifier(comme(garnier), "H-1042", nil, app.ModifierPlafond(contrat.Incendie, valeur.Euros(200_000))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Lire(comme(durand), "H-1042"); !errors.Is(err, app.ErrIntrouvable) {
		t.Fatalf("lecture par un autre assuré : %v", err)
	}

	j, err := postgres.JournalAudit(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	var lignes []string
	for _, e := range j {
		lignes = append(lignes, fmt.Sprintf("%s %s %s %s v%d", e.Acteur, e.Geste, e.Objet, e.Decision, e.Version))
	}
	attendu := []string{"lefebvre souscrire H-1042 permis v1", "lefebvre modifier-plafond H-1042 refusé v0",
		"garnier modifier-plafond H-1042 permis v2", "durand lire-contrat H-1042 introuvable v0"}
	if fmt.Sprint(lignes) != fmt.Sprint(attendu) {
		t.Errorf("journal :\n%v\nattendu :\n%v", lignes, attendu)
	}
	if j[1].Motif == "" {
		t.Error("refus sans motif")
	}
	if _, err := audit.Verifier(j); err != nil {
		t.Errorf("journal intact : %v", err)
	}
	if _, err := pool.Exec(context.Background(), `UPDATE audit SET acteur = 'lefebvre' WHERE seq = 3`); err == nil {
		t.Error("UPDATE accepté sur le journal")
	}
	if _, err := pool.Exec(context.Background(), `DELETE FROM audit`); err == nil {
		t.Error("DELETE accepté sur le journal")
	}
}

// Des gestes concurrents s'enchaînent sans fourche : la tête verrouillée
// les fait passer l'un après l'autre.
func TestAuditConcurrent(t *testing.T) {
	pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	s := app.NewContratService(postgres.NewUnitOfWork(pool, outbox).AvecAudit(), time.Now)
	ctx := comme(garnier)
	const n = 8
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if _, err := s.Souscrire(ctx, souscription(contrat.Numero(fmt.Sprintf("H-%04d", 2000+i)))); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	j, err := postgres.JournalAudit(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := audit.Verifier(j); err != nil || len(j) != n {
		t.Errorf("%d entrées, vérification : %v", len(j), err)
	}
}
