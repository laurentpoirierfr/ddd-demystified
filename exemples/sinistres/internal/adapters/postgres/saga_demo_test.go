package postgres_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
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

// Les démonstrations du chapitre V.5 (pages V.5.2 et V.5.3) : la saga sur un
// vrai PostgreSQL, avec une horloge qu'on avance à la main, et un
// Indemnisation simulé qui lit les commandes dans l'outbox.

type horloge struct {
	mu sync.Mutex
	t  time.Time
}

func (h *horloge) now() time.Time          { h.mu.Lock(); defer h.mu.Unlock(); return h.t }
func (h *horloge) avancer(d time.Duration) { h.mu.Lock(); h.t = h.t.Add(d); h.mu.Unlock() }

type sagaEnv struct {
	pool        *pgxpool.Pool
	couvertures *app.CouvertureService
	sinistres   *app.SinistreService
	horloge     *horloge
	reponses    int
}

func nouvelleSaga(t *testing.T) *sagaEnv {
	t.Helper()
	pool, err := postgres.Connect(context.Background(), testenv.PostgresURL(t), 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, watermill.NopLogger{}) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, watermill.NopLogger{}) },
	})
	h := &horloge{t: time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)}
	e := &sagaEnv{pool: pool, horloge: h, sinistres: app.NewSinistreService(uow, h.now)}
	e.couvertures = app.NewCouvertureService(uow, e.sinistres.PolitiqueResiliation())
	if _, err := e.couvertures.Handle(context.Background(), "souscrit", apptest.Ouvert("H-1042")); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *sagaEnv) declarer(t *testing.T, survenu time.Time) string {
	t.Helper()
	s, err := e.sinistres.Declarer(context.Background(), app.NouvelleDeclaration{Contrat: "H-1042", Nature: "degat-des-eaux",
		Survenu: survenu, IBAN: "FR76 3000 6000 0112 3456 7890 189"})
	if err != nil {
		t.Fatal(err)
	}
	return s.Numero()
}

func (e *sagaEnv) expertiser(t *testing.T, numero string, euros int64) {
	t.Helper()
	if _, err := e.sinistres.Expertiser(context.Background(), numero, valeur.Euros(euros)); err != nil {
		t.Fatal(err)
	}
}

