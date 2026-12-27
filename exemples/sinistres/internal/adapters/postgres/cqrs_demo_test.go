package postgres_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// Les démonstrations du chapitre V.6 : six mois de sinistres, joués par le
// vrai service sur PostgreSQL, puis le tableau de bord lu de deux façons.

// semestre est un portefeuille de 200 contrats et six mois de sinistres.
type semestre struct {
	pool      *pgxpool.Pool
	sinistres *app.SinistreService
	horloge   *horloge
	transacs  int
	declares  int
}

func milliers(n int64) string {
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// jouerSemestre déclare, expertise et règle des sinistres jour après jour,
// du 5 janvier au 30 juin 2026, avec une graine fixe : les mêmes dossiers à
// chaque passage.
func jouerSemestre(t *testing.T, parJour int, options ...func(*postgres.UnitOfWork)) *semestre {
	t.Helper()
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, testenv.PostgresURL(t), 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	})
	for _, o := range options {
		o(uow)
	}
	h := &horloge{t: time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)}
	s := &semestre{pool: pool, horloge: h, sinistres: app.NewSinistreService(uow, h.now)}
	couvertures := app.NewCouvertureService(uow)
	for i := range 200 {
		if _, err := couvertures.Handle(ctx, fmt.Sprint("ouvert-", i), apptest.Ouvert(fmt.Sprintf("H-%04d", 1000+i))); err != nil {
			t.Fatal(err)
		}
	}

	r := rand.New(rand.NewPCG(42, 2026))
	type action struct {
		quoi    string // expertise, reponse, rectifier
		numero  string
		montant int64
	}
	agenda := map[int][]action{}
	jour := func() int { return int(h.now().Sub(time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)).Hours() / 24) }
	natures := []struct {
		n        couverture.Nature
		poids    int
		min, max int64
	}{{"degat-des-eaux", 55, 200, 6000}, {"incendie", 15, 1000, 60000}, {"catastrophe-naturelle", 10, 2000, 40000},
		{"bris-de-glace", 12, 100, 800}, {"vol", 8, 500, 5000}}
	nature := func() (couverture.Nature, int64) {
		p := r.IntN(100)
		for _, n := range natures {
			if p < n.poids {
				return n.n, n.min + r.Int64N(n.max-n.min)
			}
			p -= n.poids
		}
		panic("poids")
	}
	plus := func(j int, a action) { agenda[j] = append(agenda[j], a) }
	demander := func(numero string) {
		if r.IntN(100) < 4 {
			plus(jour()+1+r.IntN(2), action{quoi: "rejet", numero: numero})
		} else {
			plus(jour()+1+r.IntN(2), action{quoi: "reponse", numero: numero})
		}
	}
	fin := time.Date(2026, 6, 30, 9, 0, 0, 0, time.UTC)
	for !h.now().After(fin) {
		j := jour()
		for _, a := range agenda[j] {
			sin, err := s.sinistres.Lire(ctx, a.numero)
			if err != nil {
				t.Fatal(err)
			}
			switch a.quoi {
			case "expertise":
				sin, err = s.sinistres.Expertiser(ctx, a.numero, valeur.Euros(a.montant))
				if err == nil && sin.Etat() == sinistre.ReglementDemande {
					demander(a.numero)
				}
			case "reponse":
				_, err = s.sinistres.HandleReponse(ctx, fmt.Sprint("r-", sin.Demande()), sinistre.ReglementEffectue{DemandeID: sin.Demande(), Le: h.now()})
			case "rejet":
				_, err = s.sinistres.HandleReponse(ctx, fmt.Sprint("r-", sin.Demande()), sinistre.ReglementRejete{DemandeID: sin.Demande(), Motif: "compte clos"})
				plus(j+3, action{quoi: "rectifier", numero: a.numero})
			case "rectifier":
				_, err = s.sinistres.RectifierCoordonnees(ctx, a.numero, "FR76 3000 6000 0112 3456 7890 189")
				demander(a.numero)
			}
			if err != nil {
				t.Fatalf("%s %s : %v", a.quoi, a.numero, err)
			}
			s.transacs++
		}
		delete(agenda, j)
		for range parJour - 5 + r.IntN(11) {
			n, dommages := nature()
			survenu := h.now().AddDate(0, 0, -1-r.IntN(4)).Truncate(24 * time.Hour)
			sin, err := s.sinistres.Declarer(ctx, app.NouvelleDeclaration{Contrat: fmt.Sprintf("H-%04d", 1000+r.IntN(200)),
				Nature: n, Survenu: survenu, IBAN: "FR76 3000 6000 0112 3456 7890 189"})
			if err != nil {
				t.Fatal(err)
			}
			s.transacs++
			s.declares++
			if sin.Etat() == sinistre.EnExpertise && r.IntN(100) >= 5 { // 5 % des rapports n'arrivent jamais
				plus(j+3+r.IntN(28), action{quoi: "expertise", numero: sin.Numero(), montant: dommages})
			}
		}
		n, err := s.sinistres.Echoir(ctx)
		if err != nil {
			t.Fatal(err)
		}
		s.transacs += n
		h.avancer(24 * time.Hour)
	}
	return s
}

