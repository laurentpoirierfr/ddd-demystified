package contrat

// Les tests du chapitre V.8 : les avenants datés dans l'agrégat du service.
// Ils rejouent l'histoire du chapitre IV.6 (le courrier égaré de Mme
// Martin) et journalisent ce que le contrat répond (go test -v).

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// le : un instant de 2026.
func le(mois time.Month, jour, heure int) time.Time {
	return time.Date(2026, mois, jour, heure, 0, 0, 0, time.UTC)
}

// garantiesEnBref : « dégât des eaux 5 000 €, vol 8 000 € », les natures
// dans l'ordre du contrat, sans l'incendie ni la catastrophe naturelle, qui
// ne changent pas dans ces histoires.
func garantiesEnBref(v Version) string {
	var parts []string
	for _, g := range v.Garanties {
		if g.Nature != Incendie && g.Nature != CatastropheNaturelle {
			parts = append(parts, fmt.Sprintf("%s %s", g.Nature, g.Plafond))
		}
	}
	if v.Suspendu {
		parts = append(parts, "SUSPENDU")
	}
	return strings.Join(parts, ", ")
}

func jj(t time.Time) string {
	if t.IsZero() {
		return "—    "
	}
	return t.Format("02/01")
}

func journaliserHistorique(t *testing.T, c *Contrat) {
	t.Helper()
	t.Log("  effet du  au     saisie le    remplacée le  garanties")
	for _, v := range c.Historique() {
		remplacee := "—"
		if !v.Courante() {
			remplacee = v.RemplaceeLe.Format("02/01 15h")
		}
		t.Logf("  %s     %s  %s    %-12s  %s", jj(v.Du), jj(v.Au), v.SaisieLe.Format("02/01 15h"), remplacee, garantiesEnBref(v))
	}
}

func couverture(t *testing.T, c *Contrat, jour, connuLe time.Time) string {
	t.Helper()
	v, err := c.Couverture(jour, connuLe)
	if err != nil {
		return err.Error()
	}
	return garantiesEnBref(v)
}

func franchise300() valeur.Franchise { return valeur.FranchiseFixe(valeur.Euros(300)) }

// L'avenant rétroactif : saisi le 5 avril, effet au 1er mars. Le dégât des
// eaux du 10 mars a été réglé le 20 mars avec le plafond d'alors.
func TestLAvenantRetroactifDansLeService(t *testing.T) {
	c := souscrire(t)
	vol := Garantie{Vol, franchise300(), valeur.Euros(8000), 0}
	if err := c.AjouterGarantie(vol, le(3, 21, 10)); err != nil {
		t.Fatal(err)
	}
	t.Log("souscrit le 01/01, vol ajouté le 21/03 ; le dégât des eaux du 10/03 est réglé le 20/03")
	t.Logf("  le 20/03, couverture du 10/03          : %s", couverture(t, c, le(3, 10, 0), le(3, 20, 12)))
	c.RetirerEvenements()

	if err := c.Amender(le(3, 1, 0), PorterPlafond(DegatDesEaux, valeur.Euros(5000)), le(4, 5, 10)); err != nil {
		t.Fatal(err)
	}
	t.Log("le 05/04, avenant saisi : plafond dégât des eaux 5 000 €, effet au 01/03")
	journaliserHistorique(t, c)
	maintenant := le(4, 5, 11)
	for _, q := range []struct {
		quoi          string
		jour, connuLe time.Time
	}{
		{"le 10/03, selon ce qu'on savait le 20/03", le(3, 10, 0), le(3, 20, 12)},
		{"le 10/03, selon ce qu'on sait            ", le(3, 10, 0), maintenant},
		{"le 25/03, selon ce qu'on sait            ", le(3, 25, 0), maintenant},
		{"le 10/02, selon ce qu'on sait            ", le(2, 10, 0), maintenant},
	} {
		t.Logf("  couverture %s : %s", q.quoi, couverture(t, c, q.jour, q.connuLe))
	}
	t.Log("événements de l'avenant :")
	for _, e := range c.RetirerEvenements() {
		switch e := e.(type) {
		case PlafondModifie:
			t.Logf("  %-30s %s : %s → %s", e.Type(), e.Nature, e.Ancien, e.Nouveau)
		case AvenantRetroactif:
			t.Logf("  %-30s effet %s, %d versions depuis :", e.Type(), jj(e.Effet), len(e.Versions))
			for _, v := range e.Versions {
				t.Logf("  %-30s   du %s au %s : %s", "", jj(v.Du), jj(v.Au), garantiesEnBref(v))
			}
		default:
			t.Logf("  %s", e.Type())
		}
	}
	if got, _ := c.Couverture(le(3, 10, 0), le(3, 20, 12)); got.Garanties[1].Plafond != valeur.Euros(2000) {
		t.Errorf("le passé tel qu'on le savait a changé : %v", got.Garanties[1].Plafond)
	}
}