func (e *sagaEnv) lire(t *testing.T, numero string) *sinistre.Sinistre {
	t.Helper()
	s, err := e.sinistres.Lire(context.Background(), numero)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// commande est une commande lue dans l'outbox, telle que le relais
// l'enverrait à Indemnisation.
type commande struct {
	Type    string
	Demande string
}

// releverOutbox lit et vide l'outbox, comme le ferait le relais.
func (e *sagaEnv) releverOutbox(t *testing.T) []commande {
	t.Helper()
	ctx := context.Background()
	rows, err := e.pool.Query(ctx, `DELETE FROM watermill_outbox RETURNING "offset", payload`)
	if err != nil {
		t.Fatal(err)
	}
	type ligne struct {
		offset int64
		c      commande
	}
	var lignes []ligne
	for rows.Next() {
		var off int64
		var b []byte
		if err := rows.Scan(&off, &b); err != nil {
			t.Fatal(err)
		}
		var env struct {
			Payload  []byte            `json:"payload"`
			Metadata map[string]string `json:"metadata"`
		}
		var data struct {
			Demande string `json:"demande"`
		}
		if err := json.Unmarshal(b, &env); err != nil {
			t.Fatal(err)
		}
		_ = json.Unmarshal(env.Payload, &data)
		lignes = append(lignes, ligne{off, commande{env.Metadata[commandes.HeaderType], data.Demande}})
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	// RETURNING ne garantit pas l'ordre : on le rétablit par l'offset.
	out := make([]commande, len(lignes))
	for i := range lignes {
		k := 0
		for j := range lignes {
			if lignes[j].offset < lignes[i].offset {
				k++
			}
		}
		out[k] = lignes[i].c
	}
	return out
}

// repondre livre une réponse d'Indemnisation à Sinistres.
func (e *sagaEnv) repondre(t *testing.T, r sinistre.Reponse) bool {
	t.Helper()
	e.reponses++
	ok, err := e.sinistres.HandleReponse(context.Background(), fmt.Sprintf("reponse-%d", e.reponses), r)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// banque simule Indemnisation : une demande de règlement est enregistrée à
// réception, et le virement part au lot du soir. Une annulation arrivée
// avant le lot l'arrête ; après, il est trop tard.
type banque struct {
	statut   map[string]string // en_attente, effectue, annule
	recues   map[string]int
	recours  []string
	reponses []sinistre.Reponse
}

func nouvelleBanque() *banque { return &banque{statut: map[string]string{}, recues: map[string]int{}} }

func (b *banque) recevoir(cs []commande, le time.Time) {
	for _, c := range cs {
		switch c.Type {
		case "indemnisation.regler.v1":
			b.recues[c.Demande]++
			if _, connue := b.statut[c.Demande]; !connue {
				b.statut[c.Demande] = "en_attente"
			} else if b.statut[c.Demande] == "effectue" {
				b.reponses = append(b.reponses, sinistre.ReglementEffectue{DemandeID: c.Demande, Le: le})
			}
		case "indemnisation.annuler.v1":
			if b.statut[c.Demande] == "effectue" {
				b.reponses = append(b.reponses, sinistre.ReglementEffectue{DemandeID: c.Demande, Le: le})
			} else {
				b.statut[c.Demande] = "annule"
				b.reponses = append(b.reponses, sinistre.ReglementAnnule{DemandeID: c.Demande})
			}
		case "indemnisation.recouvrer.v1":
			b.recours = append(b.recours, c.Demande)
		}
	}
}

// lotDuSoir fait partir les virements en attente.
func (b *banque) lotDuSoir(le time.Time) {
	for d, s := range b.statut {
		if s == "en_attente" {
			b.statut[d] = "effectue"
			b.reponses = append(b.reponses, sinistre.ReglementEffectue{DemandeID: d, Le: le})
		}
	}
}

func (b *banque) prendreReponses() []sinistre.Reponse {
	r := b.reponses
	b.reponses = nil
	return r
}

func noms(cs []commande) string {
	var s []string
	for _, c := range cs {
		s = append(s, strings.TrimSuffix(strings.TrimPrefix(c.Type, "indemnisation."), ".v1")+" "+c.Demande)
	}
	if len(s) == 0 {
		return "aucune"
	}
	return strings.Join(s, ", ")
}

func jour(a, m, j int) time.Time { return time.Date(a, time.Month(m), j, 0, 0, 0, 0, time.UTC) }

// La résiliation rétroactive : le contrat H-1042 est résilié au 1er mars,
// alors que cinq sinistres sont à des étapes différentes de leur saga.
func TestDemoCompensations(t *testing.T) {
	e := nouvelleSaga(t)
	b := nouvelleBanque()
	ctx := context.Background()

	fevrier := e.declarer(t, jour(2026, 2, 20)) // survenu avant la fin : reste couvert
	expertise := e.declarer(t, jour(2026, 3, 5))
	attente := e.declarer(t, jour(2026, 3, 6))
	e.expertiser(t, attente, 1200)
	parti := e.declarer(t, jour(2026, 3, 7))
	e.expertiser(t, parti, 1500)
	regle := e.declarer(t, jour(2026, 3, 8))
	e.expertiser(t, regle, 1000)
	e.expertiser(t, fevrier, 800)

	// Indemnisation reçoit les quatre demandes. Le lot de la veille a payé
	// celles de « parti » et de « regle » ; la réponse pour « regle » est
	// arrivée, celle pour « parti » attend encore dans la file.
	b.recevoir(e.releverOutbox(t), e.horloge.now())
	b.statut[parti+"/R1"], b.statut[regle+"/R1"], b.statut[fevrier+"/R1"] = "effectue", "effectue", "effectue"
	e.repondre(t, sinistre.ReglementEffectue{DemandeID: regle + "/R1", Le: e.horloge.now()})
	e.repondre(t, sinistre.ReglementEffectue{DemandeID: fevrier + "/R1", Le: e.horloge.now()})
	retardee := sinistre.ReglementEffectue{DemandeID: parti + "/R1", Le: e.horloge.now()}

	cas := []struct{ nom, numero string }{{"survenu le 20/02", fevrier}, {"en expertise", expertise},
		{"règlement en attente du lot", attente}, {"virement parti, réponse en route", parti}, {"réglé", regle}}
	avant := map[string]sinistre.Etat{}
	for _, c := range cas {
		avant[c.numero] = e.lire(t, c.numero).Etat()
	}

	t.Log("Contrats publie : contrat H-1042 résilié au 01/03/2026")
	if _, err := e.couvertures.Handle(ctx, "resilie", couverture.ContratClos{Numero: "H-1042", Fin: jour(2026, 3, 1), Le: e.horloge.now()}); err != nil {
		t.Fatal(err)
	}
	emises := e.releverOutbox(t)
	for _, c := range cas {
		t.Logf("  %-34s %-18s → %s", c.nom, avant[c.numero], e.lire(t, c.numero).Etat())
	}
	t.Logf("commandes envoyées à Indemnisation : %s", noms(emises))

	t.Log("Indemnisation reçoit les annulations ; la réponse retardée arrive enfin")
	b.recevoir(emises, e.horloge.now())
	e.repondre(t, retardee)
	for _, r := range b.prendreReponses() {
		e.repondre(t, r)
	}
	emises = e.releverOutbox(t)
	b.recevoir(emises, e.horloge.now())
	for _, c := range cas {
		t.Logf("  %-34s %s", c.nom, e.lire(t, c.numero).Etat())
	}
	t.Logf("commandes envoyées ensuite : %s", noms(emises))
	t.Logf("recours engagés par Indemnisation : %s", strings.Join(b.recours, ", "))
	t.Log("historique du sinistre au virement parti :")
	for _, h := range e.lire(t, parti).Historique() {
		t.Logf("  %s", h.Quoi)
	}
}

// echoir fait tourner l'échéancier une fois, et renvoie le nombre
// d'échéances traitées.
func (e *sagaEnv) echoir(t *testing.T) int {
	t.Helper()
	n, err := e.sinistres.Echoir(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Les délais : l'échéancier tourne chaque jour, l'horloge avance.
// Chaque partie a sa propre base, pour que les échéances de l'une ne se
// mêlent pas à celles de l'autre.
func TestDemoDelais(t *testing.T) {
	var e *sagaEnv
	var j0 time.Time
	jourJ := func() int { return int(e.horloge.now().Sub(j0).Hours() / 24) }
	dernier := func(numero string) string {
		h := e.lire(t, numero).Historique()
		return h[len(h)-1].Quoi
	}
	// echoir fait tourner l'échéancier, et dit ce que chaque échéance a fait :
	// sa trace dans l'historique, ou « sans objet ».
	echoir := func(numero string) {
		maintenant := e.horloge.now()
		if e.echoir(t) == 0 {
			return
		}
		rows, _ := e.pool.Query(context.Background(), `SELECT type FROM echeances WHERE traitee_le = $1 ORDER BY due_le, id`, maintenant)
		types, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		var traces []string
		for _, h := range e.lire(t, numero).Historique() {
			if h.Le.Equal(maintenant) {
				traces = append(traces, h.Quoi)
			}
		}
		for i, typ := range types {
			quoi := "sans objet, rien à faire"
			if i < len(traces) {
				quoi = traces[i]
			}
			t.Logf("  J+%d, %-19s → %s", jourJ(), typ, quoi)
		}
	}
	e = nouvelleSaga(t)
	j0 = e.horloge.now()

	t.Log("1. Aucun rapport d'expertise : l'échéancier tourne chaque jour")
	sansRapport := e.declarer(t, jour(2026, 3, 14))
	for range 25 {
		e.horloge.avancer(24 * time.Hour)
		echoir(sansRapport)
	}

	t.Log("2. Le rapport arrive à J+12, puis Indemnisation ne répond pas")
	e = nouvelleSaga(t)
	b := nouvelleBanque()
	tardif := e.declarer(t, jour(2026, 3, 14))
	for range 30 {
		e.horloge.avancer(24 * time.Hour)
		if jourJ() == 12 {
			e.expertiser(t, tardif, 900)
			t.Logf("  J+12, rapport de l'expert → %s", dernier(tardif))
		}
		echoir(tardif)
		b.recevoir(e.releverOutbox(t), e.horloge.now()) // reçues, mais aucune réponse
	}
	b.lotDuSoir(e.horloge.now())
	reps := b.prendreReponses()
	for _, r := range reps {
		e.repondre(t, r)
	}
	d := tardif + "/R1"
	t.Logf("  Indemnisation se réveille : demande %s reçue %d fois, %d virement, état %s", d, b.recues[d], len(reps), e.lire(t, tardif).Etat())

	t.Log("3. Le worker est arrêté 30 jours, puis redémarre")
	e = nouvelleSaga(t)
	j0 = e.horloge.now()
	pendant := e.declarer(t, jour(2026, 3, 14))
	e.horloge.avancer(30 * 24 * time.Hour)
	echoir(pendant)
	t.Logf("  passage suivant : %d échéance(s)", e.echoir(t))

	t.Log("4. Deux workers font échoir 100 échéances en même temps")
	e = nouvelleSaga(t)
	for range 50 {
		e.declarer(t, e.horloge.now().Add(-24*time.Hour))
	}
	e.horloge.avancer(21 * 24 * time.Hour)
	var wg sync.WaitGroup
	compte, errs := make([]int, 2), make([]error, 2)
	for i := range compte {
		wg.Go(func() { compte[i], errs[i] = e.sinistres.Echoir(context.Background()) })
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatal(errs)
	}
	var traitees, enDouble int
	err := e.pool.QueryRow(context.Background(), `SELECT
		(SELECT count(*) FROM echeances WHERE traitee_le IS NOT NULL),
		(SELECT count(*) FROM (SELECT numero FROM sinistres, jsonb_array_elements(document->'historique') h
			WHERE h->>'quoi' LIKE 'expert relancé%' GROUP BY numero HAVING count(*) > 1) d)`).Scan(&traitees, &enDouble)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("  premier worker : %d, second : %d ; échéances traitées : %d ; sinistres relancés deux fois : %d", compte[0], compte[1], traitees, enDouble)
	if compte[0]+compte[1] != 100 || traitees != 100 || enDouble != 0 {
		t.Fatal("chaque échéance doit être traitée une fois")
	}
}
