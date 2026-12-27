package sinistre_test

// Une petite grammaire pour écrire les règles du dossier de sinistre en
// given-when-then : given, ce qui s'est déjà passé ; when, la commande, la
// réponse ou l'échéance du jour ; then, ce que le dossier décide. Chaque pas
// et chaque attendu porte sa phrase, dans les mots du métier : un scénario
// qui échoue se lit comme une règle qui n'est plus tenue.

import (
	"errors"
	"flag"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// go test -run TestRegles -args -spec écrit toutes les règles, en clair.
var spec = flag.Bool("spec", false, "écrire les scénarios en given-when-then")

var (
	t0      = time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)
	survenu = time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)
)

// scenario est un exemple d'une règle du métier.
type scenario struct {
	nom   string
	given []pas
	when  pas
	then  []attendu
}

// regle regroupe les scénarios d'une même règle.
type regle struct {
	nom       string
	scenarios []scenario
}

// dossier est le monde d'un scénario : le sinistre, l'heure, et les
// échéances qu'il a planifiées.
type dossier struct {
	s          *sinistre.Sinistre
	maintenant time.Time
	echeances  []sinistre.Echeance
	echues     []sinistre.Echeance
	faits      []sinistre.Fait // tous les faits enregistrés, pour les rejouer
}

// pas est une phrase du given ou du when, et ce qu'elle fait au dossier.
type pas struct {
	phrase string
	faire  func(d *dossier) error
}

// issue est ce que le when a produit.
type issue struct {
	err  error
	s    *sinistre.Sinistre
	cmds []sinistre.Commande
	ech  []sinistre.Echeance
	evts []sinistre.Evenement
}

// attendu est une phrase du then ; ecart rend ce qui a été obtenu à la
// place, ou "" si le dossier s'y conforme.
type attendu struct {
	phrase string
	ecart  func(i issue) string
}

// jouer rejoue le given, applique le when, et compare l'issue au then.
func jouer(t *testing.T, r string, sc scenario) {
	t.Helper()
	d := &dossier{maintenant: t0}
	for _, p := range sc.given {
		if err := p.faire(d); err != nil {
			t.Fatalf("given %s : %v", p.phrase, err)
		}
		d.effets()
	}
	i := issue{err: sc.when.faire(d), s: d.s}
	i.cmds, i.ech, i.evts = d.effets()
	var b strings.Builder
	ok := true
	fmt.Fprintf(&b, "  %s\n", sc.nom)
	for k, p := range sc.given {
		fmt.Fprintf(&b, "    %-5s %s\n", mot(k, "given"), p.phrase)
	}
	fmt.Fprintf(&b, "    %-5s %s\n", "when", sc.when.phrase)
	for k, a := range sc.then {
		e := a.ecart(i)
		if e == "" {
			fmt.Fprintf(&b, "    %-5s %s\n", mot(k, "then"), a.phrase)
			continue
		}
		ok = false
		fmt.Fprintf(&b, "    %-5s %s   ✗ obtenu : %s\n", mot(k, "then"), a.phrase, e)
	}
	if e := rejoue(d); e != "" {
		ok = false
		fmt.Fprintf(&b, "    rejoué depuis ses faits, le dossier diffère : %s\n", e)
	}
	switch {
	case !ok:
		t.Error("\nrègle : " + r + "\n" + b.String())
	case *spec:
		fmt.Print(b.String())
	}
}

func mot(k int, premier string) string {
	if k == 0 {
		return premier
	}
	return "and"
}

// effets relève les effets du dernier pas, et garde les échéances pour les
// faire échoir plus tard.
func (d *dossier) effets() ([]sinistre.Commande, []sinistre.Echeance, []sinistre.Evenement) {
	if d.s == nil {
		return nil, nil, nil
	}
	d.faits = append(d.faits, d.s.Nouveaux()...)
	c, e, v := d.s.Effets()
	d.echeances = append(d.echeances, e...)
	return c, e, v
}

// --- Les pas -----------------------------------------------------------

// couvertureH1042 : dégât des eaux, franchise fixe 300 €, plafond 2 000 €.
func couvertureH1042() *couverture.Couverture {
	return couverture.Ouvrir(couverture.ContratOuvert{Numero: "H-1042", Effet: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Garanties: []couverture.Garantie{{Nature: "degat-des-eaux", Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(2000)}}})
}

func lireIBAN(s string) valeur.IBAN {
	i, err := valeur.LireIBAN(s)
	if err != nil {
		panic(err)
	}
	return i
}

