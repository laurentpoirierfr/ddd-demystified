package entrepot_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/entrepot/internal/entrepot"
)

// Les démonstrations du chapitre V.14.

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

func virgule(f float64, decimales int) string {
	s := fmt.Sprintf("%.*f", decimales, f)
	entier, dec, _ := strings.Cut(s, ".")
	n := 0
	fmt.Sscan(entier, &n)
	if dec == "" {
		return mille(n)
	}
	return mille(n) + "," + dec
}

func euros(centimes int64) string {
	return fmt.Sprintf("%s,%02d €", mille(int(centimes/100)), centimes%100)
}

func (e *env) tableau(t *testing.T, parTranche bool, k int, annee int) []string {
	t.Helper()
	lignes, err := e.entrepot.Sinistralite(context.Background(), Fin, parTranche, k)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, l := range lignes {
		if l.Annee != annee {
			continue
		}
		col := l.Nature
		if parTranche {
			col = fmt.Sprintf("%-22s %s", l.Nature, l.Segment[3:])
		}
		if l.Masquee {
			out = append(out, fmt.Sprintf("%-40s %s", col, "— moins de 10 contrats, masquée"))
			continue
		}
		out = append(out, fmt.Sprintf("%-40s %6s contrats %9s c.-a. %5s sinistres  fréq. %6s %%  coût moyen %12s",
			col, mille(l.Contrats), virgule(l.Exposition, 1), mille(l.Sinistres), virgule(100*l.Frequence, 2), euros(l.CoutMoyen)))
	}
	return out
}

func colonnes(t *testing.T, e *env, table string) string {
	t.Helper()
	rows, err := e.pool.Query(context.Background(),
		`SELECT column_name FROM information_schema.columns WHERE table_name = $1 ORDER BY ordinal_position`, table)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var c []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		c = append(c, s)
	}
	return strings.Join(c, ", ")
}

