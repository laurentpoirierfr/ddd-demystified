package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/psp"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/encaissement"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Les démonstrations du chapitre V.12 : l'encaissement des cotisations sur
// un vrai PostgreSQL, avec un prestataire de paiement simulé et une
// horloge qu'on avance à la main.

type encEnv struct {
	pool     *pgxpool.Pool
	uow      *postgres.UnitOfWork
	h        *horloge
	sim      *psp.Simulateur
	client   *psp.Client
	contrats *app.ContratService
	enc      *app.EncaissementService
}

func jourDe(mois time.Month, j int) time.Time { return time.Date(2026, mois, j, 6, 0, 0, 0, time.UTC) }

func nouvelEncaissement(t *testing.T) *encEnv {
	t.Helper()
	pool, uow, _ := avecJournal(t)
	e := &encEnv{pool: pool, uow: uow, h: &horloge{t: jourDe(4, 5)}, sim: psp.NouveauSimulateur()}
	srv := httptest.NewServer(e.sim)
	t.Cleanup(srv.Close)
	e.client = &psp.Client{URL: srv.URL, Cle: "cle-de-test", HTTP: srv.Client()}
	e.contrats = app.NewContratService(uow, e.h.maintenant)
	e.enc = app.NewEncaissementService(uow, e.h.maintenant, e.client, e.contrats)
	return e
}

func mandat(n contrat.Numero) encaissement.Mandat {
	return encaissement.Mandat{RUM: "RUM-" + string(n), IBAN: "FR7630006000011234567890189"}
}

func (e *encEnv) ouvrir(t *testing.T, n contrat.Numero, euros int64, fois int, debut time.Time) {
	t.Helper()
	if err := e.enc.Ouvrir(context.Background(), encaissement.Echeancier{Contrat: n, PrimeAnnuelle: valeur.Euros(euros),
		Fois: fois, Debut: debut, Mandat: mandat(n)}); err != nil {
		t.Fatal(err)
	}
}

