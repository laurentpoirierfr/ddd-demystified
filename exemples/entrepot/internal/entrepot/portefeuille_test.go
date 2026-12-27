package entrepot_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/entrepot/internal/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/entrepot/internal/entrepot"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/entrepot/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

// Fin : la fin de l'observation, le 01/01/2027 exclu.
var Fin = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

// evenement : un message, et l'instant où il a été publié (pour l'ordre).
type evenement struct {
	le  time.Time
	msg entrepot.Message
}

// journaux : ce que les topics contrats et sinistres auraient reçu, dans
// l'ordre de publication. Graine fixe.
type journaux struct {
	evts    []evenement
	valeurs map[string]int64 // la valeur exacte de chaque bien, telle que publiée
	sujets  []string
	r       *rand.Rand
	n, s    int
}

// scelle imite une valeur scellée par le coffre de Contrats (VII.5).
func (j *journaux) scelle() string {
	b := make([]byte, 24)
	for i := range b {
		b[i] = byte(j.r.IntN(256))
	}
	return "coffre:v1:" + base64.RawStdEncoding.EncodeToString(b)
}

func (j *journaux) publier(le time.Time, source, typ, sujet string, donnees any) {
	j.n++
	b, err := json.Marshal(donnees)
	if err != nil {
		panic(err)
	}
	j.evts = append(j.evts, evenement{le, entrepot.Message{Entetes: map[string]string{
		"ce_specversion": "1.0", "ce_id": fmt.Sprintf("evt-%06d", j.n), "ce_type": typ, "ce_source": source,
		"ce_subject": sujet, "ce_time": le.Format(time.RFC3339), "content-type": "application/json",
	}, Donnees: b}})
}

type garantieV2 struct {
	Nature          string         `json:"nature"`
	Franchise       map[string]int `json:"franchise"`
	PlafondCentimes int64          `json:"plafond_centimes"`
	VetustePourcent int64          `json:"vetuste_pourcent"`
}

func g(nature string, plafond int64) garantieV2 {
	return garantieV2{Nature: nature, Franchise: map[string]int{"fixe_centimes": 30000}, PlafondCentimes: plafond}
}

func (j *journaux) souscrire(n string, effet time.Time, valeur int64, gs []garantieV2) {
	j.valeurs[n] = valeur
	j.sujets = append(j.sujets, n)
	j.publier(effet.Add(9*time.Hour), "assurance/contrats", "contrat.souscrit.v2", n, map[string]any{
		"contrat": n,
		"assure":  map[string]string{"nom": j.scelle(), "courriel": j.scelle()},
		"bien":    map[string]any{"adresse": j.scelle(), "valeur_centimes": valeur},
		"effet":   effet.Format(time.DateOnly), "garanties": gs, "le": effet.Add(9 * time.Hour),
	})
}

// sinistre publie la vie d'un dossier : déclaré, puis réglé ou refusé,
// sauf s'il est encore en cours à la fin de l'observation.
func (j *journaux) sinistre(contrat, nature string, survenu time.Time, indemnite int64, refuse bool) {
	j.s++
	num := fmt.Sprintf("S-%06d", j.s)
	declare := survenu.AddDate(0, 0, 1+j.r.IntN(5)).Add(10 * time.Hour)
	v := func(seq int, etat string, montant int64, le time.Time) map[string]any {
		return map[string]any{"sinistre": num, "sequence": seq, "contrat": contrat, "nature": nature,
			"survenu": survenu.Format(time.DateOnly), "declare_le": declare, "etat": etat,
			"indemnite_centimes": montant, "escalade": false, "le": le}
	}
	j.publier(declare, "assurance/sinistres", "sinistre.declare.v1", num, v(1, "declare", 0, declare))
	fin := declare.AddDate(0, 0, 20+j.r.IntN(40))
	if !fin.Before(Fin) {
		return
	}
	if refuse {
		j.publier(fin, "assurance/sinistres", "sinistre.refuse.v1", num, v(2, "refuse", 0, fin))
		return
	}
	j.publier(fin, "assurance/sinistres", "sinistre.regle.v1", num, v(2, "regle", indemnite, fin))
}