// journal lit les événements de l'outbox du journal, dans l'ordre, comme
// les recevrait un lecteur du topic sinistres.
func (s *semestre) journal(t *testing.T) []sinistre.Evenement {
	t.Helper()
	rows, err := s.pool.Query(context.Background(), `SELECT payload FROM watermill_journal ORDER BY "offset"`)
	if err != nil {
		t.Fatal(err)
	}
	payloads, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		t.Fatal(err)
	}
	out := make([]sinistre.Evenement, 0, len(payloads))
	for _, p := range payloads {
		var env struct {
			UUID     string            `json:"uuid"`
			Payload  []byte            `json:"payload"`
			Metadata map[string]string `json:"metadata"`
		}
		if err := json.Unmarshal(p, &env); err != nil {
			t.Fatal(err)
		}
		msg := message.NewMessage(env.UUID, env.Payload)
		msg.Metadata = env.Metadata
		e, err := messaging.DecodeSinistre(msg)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, e)
	}
	return out
}

// mesurer renvoie la durée médiane de q, sur 31 exécutions, en millisecondes.
func mesurer(t *testing.T, pool *pgxpool.Pool, q string) float64 {
	t.Helper()
	ctx := context.Background()
	var ds []float64
	for range 31 {
		debut := time.Now()
		rows, err := pool.Query(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
		}
		if rows.Err() != nil {
			t.Fatal(rows.Err())
		}
		ds = append(ds, float64(time.Since(debut).Microseconds())/1000)
	}
	slices.Sort(ds)
	return ds[len(ds)/2]
}

// pages renvoie le nombre de pages de 8 Ko que lit la requête (EXPLAIN
// ANALYZE, BUFFERS).
func pages(t *testing.T, pool *pgxpool.Pool, q string) int64 {
	t.Helper()
	var plan []map[string]any
	if err := pool.QueryRow(context.Background(), "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+q).Scan(&plan); err != nil {
		t.Fatal(err)
	}
	p := plan[0]["Plan"].(map[string]any)
	return int64(p["Shared Hit Blocks"].(float64) + p["Shared Read Blocks"].(float64))
}

func duree(ms float64) string { return strings.Replace(fmt.Sprintf("%.2f ms", ms), ".", ",", 1) }

func taille(t *testing.T, pool *pgxpool.Pool, table string) (int64, string) {
	t.Helper()
	var n int64
	var s string
	if err := pool.QueryRow(context.Background(), fmt.Sprintf(
		`SELECT (SELECT count(*) FROM %s), pg_size_pretty(pg_total_relation_size('%s'))`, table, table)).Scan(&n, &s); err != nil {
		t.Fatal(err)
	}
	return n, s
}

// Les questions du tableau de bord, posées au modèle d'écriture : les
// documents JSON des dossiers.
const (
	compteursEcriture = `SELECT document->>'nature', etat, count(*), sum((document->>'indemnite_centimes')::bigint)::bigint
FROM sinistres GROUP BY 1, 2 ORDER BY 1, 2`
	escaladesEcriture = `SELECT numero FROM sinistres
WHERE (document->>'escalade')::boolean AND etat IN ('en_expertise', 'reglement_demande', 'coordonnees_a_rectifier')
ORDER BY (document->>'declare_le')::timestamptz, numero LIMIT 10`
	compteursLecture = `SELECT nature, etat, nombre, indemnites_centimes FROM tableau_compteurs WHERE nombre <> 0 ORDER BY nature, etat`
	escaladesLecture = `SELECT numero FROM tableau_dossiers
WHERE escalade AND etat IN ('en_expertise', 'reglement_demande', 'coordonnees_a_rectifier')
ORDER BY declare_le, numero LIMIT 10`
)