func (e *encEnv) compter(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// panne laisse passer n transactions, puis perd la base.
type panne struct {
	app.UnitOfWork
	reste int
}

func (p *panne) Do(ctx context.Context, f func(context.Context, app.Repositories) error) error {
	if p.reste == 0 {
		return errors.New("connexion à la base perdue")
	}
	p.reste--
	return p.UnitOfWork.Do(ctx, f)
}

// portefeuille ouvre 2 000 échéanciers, graine fixe : des primes de 150 à
// 900 €, payées une, quatre ou douze fois par an, ouverts dans l'année.
func portefeuille(t *testing.T, e *encEnv) map[int]int {
	t.Helper()
	r := rand.New(rand.NewPCG(12, 2026))
	parFois := map[int]int{}
	for i := range 2000 {
		fois := 12
		switch p := r.IntN(100); {
		case p < 25:
			fois = 1
		case p < 40:
			fois = 4
		}
		debut := time.Date(2025, 4, 6, 0, 0, 0, 0, time.UTC).AddDate(0, 0, r.IntN(365))
		e.ouvrir(t, contrat.Numero(fmt.Sprintf("H-%04d", 2000+i)), 150+r.Int64N(751), fois, debut)
		parFois[fois]++
	}
	return parFois
}

// Page V.12.1 : l'échéancier, et l'émission des appels par lots,
// interrompue puis relancée.
func TestDemoAppels(t *testing.T) {
	ctx := context.Background()
	t.Log("1. L'échéancier de Mme Martin : H-1042, 365,00 € par an, en 12 fois, à partir du 05/01/2026")
	e, err := encaissement.NouvelEcheancier(encaissement.Echeancier{Contrat: "H-1042", PrimeAnnuelle: valeur.Euros(365),
		Fois: 12, Debut: jourDe(1, 5), Mandat: mandat("H-1042")})
	if err != nil {
		t.Fatal(err)
	}
	ech := e.Echeances(jourDe(12, 31))
	total := valeur.Montant{}
	for i := 0; i < len(ech); i += 6 {
		var l []string
		for _, x := range ech[i:min(i+6, len(ech))] {
			l = append(l, fmt.Sprintf("%s %s", x.Le.Format("02/01"), x.Montant))
			total = total.Plus(x.Montant)
		}
		t.Logf("   %s", strings.Join(l, "   "))
	}
	t.Logf("   %d échéances, %s en tout", len(ech), total)
	e.Debut = jourDe(1, 31)
	var dates []string
	for _, x := range e.Echeances(jourDe(6, 30)) {
		dates = append(dates, x.Le.Format("02/01"))
	}
	t.Logf("   ouvert le 31/01 : %s ; AddDate(0, 1, 0) aurait donné le %s", strings.Join(dates, " "),
		jourDe(1, 31).AddDate(0, 1, 0).Format("02/01"))

	t.Log("2. Le portefeuille : 2 000 échéanciers ouverts dans l'année (graine fixe)")
	env := nouvelEncaissement(t)
	parFois := portefeuille(t, env)
	t.Logf("   %s mensuels, %s trimestriels, %s annuels", mille(parFois[12]), mille(parFois[4]), mille(parFois[1]))

	t.Log("3. L'émission du 05/04/2026, par lots de 100 échéanciers, une transaction par lot")
	interrompu := app.NewEncaissementService(&panne{UnitOfWork: env.uow, reste: 6}, env.h.maintenant, env.client, env.contrats)
	b, err := interrompu.Emettre(ctx, env.h.t)
	t.Logf("   la base tombe à la 7e transaction : %d lots validés, %s appels créés", b.Lots, mille(b.Crees))
	t.Logf("   erreur : %v", err)
	t.Logf("   en base : %s appels", mille(env.compter(t, `SELECT count(*) FROM appels`)))
	d0 := time.Now()
	b, err = env.enc.Emettre(ctx, env.h.t)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   relancée : %d lots, %s appels créés, %s déjà là, en %s s", b.Lots, mille(b.Crees), mille(b.Existants),
		strings.Replace(fmt.Sprintf("%.1f", time.Since(d0).Seconds()), ".", ",", 1))
	tous := env.compter(t, `SELECT count(*) FROM appels`)
	t.Logf("   en base : %s appels, %d en double", mille(tous),
		env.compter(t, `SELECT count(*) - count(DISTINCT (contrat, echeance)) FROM appels`))
	b, err = env.enc.Emettre(ctx, env.h.t)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   relancée encore : %d appel créé, %s déjà là", b.Crees, mille(b.Existants))

	t.Log("4. Deux émissions en même temps, sur une base neuve")
	deux := nouvelEncaissement(t)
	portefeuille(t, deux)
	var wg sync.WaitGroup
	bilans := make([]app.Emission, 2)
	erreurs := make([]error, 2)
	for i := range 2 {
		wg.Go(func() { bilans[i], erreurs[i] = deux.enc.Emettre(ctx, deux.h.t) })
	}
	wg.Wait()
	if err := errors.Join(erreurs...); err != nil {
		t.Fatal(err)
	}
	t.Logf("   A : %s créés, %s déjà là ; B : %s créés, %s déjà là", mille(bilans[0].Crees), mille(bilans[0].Existants),
		mille(bilans[1].Crees), mille(bilans[1].Existants))
	t.Logf("   en base : %s appels, %d en double", mille(deux.compter(t, `SELECT count(*) FROM appels`)),
		deux.compter(t, `SELECT count(*) - count(DISTINCT (contrat, echeance)) FROM appels`))
}

func montantDes(debits []psp.Debit, id string) (int, valeur.Montant) {
	n, total := 0, valeur.Montant{}
	for _, d := range debits {
		if d.EndToEndID == id {
			n++
			m, _ := valeur.Centimes(d.Montant)
			total = total.Plus(m)
		}
	}
	return n, total
}

