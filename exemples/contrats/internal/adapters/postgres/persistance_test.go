package postgres_test

// Les tests du chapitre V.2 : ce que le dépôt envoie à PostgreSQL pour une
// commande, une liste sans N+1, et un agrégat par transaction sous
// concurrence. Ils journalisent leurs mesures (go test -v).

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/testenv"
)

// journal retient chaque instruction envoyée à PostgreSQL : le nom de la
// requête sqlc (« -- name: LireContrat :one »), ou le début du SQL.
type journal struct {
	mu     sync.Mutex
	lignes []string
}

func (j *journal) note(s string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.lignes = append(j.lignes, s)
}

func (j *journal) vider() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	l := j.lignes
	j.lignes = nil
	return l
}

func (j *journal) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	sql := strings.TrimSpace(d.SQL)
	if nom, ok := strings.CutPrefix(sql, "-- name: "); ok {
		j.note(strings.Fields(nom)[0])
	} else if f := strings.Fields(sql); strings.EqualFold(f[0], "insert") {
		j.note(strings.Join(f[:3], " ") + " …")
	} else {
		j.note(strings.Join(f, " "))
	}
	return ctx
}

func (j *journal) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (j *journal) TraceCopyFromStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceCopyFromStartData) context.Context {
	j.note(fmt.Sprintf("COPY %s (%s…)", d.TableName.Sanitize(), d.ColumnNames[0]))
	return ctx
}

func (j *journal) TraceCopyFromEnd(context.Context, *pgx.Conn, pgx.TraceCopyFromEndData) {}

// avecJournal ouvre un pool sur une base neuve, dont chaque instruction est
// notée, et une unité de travail qui écrit ses événements dans l'outbox.
func avecJournal(t *testing.T) (*pgxpool.Pool, *postgres.UnitOfWork, *journal) {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(testenv.PostgresURL(t))
	if err != nil {
		t.Fatal(err)
	}
	j := &journal{}
	cfg.ConnConfig.Tracer = j
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow := postgres.NewUnitOfWork(pool, func(tx pgx.Tx) app.Outbox { return messaging.NewOutbox(tx, watermill.NopLogger{}) })
	return pool, uow, j
}

func souscription(n contrat.Numero) app.Souscription {
	e := apptest.Souscrire(&testing.T{}, n, "martin@example.com").Etat()
	return app.Souscription{Numero: n, Assure: e.Assure, Bien: e.Bien, Effet: e.Periode.Debut(), Garanties: e.Garanties}
}