func lignes(t *testing.T, pool *pgxpool.Pool, q string) string {
	t.Helper()
	rows, err := pool.Query(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		vs, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprint(vs...))
	}
	return strings.Join(out, "\n")
}

func TestDemoLecture(t *testing.T) {
	ctx := context.Background()
	s := jouerSemestre(t, 50)
	evts := s.journal(t)
	tab := postgres.NewTableau(s.pool)
	for lot := range slices.Chunk(evts, 2000) {
		if err := tab.AppliquerLot(ctx, lot); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%s sinistres déclarés du 05/01 au 30/06/2026 : %s transactions, %s événements dans le journal",
		milliers(int64(s.declares)), milliers(int64(s.transacs)), milliers(int64(len(evts))))
	for _, tb := range []string{"sinistres", "tableau_dossiers", "tableau_compteurs"} {
		n, sz := taille(t, s.pool, tb)
		t.Logf("  %-18s %7s lignes, %s", tb, milliers(n), sz)
	}

	got, err := tab.Tableau(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("le tableau, à jour au %s :", got.AJourAu.Format("02/01/2006"))
	parEtat := map[string]app.Compteur{}
	for _, c := range got.Compteurs {
		e := parEtat[c.Etat]
		e.Nombre += c.Nombre
		e.Indemnites = e.Indemnites.Plus(c.Indemnites)
		parEtat[c.Etat] = e
	}
	etats := make([]string, 0, len(parEtat))
	for e := range parEtat {
		etats = append(etats, e)
	}
	sort.Slice(etats, func(i, j int) bool { return parEtat[etats[i]].Nombre > parEtat[etats[j]].Nombre })
	for _, e := range etats {
		t.Logf("  %-24s %6s dossiers  %16s", e, milliers(parEtat[e].Nombre), parEtat[e].Indemnites)
	}
	t.Logf("  escaladés et toujours ouverts, les plus anciens : %s…", strings.Join(func() []string {
		var n []string
		for _, d := range got.Escalades[:3] {
			n = append(n, d.Numero)
		}
		return n
	}(), ", "))

	for _, q := range [][2]string{{compteursEcriture, compteursLecture}, {escaladesEcriture, escaladesLecture}} {
		if e, l := lignes(t, s.pool, q[0]), lignes(t, s.pool, q[1]); e != l {
			t.Fatalf("les deux modèles divergent :\n%s\n---\n%s", e, l)
		}
	}
	t.Log("les deux modèles donnent les mêmes réponses")
	// Chaque événement a réécrit une ligne des compteurs : 15 lignes
	// vivantes, et des milliers de versions mortes, que VACUUM rend
	// réutilisables. L'autovacuum le fait en production ; ici, on le fait
	// avant de mesurer, et les statistiques sont à jour.
	if _, err := s.pool.Exec(ctx, "VACUUM (ANALYZE) sinistres, tableau_dossiers, tableau_compteurs"); err != nil {
		t.Fatal(err)
	}
	t.Logf("%-34s %22s %22s", "question", "modèle d'écriture", "modèle de lecture")
	for _, q := range []struct{ nom, ecriture, lecture string }{
		{"compteurs par nature et état", compteursEcriture, compteursLecture},
		{"les 10 escalades les plus anciennes", escaladesEcriture, escaladesLecture},
	} {
		t.Logf("%-34s %13s %5d pages %13s %5d pages", q.nom,
			duree(mesurer(t, s.pool, q.ecriture)), pages(t, s.pool, q.ecriture), duree(mesurer(t, s.pool, q.lecture)), pages(t, s.pool, q.lecture))
	}
}

// projeter fait tourner une projection, dans un consommateur du journal,
// jusqu'à l'appel de la fonction rendue.
func projeter(t *testing.T, b messaging.Broker, groupe string, p app.Projection) func() {
	t.Helper()
	c, err := messaging.ProjectionConsumer(b, p, slog.New(slog.DiscardHandler), watermill.NopLogger{},
		messaging.ConsumerConfig{Name: groupe, MaxDeliveries: 5, AckWait: 30 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	fini := make(chan struct{})
	go func() { _ = c.Run(ctx); close(fini) }()
	return func() { cancel(); <-fini }
}

// attendre attend que compter() atteigne n, et rend le temps écoulé.
func attendre(t *testing.T, n int64, compter func() int64) time.Duration {
	t.Helper()
	debut := time.Now()
	for time.Since(debut) < 2*time.Minute {
		if compter() >= n {
			return time.Since(debut)
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%d attendus, %d obtenus", n, compter())
	return 0
}

func secondes(d time.Duration) string {
	return strings.Replace(fmt.Sprintf("%.1f s", d.Seconds()), ".", ",", 1)
}

// Le journal relu : une projection nouvelle se construit sur le passé, et
// le tableau se reconstruit à l'identique.
func TestDemoReconstruire(t *testing.T) {
	ctx := context.Background()
	s := jouerSemestre(t, 10)
	evts := s.journal(t)
	expertises := int64(0)
	for _, e := range evts {
		if e.Type == sinistre.EvtExpertise {
			expertises++
		}
	}
	compter := func(q string) func() int64 {
		return func() int64 {
			var n int64
			if err := s.pool.QueryRow(ctx, q).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
	}

	broker, err := messaging.NewRedpanda(messaging.RedpandaConfig{Brokers: []string{testenv.RedpandaBroker(t)}, Partitions: 3, ReplicationFactor: 1}, watermill.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	defer broker.Close()
	fwd, err := messaging.JournalForwarder(s.pool, broker.Publisher(), watermill.NopLogger{}, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	fctx, arreterRelais := context.WithCancel(ctx)
	defer arreterRelais()
	go func() { _ = fwd.Run(fctx) }()
	tab := postgres.NewTableau(s.pool)
	arreterTableau := projeter(t, broker, app.ConsommateurTableau, tab)
	total := int64(len(evts))
	d := attendre(t, total, compter(`SELECT evenements FROM tableau_position`))
	t.Logf("1. Le journal des sinistres : %s événements pour %s dossiers, de janvier à juin", milliers(total), milliers(int64(s.declares)))
	t.Logf("   relayés vers le topic sinistres et projetés par le groupe tableau en %s", secondes(d))
	reference := lignes(t, s.pool, compteursLecture)

	t.Log("2. Une question nouvelle, en juillet : le délai d'expertise, mois par mois")
	t.Logf("   le groupe delais-expertise démarre, et lit le journal depuis le début")
	arreterDelais := projeter(t, broker, app.ConsommateurDelais, postgres.NewDelaisExpertise(s.pool))
	d = attendre(t, expertises, compter(`SELECT count(*) FROM delais_expertise`))
	arreterDelais()
	delais, err := tab.DelaisExpertise(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   %s rapports d'expertise retrouvés en %s :", milliers(expertises), secondes(d))
	for _, m := range delais {
		t.Logf("     %s  %4d dossiers  %s jours en moyenne", m.Mois.Format("01/2006"), m.Dossiers,
			strings.Replace(fmt.Sprintf("%4.1f", m.Jours), ".", ",", 1))
	}

	t.Log("3. Reconstruire le tableau : le vider, et le relire avec un groupe nouveau")
	arreterTableau()
	if err := tab.Vider(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("   après le vidage : %d événement appliqué, %d compteur", compter(`SELECT evenements FROM tableau_position`)(),
		compter(`SELECT count(*) FROM tableau_compteurs`)())
	arreter := projeter(t, broker, app.ConsommateurTableau+"-2", tab)
	defer arreter()
	d = attendre(t, total, compter(`SELECT evenements FROM tableau_position`))
	identique := lignes(t, s.pool, compteursLecture) == reference
	t.Logf("   reconstruit en %s ; compteurs identiques à ceux d'avant : %v", secondes(d), identique)
	if !identique {
		t.Fatal("la reconstruction diffère")
	}
}