func declarationLe(nature couverture.Nature, le time.Time) pas {
	return pas{fmt.Sprintf("%s survenu le %s est déclaré sur H-1042", libelles[nature], le.Format("02/01")), func(d *dossier) error {
		s, err := sinistre.Declarer(sinistre.Declaration{Numero: "S-000001", Contrat: "H-1042", Nature: nature, Survenu: le,
			IBAN: lireIBAN("FR76 3000 6000 0112 3456 7890 189")}, couvertureH1042(), d.maintenant)
		d.s = s
		return err
	}}
}

var libelles = map[couverture.Nature]string{"degat-des-eaux": "un dégât des eaux", "vol": "un vol"}

// declaration : le contrat H-1042 couvre le dégât des eaux (franchise
// 300 €, plafond 2 000 €), pas le vol.
func declaration(nature couverture.Nature) pas { return declarationLe(nature, survenu) }

func expertise(euros int64) pas {
	m := valeur.Euros(euros)
	return pas{fmt.Sprintf("l'expert chiffre les dommages à %s", m), func(d *dossier) error {
		return d.s.EnregistrerExpertise(m, d.maintenant)
	}}
}

func recevoir(phrase string, r func(demande string) sinistre.Reponse, n int) pas {
	return pas{fmt.Sprintf(phrase, n), func(d *dossier) error {
		d.s.Recevoir(r(fmt.Sprintf("%s/R%d", d.s.Numero(), n)), d.maintenant)
		return nil
	}}
}

func virement(n int) pas {
	return recevoir("Indemnisation confirme le virement R%d", func(id string) sinistre.Reponse {
		return sinistre.ReglementEffectue{DemandeID: id, Le: t0}
	}, n)
}

func rejet(n int) pas {
	return recevoir("la banque rejette le virement R%d : compte clos", func(id string) sinistre.Reponse {
		return sinistre.ReglementRejete{DemandeID: id, Motif: "compte clos"}
	}, n)
}

func annulation(n int) pas {
	return recevoir("Indemnisation annule le virement R%d avant son départ", func(id string) sinistre.Reponse {
		return sinistre.ReglementAnnule{DemandeID: id}
	}, n)
}

func rectification() pas {
	return pas{"l'assuré donne un nouvel IBAN", func(d *dossier) error {
		return d.s.RectifierCoordonnees(lireIBAN("FR7630004000031234567890143"), d.maintenant)
	}}
}

func resiliation(jour, mois int) pas {
	fin := time.Date(2026, time.Month(mois), jour, 0, 0, 0, 0, time.UTC)
	return pas{fmt.Sprintf("le contrat est résilié au %s", fin.Format("02/01")), func(d *dossier) error {
		d.s.ContratClos(fin, d.maintenant)
		return nil
	}}
}

// echeance fait échoir, à sa date, la plus ancienne échéance du type qui
// n'a pas encore échu.
func echeance(t sinistre.TypeEcheance) pas {
	return pas{fmt.Sprintf("l'échéance %s arrive à terme", t), func(d *dossier) error {
		for k, e := range d.echeances {
			if e.Type == t {
				d.echeances = slices.Delete(d.echeances, k, k+1)
				d.echues = append(d.echues, e)
				d.maintenant = e.Le
				d.s.Echoir(e, d.maintenant)
				return nil
			}
		}
		return fmt.Errorf("aucune échéance %s planifiée", t)
	}}
}

// redelivrance livre une seconde fois la dernière échéance échue.
func redelivrance() pas {
	return pas{"la même échéance est livrée une seconde fois", func(d *dossier) error {
		if len(d.echues) == 0 {
			return errors.New("aucune échéance échue")
		}
		d.s.Echoir(d.echues[len(d.echues)-1], d.maintenant)
		return nil
	}}
}

// --- Les attendus --------------------------------------------------------

func etat(e sinistre.Etat) attendu {
	return attendu{fmt.Sprintf("le dossier est %s", e), func(i issue) string {
		if i.s == nil {
			return "aucun dossier"
		}
		if i.s.Etat() != e {
			return string(i.s.Etat())
		}
		return ""
	}}
}

func evenements(types ...sinistre.TypeEvenement) attendu {
	return attendu{"il publie " + joindre(types), func(i issue) string {
		var got []sinistre.TypeEvenement
		for _, e := range i.evts {
			got = append(got, e.Type)
		}
		if !slices.Equal(got, types) {
			return joindre(got)
		}
		return ""
	}}
}

