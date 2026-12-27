package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

// Les démonstrations du chapitre V.11 : le dossier de sinistre rangé par
// ses faits, et non plus par son état.

const (
	ibanMartin  = "FR76 3000 6000 0112 3456 7890 189"
	ibanNouveau = "FR76 3000 4000 0312 3456 7890 143"
)

// faitsEnv est un Sinistres sur sa propre base, rangé par son état ou par
// ses faits.
type faitsEnv struct {
	pool    *pgxpool.Pool
	uow     *postgres.UnitOfWork
	service *app.SinistreService
	horloge *horloge
}

func nouvelEnv(t *testing.T, options ...func(*postgres.UnitOfWork)) *faitsEnv {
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
	h := &horloge{t: time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)}
	e := &faitsEnv{pool: pool, uow: uow, horloge: h, service: app.NewSinistreService(uow, h.now)}
	if _, err := app.NewCouvertureService(uow).Handle(ctx, "souscrit", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	return e
}

func parLesFaits(n int) func(*postgres.UnitOfWork) {
	return func(u *postgres.UnitOfWork) { u.ParLesFaits(n) }
}

func le(d int, mois time.Month) time.Time { return time.Date(2026, mois, d, 9, 0, 0, 0, time.UTC) }

// dossierMartin joue la vie du dossier de Mme Martin, du 16 mars au 3 avril,
// et en écrit le récit si log.
func dossierMartin(t *testing.T, e *faitsEnv, log bool) string {
	t.Helper()
	ctx := context.Background()
	dire := func(format string, args ...any) {
		if log {
			t.Logf("   "+format, args...)
		}
	}
	sin, err := e.service.Declarer(ctx, app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: ibanMartin})
	if err != nil {
		t.Fatal(err)
	}
	n := sin.Numero()
	dire("16/03 déclaré : dégât des eaux du 14/03, IBAN %s", ibanMartin)
	e.horloge.t = le(17, 3)
	if _, err := e.service.Expertiser(ctx, n, valeur.Euros(2000)); err != nil {
		t.Fatal(err)
	}
	dire("17/03 rapport de l'expert : dommages 2 000,00 € ; règlement %s/R1 demandé", n)
	e.horloge.t = le(18, 3)
	if _, err := e.service.HandleReponse(ctx, "r1", sinistre.ReglementRejete{DemandeID: n + "/R1", Motif: "compte clos"}); err != nil {
		t.Fatal(err)
	}
	dire("18/03 Indemnisation : virement %s/R1 rejeté, compte clos", n)
	e.horloge.t = le(2, 4)
	if _, err := e.service.RectifierCoordonnees(ctx, n, ibanNouveau); err != nil {
		t.Fatal(err)
	}
	dire("02/04 l'assurée donne un nouvel IBAN : %s ; règlement %s/R2 demandé", ibanNouveau, n)
	e.horloge.t = le(3, 4)
	if _, err := e.service.HandleReponse(ctx, "r2", sinistre.ReglementEffectue{DemandeID: n + "/R2", Le: le(3, 4)}); err != nil {
		t.Fatal(err)
	}
	dire("03/04 Indemnisation : virement %s/R2 effectué", n)
	return n
}