// Une commande, vue de la base : une transaction, l'agrégat lu en deux
// requêtes, écrit en trois, et son événement dans l'outbox.
func TestTraceDUneCommande(t *testing.T) {
	_, uow, j := avecJournal(t)
	s := app.NewContratService(uow, time.Now)
	ctx := context.Background()
	if _, err := s.Souscrire(ctx, souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
	j.vider()
	if _, err := s.Modifier(ctx, "H-1042", nil, app.ModifierPlafond(contrat.DegatDesEaux, valeur.Euros(5000))); err != nil {
		t.Fatal(err)
	}
	lignes := j.vider()
	for i, l := range lignes {
		t.Logf("%2d  %s", i+1, l)
	}
	if len(lignes) < 8 || lignes[0] != "begin" {
		t.Errorf("%v", lignes)
	}
}

// Lister vingt contrats : deux requêtes, quel que soit leur nombre. Les lire
// un par un en coûte deux par contrat.
func TestListerSansNPlusUn(t *testing.T) {
	_, uow, j := avecJournal(t)
	s := app.NewContratService(uow, time.Now)
	ctx := context.Background()
	var nums []contrat.Numero
	for i := range 20 {
		n := contrat.Numero(fmt.Sprintf("H-%d", 2001+i))
		if _, err := s.Souscrire(ctx, souscription(n)); err != nil {
			t.Fatal(err)
		}
		nums = append(nums, n)
	}
	compter := func(f func() error) int {
		j.vider()
		if err := f(); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, l := range j.vider() {
			if l != "begin" && l != "commit" {
				n++
			}
		}
		return n
	}
	liste := compter(func() error {
		p, err := s.Lister(ctx, app.Filtre{Limite: 20})
		if err == nil && len(p.Contrats) != 20 {
			err = fmt.Errorf("%d contrats", len(p.Contrats))
		}
		return err
	})
	unParUn := compter(func() error {
		for _, n := range nums {
			if _, err := s.Lire(ctx, n); err != nil {
				return err
			}
		}
		return nil
	})
	t.Logf("Lister(20)         : %2d requêtes", liste)
	t.Logf("20 × Lire(numero)  : %2d requêtes", unParUn)
	if liste != 2 || unParUn != 40 {
		t.Errorf("liste %d, un par un %d", liste, unParUn)
	}
}

// course fait modifier les contrats par huit conseillers en même temps,
// vingt-cinq fois chacun : le conseiller i travaille sur numeros[i %
// len(numeros)]. Chaque commande ajoute 10 € au plafond du dégât des eaux.
// Le verrou optimiste refuse les écritures fondées sur une version dépassée ;
// le service relance la commande sur le contrat relu. Aucune modification ne
// doit être perdue, et chaque modification réussie doit avoir exactement un
// événement.
func course(t *testing.T, numeros ...contrat.Numero) {
	pool, uow, j := avecJournal(t)
	s := app.NewContratService(uow, time.Now)
	ctx := context.Background()
	for _, n := range numeros {
		if _, err := s.Souscrire(ctx, souscription(n)); err != nil {
			t.Fatal(err)
		}
	}
	j.vider()
	plus10 := app.Commande{Faire: func(c *contrat.Contrat, m time.Time) error {
		for _, g := range c.Garanties() {
			if g.Nature == contrat.DegatDesEaux {
				return c.ModifierPlafond(g.Nature, g.Plafond.Plus(valeur.Euros(10)), m)
			}
		}
		return errors.New("garantie absente")
	}}
	const conseillers, fois = 8, 25
	var reussies, refusees atomic.Int64
	var wg sync.WaitGroup
	for i := range conseillers {
		wg.Go(func() {
			for range fois {
				_, err := s.Modifier(ctx, numeros[i%len(numeros)], nil, plus10)
				switch {
				case err == nil:
					reussies.Add(1)
				case errors.Is(err, app.ErrConflit):
					refusees.Add(1)
				default:
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	ecritures := 0
	for _, l := range j.vider() {
		if l == "EnregistrerContrat" {
			ecritures++
		}
	}
	// Les invariants, contrat par contrat : plafond, version et événements.
	var versions, evenements int64
	var plafonds valeur.Montant
	for _, n := range numeros {
		c, err := s.Lire(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		versions += int64(c.Version()) - 1
		for _, g := range c.Garanties() {
			if g.Nature == contrat.DegatDesEaux {
				plafonds = plafonds.Plus(g.Plafond)
			}
		}
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM watermill_outbox").Scan(&evenements); err != nil {
		t.Fatal(err)
	}
	evenements -= int64(len(numeros)) // les souscriptions
	ok := reussies.Load()
	attendu := valeur.Euros(2000 * int64(len(numeros))).Plus(valeur.Euros(10 * ok))
	t.Logf("contrats modifiés           : %d", len(numeros))
	t.Logf("commandes                   : %d", conseillers*fois)
	t.Logf("réussies / refusées (409)   : %d / %d", ok, refusees.Load())
	t.Logf("écritures tentées           : %d, dont %d en conflit", ecritures, int64(ecritures)-ok)
	t.Logf("plafonds = départ + 10 € × réussies : %v", plafonds == attendu)
	t.Logf("versions gagnées = réussies         : %v", versions == ok)
	t.Logf("événements = réussies               : %v", evenements == ok)
	if plafonds != attendu || versions != ok || evenements != ok || ok+refusees.Load() != conseillers*fois {
		t.Error("une modification a été perdue, ou un événement ne correspond à rien")
	}
}

// Huit conseillers sur le même contrat : un point chaud.
func TestUnAgregatParTransaction(t *testing.T) {
	t.Run("MemeContrat", func(t *testing.T) { course(t, "H-1042") })
	t.Run("UnContratChacun", func(t *testing.T) {
		course(t, "H-3001", "H-3002", "H-3003", "H-3004", "H-3005", "H-3006", "H-3007", "H-3008")
	})
}