// Page V.12.2 : le prestataire, sa langue, et la réponse perdue.
func TestDemoPrestataire(t *testing.T) {
	ctx := context.Background()
	const p1 = "H-1042/2026-04/P1"
	for _, cas := range []struct {
		titre string
		sans  bool
	}{
		{"1. Sans clé d'idempotence : la réponse du prestataire se perd, le prélèvement est renvoyé", true},
		{"2. Avec l'identifiant du prélèvement pour clé d'idempotence : la même panne", false},
	} {
		t.Log(cas.titre)
		e := nouvelEncaissement(t)
		e.client.SansIdempotence = cas.sans
		e.ouvrir(t, "H-1042", 365, 12, jourDe(4, 5))
		if _, err := e.enc.Emettre(ctx, e.h.t); err != nil {
			t.Fatal(err)
		}
		e.sim.PerdreReponses(1)
		_, err := e.enc.Presenter(ctx)
		t.Logf("   05/04, présentation : %v", err)
		t.Logf("   en base : %d prélèvement noté, %d accepté par le prestataire",
			e.compter(t, `SELECT count(*) FROM prelevements`), e.compter(t, `SELECT count(*) FROM prelevements WHERE chez_prestataire IS NOT NULL`))
		b, err := e.enc.Presenter(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var chezLui string
		if err := e.pool.QueryRow(ctx, `SELECT chez_prestataire FROM prelevements WHERE id = $1`, p1).Scan(&chezLui); err != nil {
			t.Fatal(err)
		}
		n, total := montantDes(e.sim.Debits(), p1)
		t.Logf("   passage suivant : %d renvoyé ; le prestataire l'appelle %s", b.Renvoyes, chezLui)
		t.Logf("   chez le prestataire : %s reçu %d fois, %s à débiter sur le compte de Mme Martin", p1, n, total)
		if !cas.sans {
			t.Logf("   la demande, telle qu'il l'a reçue : %s", strings.TrimSpace(e.sim.Debits()[0].Corps))
			faux := encaissement.Prelevement{ID: p1, Appel: "H-1042/2026-04", Montant: valeur.Euros(300), Mandat: mandat("H-1042"), Le: e.h.t}
			_, err := e.client.Prelever(ctx, faux)
			t.Logf("   la même clé pour 300,00 € : %v", err)
		}
	}

	t.Log("3. Le relevé du prestataire, traduit dans les mots de l'encaissement")
	releve := `report_line_id,direct_debit_id,end_to_end_id,amount,currency,status,reason_code,value_date
rl_000001,dd_000001,H-1042/2026-04/P1,3042,EUR,failed,AM04,2026-04-08
rl_000002,dd_000002,H-1043/2026-04/P1,3042,EUR,paid,,2026-04-08
rl_000003,dd_000003,H-1044/2026-04/P1,3042,EUR,failed,AC04,2026-04-08
rl_000004,dd_000004,H-1047/2026-04/P1,3042,EUR,failed,MD06,2026-04-08
rl_000005,dd_000005,H-1048/2026-04/P1,3042,EUR,failed,AG01,2026-04-08
`
	lignes, err := psp.LireReleve(strings.NewReader(releve))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lignes {
		issue := "payé"
		if !l.Paye {
			issue = fmt.Sprintf("rejeté : %s (nouvelle tentative : %v)", l.Motif, l.Motif.Retentable())
		}
		t.Logf("   %s  %s  %s", l.Prelevement, l.Montant, issue)
	}
	_, err = psp.LireReleve(strings.NewReader(strings.Replace(releve, "3042,EUR,paid", "3042,USD,paid", 1)))
	t.Logf("   une ligne en dollars : %v", err)
}

// releveModifie retire du relevé les lignes d'un prélèvement, en fausse le
// montant d'un autre (sous un autre identifiant de ligne), et ajoute une
// ligne inconnue.
func releveModifie(csv []byte, retirer, fausser string) []byte {
	var b bytes.Buffer
	for _, l := range strings.SplitAfter(string(csv), "\n") {
		switch {
		case strings.Contains(l, ","+retirer+","):
		case strings.Contains(l, ","+fausser+","):
			ch := strings.Split(l, ",")
			ch[0], ch[3] = ch[0]+"b", "304"
			b.WriteString(strings.Join(ch, ","))
		default:
			b.WriteString(l)
		}
	}
	b.WriteString("rl_009999,dd_009999,H-9999/2026-04/P1,3042,EUR,paid,,2026-04-08\n")
	return b.Bytes()
}

func (e *encEnv) rapprocher(t *testing.T, quoi string, csv []byte) {
	t.Helper()
	lignes, err := psp.LireReleve(bytes.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.enc.Rapprocher(context.Background(), lignes)
	if err != nil {
		t.Fatal(err)
	}
	var issues []string
	for i, n := range b {
		issues = append(issues, fmt.Sprintf("%s %d", i, n))
	}
	sort.Strings(issues)
	t.Logf("   %s, %d lignes : %s", quoi, len(lignes), strings.Join(issues, ", "))
}

func (e *encEnv) etats(t *testing.T) {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT ref, etat, presentations, motif,
		coalesce(to_char(mise_en_demeure, 'DD/MM'), '') FROM appels ORDER BY ref`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var ref, etat, motif, demeure string
		var n int
		if err := rows.Scan(&ref, &etat, &n, &motif, &demeure); err != nil {
			t.Fatal(err)
		}
		l := fmt.Sprintf("     %s  %-11s %d présentation(s)", ref, etat, n)
		if motif != "" {
			l += ", " + motif
		}
		if demeure != "" {
			l += ", mise en demeure le " + demeure
		}
		t.Log(l)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

// Page V.12.3 : rapprocher les relevés, représenter, mettre en demeure,
// suspendre.
func TestDemoImpayes(t *testing.T) {
	ctx := context.Background()
	e := nouvelEncaissement(t)
	numeros := []contrat.Numero{"H-1042", "H-1043", "H-1044", "H-1045", "H-1046"}
	for _, n := range numeros {
		if _, err := e.contrats.Souscrire(ctx, souscription(n)); err != nil {
			t.Fatal(err)
		}
		e.ouvrir(t, n, 365, 12, jourDe(4, 5))
	}
	t.Log("1. Le 05/04 : cinq appels d'avril émis et présentés")
	if _, err := e.enc.Emettre(ctx, e.h.t); err != nil {
		t.Fatal(err)
	}
	b, err := e.enc.Presenter(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   %d prélèvements présentés, %d débits chez le prestataire", b.Presentes, len(e.sim.Debits()))

	t.Log("2. Le relevé du 08/04 : deux rejets, une ligne manquante, un montant faux, une ligne inconnue")
	e.sim.Rejeter("H-1042/2026-04/P1", "AM04")
	e.sim.Rejeter("H-1044/2026-04/P1", "AC04")
	e.h.t = jourDe(4, 8)
	releve := releveModifie(e.sim.Releve("2026-04-08", 1), "H-1046/2026-04/P1", "H-1045/2026-04/P1")
	e.rapprocher(t, "reçu", releve)
	e.rapprocher(t, "reçu une seconde fois", releve)
	e.etats(t)

	t.Log("3. Le 12/04 : ce que le relevé n'a pas dit")
	e.h.t = jourDe(4, 12)
	muets, err := e.enc.SansNouvelles(ctx, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range muets {
		t.Logf("   %s : présenté le %s, aucune ligne rapprochée", a.Courant(), a.PresenterLe.Format("02/01"))
	}

	t.Log("4. Le 15/04 : la représentation ; le relevé du 18/04")
	e.h.t = jourDe(4, 15)
	if b, err = e.enc.Presenter(ctx); err != nil {
		t.Fatal(err)
	}
	t.Logf("   %d prélèvement présenté de nouveau", b.Presentes)
	e.sim.Rejeter("H-1042/2026-04/P2", "AM04")
	e.h.t = jourDe(4, 18)
	e.rapprocher(t, "reçu", e.sim.Releve("2026-04-18", 1))
	e.etats(t)

	t.Log("5. Trente jours après la mise en demeure, la garantie est suspendue")
	for _, j := range []time.Time{jourDe(5, 7), jourDe(5, 8), jourDe(5, 18)} {
		e.h.t = j
		n, err := e.enc.Suspendre(ctx)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("   %s : %d contrat(s) suspendu(s)", j.Format("02/01"), n)
	}
	for _, n := range numeros {
		c, err := e.contrats.Lire(ctx, n)
		if err != nil {
			t.Fatal(err)
		}
		if c.Suspendu() {
			for _, v := range c.Historique() {
				if v.Courante() && v.Suspendu {
					t.Logf("   %s : garantie suspendue à compter du %s", n, v.Du.Format("02/01/2006"))
				}
			}
		}
	}
	t.Logf("   événements contrat.suspendu.v1 dans l'outbox : %d",
		e.compter(t, `SELECT count(*) FROM watermill_outbox WHERE payload::text LIKE '%contrat.suspendu.v1%'`))
	e.etats(t)
}

// mille écrit un nombre à la française : 9 338.
func mille(n int) string {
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