func compter(t *testing.T, pool *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Page V.11.1 : ce que l'état garde du dossier, ce qu'en gardent les
// outbox, et ce que les faits répondent au médiateur.
func TestDemoMediateur(t *testing.T) {
	ctx := context.Background()
	etat := nouvelEnv(t)
	t.Log("1. Le dossier de Mme Martin, joué par le service")
	n := dossierMartin(t, etat, true)

	t.Log("2. Rangé par son état : la ligne de la table sinistres")
	var e, iban, motif string
	var version, reglements int
	var indemnite, dommages int64
	if err := etat.pool.QueryRow(ctx, `SELECT etat, version, document->>'iban', document->>'motif',
		(document->>'reglements')::int, (document->>'indemnite_centimes')::bigint, (document->>'dommages_centimes')::bigint
		FROM sinistres WHERE numero = $1`, n).Scan(&e, &version, &iban, &motif, &reglements, &indemnite, &dommages); err != nil {
		t.Fatal(err)
	}
	t.Logf("   etat %s, version %d, %d règlements demandés, motif « %s »", e, version, reglements, motif)
	t.Logf("   iban %s : le dernier donné, le seul gardé", iban)
	t.Logf("   dommages %s, indemnité %s", centimes(dommages), centimes(indemnite))
	sin, err := etat.service.Lire(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("   historique, en phrases :")
	for _, h := range sin.Historique() {
		t.Logf("     %s %s", h.Le.Format("02/01"), h.Quoi)
	}

	t.Log("3. Ce que portent les outbox, en attendant le relais (qui les efface, DeleteOnAck)")
	t.Logf("   watermill_outbox, les commandes pour Indemnisation : %d", compter(t, etat.pool, `SELECT count(*) FROM watermill_outbox`))
	rows, err := etat.pool.Query(ctx, `SELECT payload FROM watermill_journal ORDER BY "offset"`)
	if err != nil {
		t.Fatal(err)
	}
	payloads, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   watermill_journal, les événements publiés : %d", len(payloads))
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
		ev, err := messaging.DecodeSinistre(msg)
		if err != nil {
			t.Fatal(err)
		}
		if ev.Type == sinistre.EvtReglementRejete {
			ibanPublie := strings.Contains(string(env.Payload), "FR76")
			t.Logf("   l'événement %s (rang %d) : état %s, motif « %s », indemnité %s ; un IBAN : %v",
				ev.Type, ev.Sequence, ev.Dossier.Etat, ev.Dossier.Motif, ev.Dossier.Indemnite, ibanPublie)
		}
	}

	t.Log("4. Le même dossier, rangé par ses faits : la table faits_sinistres")
	faits := nouvelEnv(t, parLesFaits(0))
	n = dossierMartin(t, faits, false)
	// La garantie retenue tiendrait sur une ligne trop longue pour la page.
	rows, err = faits.pool.Query(ctx, `SELECT sequence, le, type, forme, CASE WHEN donnees ? 'garantie'
		THEN rtrim((donnees - 'garantie')::text, '}') || ', "garantie": {…}}' ELSE donnees::text END
		FROM faits_sinistres WHERE numero = $1 ORDER BY sequence`, n)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var rang, forme int
		var le time.Time
		var typ, donnees string
		if err := rows.Scan(&rang, &le, &typ, &forme, &donnees); err != nil {
			t.Fatal(err)
		}
		t.Logf("   %d  %s  %-22s v%d  %s", rang, le.Format("02/01"), typ, forme, donnees)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	t.Log("5. Les questions du médiateur, posées aux faits")
	tous, err := faits.uow.Faits(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	var rejet time.Time
	for _, f := range tous {
		switch f := f.(type) {
		case sinistre.ReglementEnvoye:
			t.Logf("   %s : règlement %s, %s sur %s", f.Le.Format("02/01"), f.Demande, f.Montant, f.IBAN)
		case sinistre.VirementRejete:
			rejet = f.Le
			t.Logf("   %s : virement %s rejeté (%s)", f.Le.Format("02/01"), f.Demande, f.Motif)
		case sinistre.CoordonneesRectifiees:
			t.Logf("   %s : nouvel IBAN, %d jours après le rejet", f.Le.Format("02/01"), int(f.Le.Sub(rejet).Hours()/24))
		case sinistre.IndemnitePayee:
			t.Logf("   %s : virement %s effectué", f.Le.Format("02/01"), f.Demande)
		}
	}
	for _, au := range []time.Time{le(25, 3), le(3, 4)} {
		var avant []sinistre.Fait
		for _, f := range tous {
			if !f.Date().After(au) {
				avant = append(avant, f)
			}
		}
		s, err := sinistre.Rejouer(avant)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("   le dossier au %s, rejoué : %d faits, état %s, IBAN %s", au.Format("02/01"), len(avant), s.Etat(), s.IBAN())
	}
}

// virgule écrit des millisecondes à la française : 0,34.
func virgule(ms float64) string { return strings.Replace(fmt.Sprintf("%.2f", ms), ".", ",", 1) }

func centimes(c int64) valeur.Montant { m, _ := valeur.Centimes(c); return m }

// photos lit tous les dossiers d'une base, par numéro.
func photos(t *testing.T, s *semestre) map[string]sinistre.Photo {
	t.Helper()
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT numero FROM sinistres ORDER BY numero`)
	if err != nil {
		t.Fatal(err)
	}
	numeros, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := make(map[string]sinistre.Photo, len(numeros))
	for _, n := range numeros {
		sin, err := s.sinistres.Lire(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		p := sin.Photo()
		p.Version = 0
		out[n] = p
	}
	return out
}

// Page V.11.2 : six mois de sinistres joués deux fois, rangés par leur état
// puis par leurs faits ; les dossiers rejoués sont les mêmes. Puis deux
// écritures concurrentes sur un même dossier, et un fait qu'on voudrait
// corriger.
func TestDemoRejouer(t *testing.T) {
	ctx := context.Background()
	t.Log("1. Six mois de sinistres, joués deux fois par le service (graine fixe)")
	d0 := time.Now()
	parEtat := jouerSemestre(t, 10)
	t.Logf("   rangés par leur état : %s dossiers, %s transactions, en %.0f s", milliers(int64(parEtat.declares)),
		milliers(int64(parEtat.transacs)), time.Since(d0).Seconds())
	d0 = time.Now()
	parFaits := jouerSemestre(t, 10, parLesFaits(0))
	t.Logf("   rangés par leurs faits : %s dossiers, %s transactions, en %.0f s", milliers(int64(parFaits.declares)),
		milliers(int64(parFaits.transacs)), time.Since(d0).Seconds())

	t.Log("2. Le dépôt d'événements")
	total := compter(t, parFaits.pool, `SELECT count(*) FROM faits_sinistres`)
	rows, err := parFaits.pool.Query(ctx, `SELECT count(*)::int FROM faits_sinistres GROUP BY numero`)
	if err != nil {
		t.Fatal(err)
	}
	parDossier, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(parDossier)
	t.Logf("   %s faits pour %s dossiers : %d à %d par dossier, %d au milieu", milliers(int64(total)),
		milliers(int64(len(parDossier))), parDossier[0], parDossier[len(parDossier)-1], parDossier[len(parDossier)/2])
	rows, err = parFaits.pool.Query(ctx, `SELECT type, count(*)::int FROM faits_sinistres GROUP BY type ORDER BY 2 DESC, 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var typ string
		var n int
		if err := rows.Scan(&typ, &n); err != nil {
			t.Fatal(err)
		}
		t.Logf("     %-22s %6s", typ, milliers(int64(n)))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	t.Log("3. Chaque dossier, lu par son état et rejoué par ses faits")
	a, b := photos(t, parEtat), photos(t, parFaits)
	identiques := 0
	for n, p := range a {
		if q, ok := b[n]; ok && reflect.DeepEqual(p, q) {
			identiques++
		} else if identiques < 3 {
			t.Errorf("%s : %+v, rejoué %+v", n, p, q)
		}
	}
	t.Logf("   %s dossiers lus de chaque côté : %s identiques (la version mise à part)", milliers(int64(len(a))), milliers(int64(identiques)))

	t.Log("4. Deux écritures sur le même dossier, à partir de la même lecture")
	var numero string
	if err := parFaits.pool.QueryRow(ctx, `SELECT numero FROM sinistres WHERE etat = 'en_expertise' ORDER BY numero LIMIT 1`).Scan(&numero); err != nil {
		t.Fatal(err)
	}
	uow := postgres.NewUnitOfWork(parFaits.pool, postgres.Sorties{
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	}).ParLesFaits(0)
	err = uow.Do(ctx, func(ctx context.Context, r app.Repositories) error {
		premier, err := r.Sinistres.Lire(ctx, numero)
		if err != nil {
			return err
		}
		t.Logf("   A lit %s : %d faits", numero, premier.Version())
		if err := uow.Do(ctx, func(ctx context.Context, r app.Repositories) error {
			second, err := r.Sinistres.Lire(ctx, numero)
			if err != nil {
				return err
			}
			t.Logf("   B lit %s : %d faits ; missionne l'expert EXP-0007, écrit le fait %d, valide", numero, second.Version(), second.Version()+1)
			if err := second.Missionner("EXP-0007", parFaits.horloge.now()); err != nil {
				return err
			}
			return r.Sinistres.Enregistrer(ctx, second)
		}); err != nil {
			return err
		}
		if err := premier.Missionner("EXP-0012", parFaits.horloge.now()); err != nil {
			return err
		}
		t.Logf("   A missionne l'expert EXP-0012, et veut écrire le fait %d", premier.Version()+1)
		return r.Sinistres.Enregistrer(ctx, premier)
	})
	t.Logf("   A : %v", err)
	t.Logf("   A est annulé, et peut relire puis rejouer sa commande : errors.Is(err, app.ErrConflit) = %v", errors.Is(err, app.ErrConflit))

	t.Log("5. Corriger un fait")
	for _, q := range []string{
		`UPDATE faits_sinistres SET donnees = donnees || '{"expert": "EXP-0012"}' WHERE numero = $1 AND type = 'expert-missionne'`,
		`DELETE FROM faits_sinistres WHERE numero = $1 AND type = 'expert-missionne'`,
		`TRUNCATE faits_sinistres`,
	} {
		var err error
		if strings.Contains(q, "$1") {
			_, err = parFaits.pool.Exec(ctx, q, numero)
		} else {
			_, err = parFaits.pool.Exec(ctx, q)
		}
		t.Logf("   %s : %v", strings.Fields(q)[0], err)
	}
}

// lectureMediane rend la durée médiane de la lecture d'un dossier, sur 51
// lectures, en millisecondes.
func lectureMediane(t *testing.T, uow app.UnitOfWork, numero string) float64 {
	t.Helper()
	d := make([]float64, 51)
	for i := range d {
		d0 := time.Now()
		if err := uow.Do(context.Background(), func(ctx context.Context, r app.Repositories) error {
			_, err := r.Sinistres.Lire(ctx, numero)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		d[i] = float64(time.Since(d0).Microseconds()) / 1000
	}
	sort.Float64s(d)
	return d[len(d)/2]
}

// gonfler déclare un dossier, puis le relance jusqu'à ce qu'il compte n
// faits : un dossier en souffrance, relancé chaque jour pendant des années.
func gonfler(t *testing.T, e *faitsEnv, n int) string {
	t.Helper()
	ctx := context.Background()
	sin, err := e.service.Declarer(ctx, app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: ibanMartin})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.uow.Do(ctx, func(ctx context.Context, r app.Repositories) error {
		s, err := r.Sinistres.Lire(ctx, sin.Numero())
		if err != nil {
			return err
		}
		le := e.horloge.now()
		for range n - 1 {
			le = le.Add(24 * time.Hour)
			s.Echoir(sinistre.Echeance{Sinistre: s.Numero(), Type: sinistre.RelanceExpert, Le: le}, le)
		}
		return r.Sinistres.Enregistrer(ctx, s)
	}); err != nil {
		t.Fatal(err)
	}
	return sin.Numero()
}

// Page V.11.3 : ce que coûte la relecture, la projection refaite à partir
// des faits, un fait d'une forme ancienne, et l'effacement d'un IBAN.
func TestDemoPrix(t *testing.T) {
	ctx := context.Background()
	t.Log("1. Lire un dossier : médiane de 51 lectures, en millisecondes")
	etat := nouvelEnv(t)
	faits := nouvelEnv(t, parLesFaits(100))
	sansInstantane := postgres.NewUnitOfWork(faits.pool, postgres.Sorties{}).ParLesFaits(0)
	t.Log("   faits   par l'état   par les faits   faits et instantané")
	var ne, nf string
	for _, n := range []int{10, 100, 1000, 10000} {
		ne, nf = gonfler(t, etat, n), gonfler(t, faits, n)
		t.Logf("   %6s   %10s   %13s   %19s", milliers(int64(n)), virgule(lectureMediane(t, etat.uow, ne)),
			virgule(lectureMediane(t, sansInstantane, nf)), virgule(lectureMediane(t, faits.uow, nf)))
	}

	ko := func(pool *pgxpool.Pool, q, n string) int { return compter(t, pool, q, n) / 1024 }
	t.Logf("   le dossier de 10 000 faits : document %d ko, instantané %d ko, faits %d ko en tout",
		ko(etat.pool, `SELECT octet_length(document::text) FROM sinistres WHERE numero = $1`, ne),
		ko(faits.pool, `SELECT octet_length(document::text) FROM instantanes_sinistres WHERE numero = $1`, nf),
		ko(faits.pool, `SELECT sum(octet_length(donnees::text))::int FROM faits_sinistres WHERE numero = $1`, nf))
	t.Logf("   dont l'historique, dans le document : %d ko",
		ko(etat.pool, `SELECT octet_length((document->'historique')::text) FROM sinistres WHERE numero = $1`, ne))

	t.Log("2. La table sinistres abîmée, puis refaite à partir des seuls faits")
	s := jouerSemestre(t, 3, parLesFaits(0))
	for _, q := range []string{
		`CREATE TABLE sinistres_avant AS SELECT numero, etat, document, version FROM sinistres`,
		`UPDATE sinistres SET etat = '?', document = '{}', version = 1`,
	} {
		if _, err := s.pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("   %s dossiers ; après le bogue, %d gardent leur état", milliers(int64(s.declares)),
		compter(t, s.pool, `SELECT count(*) FROM sinistres WHERE etat <> '?'`))
	uow := postgres.NewUnitOfWork(s.pool, postgres.Sorties{}).ParLesFaits(0)
	d0 := time.Now()
	dossiers, nFaits, err := uow.ReconstruireSinistres(ctx)
	if err != nil {
		t.Fatal(err)
	}
	duree := time.Since(d0).Seconds()
	t.Logf("   %s faits relus, %s dossiers réécrits, en %s s", milliers(int64(nFaits)), milliers(int64(dossiers)),
		strings.Replace(fmt.Sprintf("%.1f", duree), ".", ",", 1))
	t.Logf("   identiques à ceux d'avant le bogue : %d", compter(t, s.pool, `SELECT count(*) FROM sinistres s
		JOIN sinistres_avant a USING (numero) WHERE s.etat = a.etat AND s.document = a.document AND s.version = a.version`))

	t.Log("3. Un fait d'une forme ancienne, un fait d'une forme inconnue")
	m := nouvelEnv(t, parLesFaits(0))
	ancien, err := m.service.Declarer(ctx, app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: ibanMartin})
	if err != nil {
		t.Fatal(err)
	}
	// Ce qu'écrivait un programme d'avant la vétusté : l'expertise à sa
	// première forme, sans montant retenu.
	for _, q := range []string{
		`INSERT INTO faits_sinistres (numero, sequence, type, forme, le, donnees) VALUES
		 ($1, 2, 'expertise', 1, '2026-03-17 09:00Z', '{"dommages_centimes": 200000, "indemnite_centimes": 170000}'),
		 ($1, 3, 'reglement-demande', 1, '2026-03-17 09:00Z', '{"demande": "S-000001/R1", "montant_centimes": 170000, "iban": "FR7630006000011234567890189"}')`,
	} {
		if _, err := m.pool.Exec(ctx, q, ancien.Numero()); err != nil {
			t.Fatal(err)
		}
	}
	lu, err := m.service.Lire(ctx, ancien.Numero())
	if err != nil {
		t.Fatal(err)
	}
	h := lu.Historique()
	t.Logf("   %s, expertise v1 : %s", ancien.Numero(), h[1].Quoi)
	t.Logf("   %s, état %s, indemnité %s", ancien.Numero(), lu.Etat(), lu.Indemnite())
	futur, err := m.service.Declarer(ctx, app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC), IBAN: ibanMartin})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.pool.Exec(ctx, `INSERT INTO faits_sinistres (numero, sequence, type, forme, le, donnees) VALUES
		($1, 2, 'expertise', 3, '2026-03-17 09:00Z', '{"dommages_centimes": 200000, "retenus_centimes": 200000, "indemnite_centimes": 170000, "expert": {"id": "EXP-0007"}}')`,
		futur.Numero()); err != nil {
		t.Fatal(err)
	}
	_, err = m.service.Lire(ctx, futur.Numero())
	t.Logf("   %s, expertise v3, écrite par un programme plus récent : %v", futur.Numero(), err)

	t.Log("4. L'IBAN effacé de faits qui ne se modifient pas")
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
	scelle := &faitsEnv{pool: pool, horloge: &horloge{t: le(16, 3)}}
	scelle.uow = postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	}).AvecCoffre(c).ParLesFaits(0)
	scelle.service = app.NewSinistreService(scelle.uow, scelle.horloge.now)
	if _, err := app.NewCouvertureService(scelle.uow).Handle(ctx, "souscrit", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	n := dossierMartin(t, scelle, false)
	avant := compter(t, pool, `SELECT count(*) FROM faits_sinistres`)
	t.Logf("   %d faits ; IBAN scellés : %d, en clair : %d", avant,
		compter(t, pool, `SELECT count(*) FROM faits_sinistres WHERE donnees->>'iban' LIKE $1`, coffre.Prefixe+"%"),
		compter(t, pool, `SELECT count(*) FROM faits_sinistres WHERE donnees->>'iban' LIKE 'FR%'`))
	if _, err := c.Oublier(ctx, "H-1042"); err != nil {
		t.Fatal(err)
	}
	t.Log("   la clé du contrat H-1042 oubliée :")
	lu, err = scelle.service.Lire(ctx, n)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   %s rejoué : état %s, indemnité %s, IBAN %q", n, lu.Etat(), lu.Indemnite(), lu.IBAN().Code())
	for _, l := range lu.Historique() {
		if strings.Contains(l.Quoi, "IBAN") {
			t.Logf("     %s %s", l.Le.Format("02/01"), l.Quoi)
		}
	}
	t.Logf("   faits en base : %d, inchangés", compter(t, pool, `SELECT count(*) FROM faits_sinistres`))
}