func echeances(types ...sinistre.TypeEcheance) attendu {
	phrase := "il surveille " + joindre(types)
	if len(types) == 0 {
		phrase = "il ne surveille aucun délai"
	}
	return attendu{phrase, func(i issue) string {
		var got []sinistre.TypeEcheance
		for _, e := range i.ech {
			got = append(got, e.Type)
		}
		if !slices.Equal(got, types) {
			return joindre(got)
		}
		return ""
	}}
}

// echeanceLe : le délai tombe ce jour-là (le dossier est déclaré le 16/03).
func echeanceLe(t sinistre.TypeEcheance, jour, mois int) attendu {
	le := time.Date(2026, time.Month(mois), jour, 0, 0, 0, 0, time.UTC)
	return attendu{fmt.Sprintf("l'échéance %s tombe le %s", t, le.Format("02/01")), func(i issue) string {
		for _, e := range i.ech {
			if e.Type == t {
				if e.Le.Format(time.DateOnly) != le.Format(time.DateOnly) {
					return e.Le.Format("02/01")
				}
				return ""
			}
		}
		return "aucune"
	}}
}

func reglementDemande(n int, euros int64) attendu {
	m := valeur.Euros(euros)
	return attendu{fmt.Sprintf("le règlement R%d de %s est demandé à Indemnisation", n, m), func(i issue) string {
		want := fmt.Sprintf("regler %s/R%d %s", i.s.Numero(), n, m)
		if got := commandes(i); got != want {
			return got
		}
		return ""
	}}
}

func ordre(nom string) attendu {
	return attendu{fmt.Sprintf("Indemnisation reçoit l'ordre %s", nom), func(i issue) string {
		if len(i.cmds) != 1 || i.cmds[0].Nom() != nom {
			return commandes(i)
		}
		return ""
	}}
}

func aucunOrdre() attendu {
	return attendu{"Indemnisation ne reçoit aucun ordre", func(i issue) string {
		if len(i.cmds) > 0 {
			return commandes(i)
		}
		return ""
	}}
}

func escalade() attendu {
	return attendu{"le dossier est confié à un gestionnaire senior", func(i issue) string {
		if !i.s.Escalade() {
			return "pas d'escalade"
		}
		return ""
	}}
}

func rang(n int) attendu {
	return attendu{fmt.Sprintf("l'événement porte le rang %d dans la vie du dossier", n), func(i issue) string {
		if len(i.evts) == 0 || i.evts[len(i.evts)-1].Sequence != n {
			return fmt.Sprint(i.evts)
		}
		return ""
	}}
}

// rienNeChange : ni événement, ni commande, ni échéance.
func rienNeChange() attendu {
	return attendu{"rien ne change : ni événement, ni commande, ni échéance", func(i issue) string {
		if len(i.evts)+len(i.cmds)+len(i.ech) > 0 {
			var types []sinistre.TypeEvenement
			for _, e := range i.evts {
				types = append(types, e.Type)
			}
			return fmt.Sprintf("événements [%s], commandes [%s], %d échéances", joindre(types), commandes(i), len(i.ech))
		}
		return ""
	}}
}

func refus(err error) attendu {
	return attendu{fmt.Sprintf("la commande est refusée (%v)", err), func(i issue) string {
		if !errors.Is(i.err, err) {
			return fmt.Sprint(i.err)
		}
		return ""
	}}
}

func commandes(i issue) string {
	var out []string
	for _, c := range i.cmds {
		if r, ok := c.(sinistre.ReglerIndemnite); ok {
			out = append(out, fmt.Sprintf("regler %s %s", r.DemandeID, r.Montant))
			continue
		}
		out = append(out, c.Nom()+" "+c.Demande())
	}
	return strings.Join(out, ", ")
}

func joindre[T ~string](v []T) string {
	if len(v) == 0 {
		return "rien"
	}
	s := make([]string, len(v))
	for k, x := range v {
		s[k] = string(x)
	}
	return strings.Join(s, ", ")
}

// rejoue refait le dossier à partir de ses faits (chapitre V.11) : il doit
// être celui que les commandes ont construit, à la version près (le nombre
// d'enregistrements pour l'un, de faits pour l'autre).
func rejoue(d *dossier) string {
	if d.s == nil {
		return ""
	}
	r, err := sinistre.Rejouer(d.faits)
	if err != nil {
		return err.Error()
	}
	a, b := d.s.Photo(), r.Photo()
	a.Version, b.Version = 0, 0
	if !reflect.DeepEqual(a, b) {
		return fmt.Sprintf("%+v au lieu de %+v", b, a)
	}
	return ""
}