// Page V.14.1 : un entrepôt nourri par les événements.
func TestDemoEntrepot(t *testing.T) {
	ctx := context.Background()
	e := nouvelEnv(t)

	t.Log("1. Ce que publie Contrats quand Mme Martin souscrit, et ce que l'entrepôt en garde")
	for _, ev := range e.journaux.evts {
		if ev.msg.Entetes["ce_subject"] == "H-1042" && ev.msg.Entetes["ce_type"] == "contrat.souscrit.v2" {
			var d map[string]any
			_ = json.Unmarshal(ev.msg.Donnees, &d)
			a, b := d["assure"].(map[string]any), d["bien"].(map[string]any)
			t.Logf("   %s, %s", ev.msg.Entetes["ce_type"], ev.msg.Entetes["ce_id"])
			t.Logf("   assure.nom %.18s…  assure.courriel %.18s…  bien.adresse %.18s…", a["nom"], a["courriel"], b["adresse"])
			t.Logf("   bien.valeur_centimes %.0f, effet %s, %d garanties", b["valeur_centimes"], d["effet"], len(d["garanties"].([]any)))
		}
	}

	t.Log("2. Le chargement : deux ans de journaux, contrats et sinistres mêlés dans l'ordre de publication")
	d0 := time.Now()
	n := e.charger(t)
	t.Logf("   %s messages rangés en %s s", mille(n), virgule(time.Since(d0).Seconds(), 1))
	for _, tb := range []string{"contrats", "garanties", "sinistres"} {
		t.Logf("   %-10s %6s lignes : %s", tb, mille(e.compter(t, "SELECT count(*) FROM "+tb)), colonnes(t, e, tb))
	}
	p, err := e.coffre.Pseudonyme(ctx, "H-1042", entrepot.Usage, "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	var effet time.Time
	var tranche string
	if err := e.pool.QueryRow(ctx, `SELECT effet, tranche FROM contrats WHERE contrat_p = $1`, p).Scan(&effet, &tranche); err != nil {
		t.Fatal(err)
	}
	t.Logf("   H-1042 dans l'entrepôt : contrat_p %s, effet %s, tranche « %s »", p, effet.Format("02/01/2006"), tranche[3:])

	t.Log("3. La sinistralité de 2026, par garantie : ce que demandent les actuaires")
	avant := e.tableau(t, false, 10, 2026)
	for _, l := range avant {
		t.Logf("   %s", l)
	}

	t.Log("4. Les journaux livrés une seconde fois (au moins une fois, chapitre V.4)")
	t.Logf("   %d message rangé, %s déjà lus ; le tableau identique : %v", e.charger(t), mille(len(e.journaux.evts)),
		reflect.DeepEqual(avant, e.tableau(t, false, 10, 2026)))
}

// Les échantillons de Contrats (chapitre V.10), lus par l'entrepôt.
func TestLireLesEchantillons(t *testing.T) {
	dir := os.Getenv("ECHANTILLONS")
	if dir == "" {
		t.Skip("ECHANTILLONS non défini")
	}
	ctx := context.Background()
	e := nouvelEnv(t)
	fichiers, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	// La souscription d'abord : les autres événements parlent d'un contrat
	// déjà souscrit, comme dans le topic.
	sort.SliceStable(fichiers, func(i, j int) bool {
		return strings.Contains(fichiers[i], "souscrit") && !strings.Contains(fichiers[j], "souscrit")
	})
	for _, f := range fichiers {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m entrepot.Message
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		avant := e.contenu(t)
		err = e.entrepot.Recevoir(ctx, m)
		issue := "ignoré"
		switch {
		case err != nil:
			issue = "erreur : " + err.Error()
		case e.contenu(t) != avant:
			issue = "rangé"
		}
		t.Logf("   %-36s %s", m.Entetes["ce_type"], issue)
	}
}

// Page V.14.2 : pseudonymiser, et ce qui identifie encore.
func TestDemoPseudonymes(t *testing.T) {
	ctx := context.Background()
	e := nouvelEnv(t)
	e.charger(t)

	t.Log("1. Une empreinte SHA-256 du numéro n'est pas un pseudonyme")
	cible := sha256.Sum256([]byte("H-1042"))
	t.Logf("   sha256(\"H-1042\") = %x…", cible[:8])
	cibles := map[[32]byte]bool{}
	for n := range e.journaux.valeurs {
		cibles[sha256.Sum256([]byte(n))] = true
	}
	d0 := time.Now()
	essais, retrouves := 0, 0
	for chiffres := 4; chiffres <= 7; chiffres++ {
		max := 1
		for range chiffres {
			max *= 10
		}
		for i := range max {
			essais++
			if cibles[sha256.Sum256([]byte(fmt.Sprintf("H-%0*d", chiffres, i)))] {
				retrouves++
			}
		}
	}
	t.Logf("   tous les numéros de 4 à 7 chiffres essayés : %s empreintes calculées en %s s", mille(essais), virgule(time.Since(d0).Seconds(), 1))
	t.Logf("   les %s numéros du portefeuille, retrouvés depuis leur empreinte : %s", mille(len(cibles)), mille(retrouves))

	t.Log("2. Le pseudonyme de l'entrepôt : HMAC, avec une clé du coffre propre au contrat")
	p, err := e.coffre.Pseudonyme(ctx, "H-1042", entrepot.Usage, "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	autre, err := e.coffre.Pseudonyme(ctx, "H-1042", "partenaire", "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   H-1042, usage « entrepot »   : %s", p)
	t.Logf("   H-1042, usage « partenaire » : %s", autre)
	t.Logf("   ses sinistres retrouvés par le pseudonyme : %d, réglé(s) %s",
		e.compter(t, `SELECT count(*) FROM sinistres WHERE contrat_p = $1`, p), euros(int64(e.compter(t, `SELECT sum(indemnite_centimes) FROM sinistres WHERE contrat_p = $1`, p))))

	t.Log("3. Ce qui identifie sans nom : la valeur exacte du bien, telle que les événements la publient")
	compte := map[int64]int{}
	for _, v := range e.journaux.valeurs {
		compte[v]++
	}
	uniques := 0
	for _, v := range e.journaux.valeurs {
		if compte[v] == 1 {
			uniques++
		}
	}
	t.Logf("   %s biens sur %s ont une valeur que nul autre ne partage (%s %%)", mille(uniques), mille(len(e.journaux.valeurs)),
		virgule(100*float64(uniques)/float64(len(e.journaux.valeurs)), 1))
	var tranches []string
	rows, err := e.pool.Query(ctx, `SELECT tranche, count(*) FROM contrats GROUP BY 1 ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var tr string
		var n int
		if err := rows.Scan(&tr, &n); err != nil {
			t.Fatal(err)
		}
		tranches = append(tranches, fmt.Sprintf("%s : %s", tr[3:], mille(n)))
	}
	rows.Close()
	t.Logf("   l'entrepôt ne garde que la tranche : %s", strings.Join(tranches, " ; "))

	t.Log("4. La sinistralité de 2026 par tranche de valeur, cases de moins de 10 contrats masquées")
	for _, l := range e.tableau(t, true, 10, 2026) {
		if strings.HasPrefix(l, "degat-des-eaux") || strings.HasPrefix(l, "incendie") {
			t.Logf("   %s", l)
		}
	}
	sansMasque, err := e.entrepot.Sinistralite(ctx, Fin, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range sansMasque {
		if l.Annee == 2026 && l.Nature == "incendie" && strings.HasPrefix(l.Segment, "4.") {
			t.Logf("   sans le masque, incendie, 1 M€ et plus : %d contrats, %d sinistre(s), coût moyen %s", l.Contrats, l.Sinistres, euros(l.CoutMoyen))
		}
	}
}

// Page V.14.3 : l'oubli, jusque dans l'entrepôt.
func TestDemoOubli(t *testing.T) {
	ctx := context.Background()
	e := nouvelEnv(t)
	e.charger(t)
	p, err := e.coffre.Pseudonyme(ctx, "H-1042", entrepot.Usage, "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	martin := func() string {
		var n int
		var total int64
		if err := e.pool.QueryRow(ctx, `SELECT count(*), coalesce(sum(indemnite_centimes), 0) FROM sinistres WHERE contrat_p = $1`, p).Scan(&n, &total); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("contrat %d ligne(s), garanties %d, sinistres %d (%s)",
			e.compter(t, `SELECT count(*) FROM contrats WHERE contrat_p = $1`, p),
			e.compter(t, `SELECT count(*) FROM garanties WHERE contrat_p = $1`, p), n, euros(total))
	}

	t.Log("1. Mme Martin dans l'entrepôt, sous son pseudonyme")
	t.Logf("   pseudonyme de H-1042 : %s ; %s", p, martin())
	avant := e.tableau(t, false, 10, 2026)

	t.Log("2. Mme Martin demande l'effacement : le coffre oublie la clé de H-1042 (chapitre VII.5)")
	if _, err := e.coffrePG.Exec(ctx, `DELETE FROM cles WHERE sujet = 'H-1042'`); err != nil {
		t.Fatal(err)
	}
	_, err = e.coffre.Pseudonyme(ctx, "H-1042", entrepot.Usage, "H-1042")
	t.Logf("   le pseudonyme de H-1042, recalculé : %v", err)
	t.Logf("   les lignes de %s : %s", p, martin())
	t.Logf("   la sinistralité de 2026, inchangée : %v", reflect.DeepEqual(avant, e.tableau(t, false, 10, 2026)))

	t.Log("3. L'entrepôt reconstruit depuis le début des journaux")
	if err := e.entrepot.Vider(ctx); err != nil {
		t.Fatal(err)
	}
	n := e.charger(t)
	t.Logf("   %s messages rangés ; %d pseudonymes demandés pour un contrat oublié, tirés au hasard, gardés nulle part", mille(n), e.entrepot.Oublies)
	t.Logf("   les lignes de %s : %s", p, martin())
	var autre string
	if err := e.pool.QueryRow(ctx, `SELECT contrat_p FROM sinistres WHERE survenu = '2026-09-08' AND indemnite_centimes = 164000`).Scan(&autre); err != nil {
		t.Fatal(err)
	}
	t.Logf("   le dégât des eaux du 08/09 (1 640,00 €) est toujours là, sous un autre pseudonyme : %v", autre != p && len(autre) == 16)
	t.Logf("   la sinistralité de 2026, inchangée : %v", reflect.DeepEqual(avant, e.tableau(t, false, 10, 2026)))
}

// contenu : une empreinte de tout ce que l'entrepôt range.
func (e *env) contenu(t *testing.T) string {
	t.Helper()
	var s string
	if err := e.pool.QueryRow(context.Background(), `SELECT md5(
		coalesce((SELECT string_agg(c::text, ';' ORDER BY c::text) FROM contrats c), '') ||
		coalesce((SELECT string_agg(g::text, ';' ORDER BY g::text) FROM garanties g), '') ||
		coalesce((SELECT string_agg(s::text, ';' ORDER BY s::text) FROM sinistres s), ''))`).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
