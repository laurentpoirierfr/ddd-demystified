package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// Avec le coffre, le courriel, l'adresse et l'IBAN sont scellés en base, et
// se lisent en clair par le service. La clé du contrat oubliée, ils sont
// effacés ; le reste de la couverture et du dossier se lit toujours.
func TestDonneesScellees(t *testing.T) {
	ctx := context.Background()
	url := testenv.PostgresURL(t)
	pool, err := postgres.Connect(ctx, url, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	c, err := coffre.Ouvrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Fermer)
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	}).AvecCoffre(c)
	couvertures := app.NewCouvertureService(uow)
	if _, err := couvertures.Handle(ctx, "m1", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	s := app.NewSinistreService(uow, time.Now)
	sin, err := s.Declarer(ctx, app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: "FR76 3000 6000 0112 3456 7890 189"})
	if err != nil {
		t.Fatal(err)
	}

	var brut string
	if err := pool.QueryRow(ctx, `SELECT (SELECT document::text FROM couvertures WHERE contrat = 'H-1042')
		|| (SELECT document::text FROM sinistres WHERE numero = $1)`, sin.Numero()).Scan(&brut); err != nil {
		t.Fatal(err)
	}
	for _, clair := range []string{"martin@example.com", "rue des Lilas", "FR763000600001123456789018"} {
		if strings.Contains(brut, clair) {
			t.Errorf("%q en clair dans la base", clair)
		}
	}
	if n := strings.Count(brut, coffre.Prefixe); n != 3 {
		t.Errorf("%d valeurs scellées, attendu 3 (courriel, adresse, IBAN)", n)
	}

	cv, err := couvertures.Lire(ctx, "H-1042")
	if err != nil || cv.Courriel() != "martin@example.com" || cv.Adresse() != "12 rue des Lilas, Lyon" {
		t.Fatalf("couverture lue : %v", err)
	}
	lu, err := s.Lire(ctx, sin.Numero())
	if err != nil || lu.Photo().IBAN.Masque() != "FR76 **** **** 0189" {
		t.Fatalf("dossier lu : %v", err)
	}

	if _, err := c.Oublier(ctx, "H-1042"); err != nil {
		t.Fatal(err)
	}
	cv, err = couvertures.Lire(ctx, "H-1042")
	if err != nil {
		t.Fatalf("la couverture doit se lire après l'oubli : %v", err)
	}
	if cv.Courriel() != "" || cv.Adresse() != "" || len(cv.Etat().Garanties) != 3 {
		t.Errorf("après l'oubli : courriel %q, adresse %q, %d garanties", cv.Courriel(), cv.Adresse(), len(cv.Etat().Garanties))
	}
	lu, err = s.Lire(ctx, sin.Numero())
	if err != nil {
		t.Fatalf("le dossier doit se lire après l'oubli : %v", err)
	}
	if p := lu.Photo(); p.IBAN.Code() != "" || p.Nature != "degat-des-eaux" {
		t.Errorf("après l'oubli : IBAN %q, nature %q", p.IBAN.Code(), p.Nature)
	}
}