// poisson tire un nombre d'événements de moyenne m (méthode de Knuth).
func (j *journaux) poisson(m float64) int {
	l, k, p := math.Exp(-m), 0, 1.0
	for {
		p *= j.r.Float64()
		if p <= l {
			return k
		}
		k++
	}
}

// Fréquences annuelles et coûts moyens (en euros) par garantie.
var risques = map[string]struct {
	frequence float64
	cout      float64
}{
	"incendie": {0.004, 22000}, "degat-des-eaux": {0.07, 1800}, "vol": {0.03, 2600},
	"bris-de-glace": {0.05, 420}, "catastrophe-naturelle": {0.01, 8500},
}

// Portefeuille : 5 000 contrats souscrits entre le 01/01/2025 et le
// 30/06/2026, et H-1042, le contrat de Mme Martin.
func Portefeuille() *journaux {
	j := &journaux{valeurs: map[string]int64{}, r: rand.New(rand.NewPCG(14, 2026))}
	debut := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	type periode struct {
		nature  string
		plafond int64
		du, au  time.Time
	}
	var expositions = map[string][]periode{}
	for i := range 5000 {
		n := fmt.Sprintf("H-%05d", 20000+i)
		effet := debut.AddDate(0, 0, j.r.IntN(546))
		valeur := int64(math.Exp(math.Log(250000)+0.45*j.r.NormFloat64())) * 100
		switch i {
		case 1717:
			valeur = 120000000
		case 2718:
			valeur = 180000000
		case 3141:
			valeur = 240000000
			effet = time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
		}
		gs := []garantieV2{g("incendie", valeur), g("degat-des-eaux", int64(2000+1000*j.r.IntN(4))*100), g("catastrophe-naturelle", valeur)}
		if j.r.IntN(100) < 40 {
			gs = append(gs, g("vol", 800000))
		}
		if j.r.IntN(100) < 30 {
			gs = append(gs, g("bris-de-glace", 150000))
		}
		j.souscrire(n, effet, valeur, gs)
		fin := Fin
		if j.r.IntN(100) < 12 && i != 3141 {
			if f := effet.AddDate(0, 0, 60+j.r.IntN(440)); f.Before(Fin) {
				fin = f
				j.publier(f.Add(-24*time.Hour+15*time.Hour), "assurance/contrats", "contrat.resilie.v1", n,
					map[string]any{"contrat": n, "fin": f.Format(time.DateOnly), "motif": "à la demande de l'assuré", "le": f.Add(-9 * time.Hour)})
			}
		}
		for _, x := range gs {
			expositions[n] = append(expositions[n], periode{x.Nature, x.PlafondCentimes, effet, fin})
		}
		if j.r.IntN(100) < 10 {
			if ajout := effet.AddDate(0, 0, 30+j.r.IntN(270)); ajout.Before(fin) && !aDeja(gs, "vol") {
				le := ajout.Add(11 * time.Hour)
				j.publier(le, "assurance/contrats", "contrat.garantie-ajoutee.v2", n,
					map[string]any{"contrat": n, "garantie": g("vol", 800000), "le": le})
				expositions[n] = append(expositions[n], periode{"vol", 800000, ajout, fin})
			}
		}
	}
	// Les sinistres, garantie par garantie, selon la durée d'exposition.
	for _, n := range j.sujets {
		for _, p := range expositions[n] {
			rq := risques[p.nature]
			jours := int(p.au.Sub(p.du).Hours() / 24)
			for range j.poisson(rq.frequence * float64(jours) / 365.25) {
				survenu := p.du.AddDate(0, 0, j.r.IntN(jours))
				cout := int64(rq.cout*math.Exp(0.8*j.r.NormFloat64()-0.32)) * 100
				j.sinistre(n, p.nature, survenu, min(cout, p.plafond), j.r.IntN(100) < 9)
			}
		}
	}
	// Le seul bien à 2,4 M€ brûle le 14/02/2026 : la presse locale en parle.
	j.sinistre("H-23141", "incendie", time.Date(2026, 2, 14, 0, 0, 0, 0, time.UTC), 18000000, false)
	// Mme Martin : souscrit le 01/01/2026, le vol ajouté le 21/03, un dégât
	// des eaux le 08/09, réglé 1 640 €.
	martin := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	j.souscrire("H-1042", martin, 30000000, []garantieV2{g("incendie", 14000000), g("degat-des-eaux", 200000), g("catastrophe-naturelle", 14000000)})
	le := time.Date(2026, 3, 21, 10, 0, 0, 0, time.UTC)
	j.publier(le, "assurance/contrats", "contrat.garantie-ajoutee.v2", "H-1042", map[string]any{"contrat": "H-1042", "garantie": g("vol", 800000), "le": le})
	j.sinistre("H-1042", "degat-des-eaux", time.Date(2026, 9, 8, 0, 0, 0, 0, time.UTC), 164000, false)

	sort.SliceStable(j.evts, func(a, b int) bool { return j.evts[a].le.Before(j.evts[b].le) })
	return j
}