// Un avenant est un changement, pas une valeur : il s'applique à toutes les
// versions qui suivent sa date d'effet, sauf celles qu'un avenant déjà
// saisi a rendues sans objet.
func TestUnChangementPasUneValeur(t *testing.T) {
	c := souscrire(t)
	if err := c.AjouterGarantie(Garantie{Vol, franchise300(), valeur.Euros(8000), 0}, le(3, 21, 10)); err != nil {
		t.Fatal(err)
	}
	if err := c.RetirerGarantie(Vol, le(4, 10, 10)); err != nil {
		t.Fatal(err)
	}
	t.Log("vol ajouté le 21/03, retiré le 10/04 ; le 12/04, avenant : plafond vol 9 000 €, effet au 25/03")
	if err := c.Amender(le(3, 25, 0), PorterPlafond(Vol, valeur.Euros(9000)), le(4, 12, 10)); err != nil {
		t.Fatal(err)
	}
	journaliserHistorique(t, c)
	t.Logf("  couverture le 30/03 : %s", couverture(t, c, le(3, 30, 0), le(4, 12, 11)))
	t.Logf("  couverture le 15/04 : %s", couverture(t, c, le(4, 15, 0), le(4, 12, 11)))
}

// Ce que l'agrégat refuse d'un avenant daté.
func TestLesRefusDUnAvenantDate(t *testing.T) {
	c := souscrire(t)
	saisie := le(4, 5, 10)
	for _, r := range []struct {
		quoi  string
		effet time.Time
		ch    Changement
	}{
		{"effet au 01/05, saisi le 05/04         ", le(5, 1, 0), PorterPlafond(DegatDesEaux, valeur.Euros(5000))},
		{"effet au 01/12/2025, avant le contrat  ", time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), PorterPlafond(DegatDesEaux, valeur.Euros(5000))},
		{"retirer la cat. nat. au 01/02          ", le(2, 1, 0), Retrait(CatastropheNaturelle)},
		{"plafond 400 000 € au 01/02             ", le(2, 1, 0), PorterPlafond(Incendie, valeur.Euros(400000))},
	} {
		err := c.Amender(r.effet, r.ch, saisie)
		code, msg, _ := Refus(err)
		t.Logf("  %s : %s (%s)", r.quoi, msg, code)
		if !errors.Is(err, ErrRegle) {
			t.Errorf("%s : %v", r.quoi, err)
		}
	}
	if len(c.Historique()) != 1 {
		t.Errorf("un refus a laissé une trace : %d versions", len(c.Historique()))
	}
}

// La suspension est un avenant comme un autre : datée, et lisible après
// coup.
func TestLaSuspension(t *testing.T) {
	c := souscrire(t)
	if err := c.Amender(le(5, 1, 0), Suspension("prime impayée"), le(5, 2, 9)); err != nil {
		t.Fatal(err)
	}
	if err := c.Amender(le(5, 20, 0), RemiseEnVigueur(), le(5, 20, 15)); err != nil {
		t.Fatal(err)
	}
	err := c.Amender(le(5, 25, 0), RemiseEnVigueur(), le(5, 25, 9))
	_, msg, _ := Refus(err)
	t.Log("suspendu au 01/05 (saisi le 02/05), remis en vigueur au 20/05")
	journaliserHistorique(t, c)
	for _, j := range []time.Time{le(4, 30, 0), le(5, 12, 0), le(5, 20, 0)} {
		v, _ := c.Couverture(j, le(5, 25, 9))
		t.Logf("  le %s : couvert %-5v %s", jj(j), !v.Suspendu, garantiesEnBref(v))
	}
	t.Logf("  remettre en vigueur une seconde fois : %s", msg)
}