func aDeja(gs []garantieV2, nature string) bool {
	for _, x := range gs {
		if x.Nature == nature {
			return true
		}
	}
	return false
}

// env : un coffre et un entrepôt, chacun sa base.
type env struct {
	coffre   *coffre.Coffre
	coffrePG *pgxpool.Pool
	pool     *pgxpool.Pool
	entrepot *entrepot.Entrepot
	journaux *journaux
}

// CleDe : la clé du coffre d'un sujet, tirée de son nom pour que la
// démonstration donne les mêmes pseudonymes à chaque passage. Le vrai
// coffre les tire au hasard.
func CleDe(sujet string) []byte {
	k := sha256.Sum256([]byte("démonstration " + sujet))
	return k[:]
}

func nouvelEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	e := &env{journaux: Portefeuille()}
	urlCoffre := testenv.PostgresURL(t)
	var err error
	if e.coffrePG, err = pgxpool.New(ctx, urlCoffre); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.coffrePG.Close)
	// Les clés que Contrats a créées en scellant les données de ses assurés.
	if _, err := e.coffrePG.Exec(ctx, `CREATE TABLE cles (sujet text PRIMARY KEY, cle bytea NOT NULL CHECK (length(cle) = 32),
		cree_le timestamptz NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	for _, s := range e.journaux.sujets {
		if _, err := e.coffrePG.Exec(ctx, `INSERT INTO cles (sujet, cle) VALUES ($1, $2)`, s, CleDe(s)); err != nil {
			t.Fatal(err)
		}
	}
	if e.coffre, err = coffre.Ouvrir(ctx, urlCoffre); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.coffre.Fermer)
	if e.pool, err = pgxpool.New(ctx, testenv.PostgresURL(t)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.pool.Close)
	if e.entrepot, err = entrepot.Ouvrir(ctx, e.pool, e.coffre); err != nil {
		t.Fatal(err)
	}
	return e
}

// charger remet tous les messages à l'entrepôt, et rend combien il en a
// rangé (les autres étaient déjà lus).
func (e *env) charger(t *testing.T) int {
	t.Helper()
	ctx := context.Background()
	avant := e.compter(t, "SELECT count(*) FROM lus")
	for _, ev := range e.journaux.evts {
		if err := e.entrepot.Recevoir(ctx, ev.msg); err != nil {
			t.Fatalf("%s %s : %v", ev.msg.Entetes["ce_id"], ev.msg.Entetes["ce_type"], err)
		}
	}
	return e.compter(t, "SELECT count(*) FROM lus") - avant
}

func (e *env) compter(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
