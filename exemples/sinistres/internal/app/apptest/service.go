package apptest

// Les scénarios du service des sinistres, en given-when-then, joués sur une
// unité de travail donnée : la même suite passe sur l'adaptateur en mémoire
// et sur PostgreSQL. Le domaine a ses propres scénarios (V.7.1) ; ceux-ci
// portent sur ce que le service ajoute : les transactions, la numérotation,
// la boîte de réception, l'échéancier, la politique de résiliation.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/couverture"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/valeur"
)

// monde est l'état d'un scénario de service.
type monde struct {
	ctx         context.Context
	maintenant  time.Time
	couvertures *app.CouvertureService
	sinistres   *app.SinistreService
	dernier     *sinistre.Sinistre // le dossier de la dernière déclaration réussie
	err         error
	applique    bool     // la dernière réponse a-t-elle fait avancer le dossier ?
	traitees    int      // échéances traitées par le dernier passage de l'échéancier
	rejouee     bool     // la dernière déclaration avait-elle déjà été traitée sous sa clé ?
	simultanes  []string // les numéros rendus aux déclarations simultanées
}

type etape struct {
	phrase string
	faire  func(m *monde) error
}

type constat struct {
	phrase string
	ecart  func(m *monde) string
}

type scenarioService struct {
	nom   string
	given []etape
	when  etape
	then  []constat
}

var survenu = time.Date(2026, 3, 14, 0, 0, 0, 0, time.UTC)

func contratOuvert() etape {
	return etape{"le contrat H-1042 est souscrit (dégât des eaux : franchise 300 €, plafond 2 000 €)", func(m *monde) error {
		_, err := m.couvertures.Handle(m.ctx, "souscription-H-1042", Ouvert("H-1042"))
		return err
	}}
}

func declarationSur(contrat string, le time.Time) etape {
	return etape{fmt.Sprintf("l'assuré déclare un dégât des eaux du %s sur %s", le.Format("02/01"), contrat), func(m *monde) error {
		s, err := m.sinistres.Declarer(m.ctx, app.NouvelleDeclaration{Contrat: contrat, Nature: "degat-des-eaux",
			Survenu: le, IBAN: "FR76 3000 6000 0112 3456 7890 189"})
		if err == nil {
			m.dernier = s
		}
		return err
	}}
}

func declaration() etape { return declarationSur("H-1042", survenu) }

// declarationCle : la déclaration du formulaire, envoyée sous une clé
// d'idempotence.
func declarationCle(cle string, le time.Time) etape {
	return etape{fmt.Sprintf("l'assuré envoie sous la clé %s un dégât des eaux du %s", cle, le.Format("02/01")), func(m *monde) error {
		s, rejouee, err := m.sinistres.DeclarerUneFois(m.ctx, cle, app.NouvelleDeclaration{Contrat: "H-1042",
			Nature: "degat-des-eaux", Survenu: le, IBAN: "FR76 3000 6000 0112 3456 7890 189"})
		if err == nil {
			m.dernier, m.rejouee = s, rejouee
		}
		return err
	}}
}

// declarationsSimultanees : deux envois de la même déclaration, sous la même
// clé, au même moment (un double clic, un nouvel essai trop rapide).
func declarationsSimultanees(cle string) etape {
	return etape{fmt.Sprintf("deux envois simultanés de la même déclaration, sous la clé %s", cle), func(m *monde) error {
		type resultat struct {
			numero string
			err    error
		}
		ch := make(chan resultat, 2)
		for range 2 {
			go func() {
				s, _, err := m.sinistres.DeclarerUneFois(m.ctx, cle, app.NouvelleDeclaration{Contrat: "H-1042",
					Nature: "degat-des-eaux", Survenu: survenu, IBAN: "FR76 3000 6000 0112 3456 7890 189"})
				if err != nil {
					ch <- resultat{err: err}
					return
				}
				ch <- resultat{numero: s.Numero()}
			}()
		}
		for range 2 {
			r := <-ch
			if r.err != nil {
				return r.err
			}
			m.simultanes = append(m.simultanes, r.numero)
		}
		return nil
	}}
}

// declarationRefusee : une déclaration datée du futur, refusée par le
// domaine après que le service a réservé un numéro.
func declarationRefusee() etape {
	return etape{"une déclaration datée du futur est refusée", func(m *monde) error {
		e := declarationSur("H-1042", m.maintenant.Add(48*time.Hour))
		if err := e.faire(m); !errors.Is(err, sinistre.ErrDeclaration) {
			return fmt.Errorf("refus attendu, obtenu %w", err)
		}
		return nil
	}}
}

func expertiseDe(euros int64) etape {
	return etape{fmt.Sprintf("l'expert chiffre les dommages de %s à %s", "S-000001", valeur.Euros(euros)), func(m *monde) error {
		_, err := m.sinistres.Expertiser(m.ctx, "S-000001", valeur.Euros(euros))
		return err
	}}
}

func message(id string) etape {
	return etape{fmt.Sprintf("le message %s confirme le virement S-000001/R1", id), func(m *monde) error {
		var err error
		m.applique, err = m.sinistres.HandleReponse(m.ctx, id, sinistre.ReglementEffectue{DemandeID: "S-000001/R1", Le: m.maintenant})
		return err
	}}
}

func joursPasses(n int) etape {
	return etape{fmt.Sprintf("%d jours passent", n), func(m *monde) error {
		m.maintenant = m.maintenant.Add(time.Duration(n) * 24 * time.Hour)
		return nil
	}}
}

func echeancier() etape {
	return etape{"l'échéancier passe", func(m *monde) error {
		var err error
		m.traitees, err = m.sinistres.Echoir(m.ctx)
		return err
	}}
}

func resiliationAu(jour, mois int) etape {
	fin := time.Date(2026, time.Month(mois), jour, 0, 0, 0, 0, time.UTC)
	return etape{fmt.Sprintf("Contrats annonce la résiliation de H-1042 au %s", fin.Format("02/01")), func(m *monde) error {
		_, err := m.couvertures.Handle(m.ctx, "resiliation-H-1042", couverture.ContratClos{Numero: "H-1042", Fin: fin, Le: m.maintenant})
		return err
	}}
}

func refuseAvec(err error) constat {
	return constat{fmt.Sprintf("la demande est refusée (%v)", err), func(m *monde) string {
		if !errors.Is(m.err, err) {
			return fmt.Sprint(m.err)
		}
		return ""
	}}
}

func numero(n string) constat {
	return constat{fmt.Sprintf("le dossier reçoit le numéro %s", n), func(m *monde) string {
		if m.dernier == nil || m.dernier.Numero() != n {
			if m.dernier == nil {
				return "aucun dossier"
			}
			return m.dernier.Numero()
		}
		return ""
	}}
}

func etatDe(n string, e sinistre.Etat) constat {
	return constat{fmt.Sprintf("%s est %s", n, e), func(m *monde) string {
		s, err := m.sinistres.Lire(m.ctx, n)
		if err != nil {
			return err.Error()
		}
		if s.Etat() != e {
			return string(s.Etat())
		}
		return ""
	}}
}

func reponseAppliquee(oui bool) constat {
	phrase := "la réponse fait avancer le dossier"
	if !oui {
		phrase = "la réponse est ignorée"
	}
	return constat{phrase, func(m *monde) string {
		if m.applique != oui {
			return fmt.Sprintf("appliquée : %v", m.applique)
		}
		return ""
	}}
}

func echeancesTraitees(n int) constat {
	return constat{fmt.Sprintf("%d échéance(s) traitée(s)", n), func(m *monde) string {
		if m.traitees != n {
			return fmt.Sprint(m.traitees)
		}
		return ""
	}}
}

func escaladeDe(n string) constat {
	return constat{fmt.Sprintf("%s est confié à un gestionnaire senior", n), func(m *monde) string {
		s, err := m.sinistres.Lire(m.ctx, n)
		if err != nil {
			return err.Error()
		}
		if !s.Escalade() {
			return "pas d'escalade"
		}
		return ""
	}}
}

func rejouee(oui bool) constat {
	phrase := "la déclaration est traitée pour la première fois"
	if oui {
		phrase = "la déclaration est reconnue comme déjà traitée"
	}
	return constat{phrase, func(m *monde) string {
		if m.rejouee != oui {
			return fmt.Sprintf("rejouée : %v", m.rejouee)
		}
		return ""
	}}
}

func dossiersDuContrat(n int) constat {
	return constat{fmt.Sprintf("H-1042 a %d dossier(s)", n), func(m *monde) string {
		ss, err := m.sinistres.DuContrat(m.ctx, "H-1042")
		if err != nil {
			return err.Error()
		}
		if len(ss) != n {
			return fmt.Sprint(len(ss))
		}
		return ""
	}}
}

func memeDossier() constat {
	return constat{"les deux envois reçoivent le même dossier", func(m *monde) string {
		if len(m.simultanes) != 2 || m.simultanes[0] != m.simultanes[1] {
			return fmt.Sprint(m.simultanes)
		}
		return ""
	}}
}

var scenariosService = []scenarioService{
	{nom: "un contrat inconnu : la déclaration est refusée",
		when: declarationSur("H-9999", survenu),
		then: []constat{refuseAvec(app.ErrIntrouvable)}},
	{nom: "une déclaration couverte ouvre un dossier en expertise",
		given: []etape{contratOuvert()},
		when:  declaration(),
		then:  []constat{numero("S-000001"), etatDe("S-000001", sinistre.EnExpertise)}},
	{nom: "un numéro réservé par une déclaration refusée n'est pas réattribué",
		given: []etape{contratOuvert(), declarationRefusee()},
		when:  declaration(),
		then:  []constat{numero("S-000002")}},
	{nom: "un message livré deux fois n'est appliqué qu'une fois",
		given: []etape{contratOuvert(), declaration(), expertiseDe(1000), message("m-1")},
		when:  message("m-1"),
		then:  []constat{reponseAppliquee(false), etatDe("S-000001", sinistre.Regle)}},
	{nom: "l'échéancier relance puis escalade un dossier sans rapport",
		given: []etape{contratOuvert(), declaration(), joursPasses(25)},
		when:  echeancier(),
		then:  []constat{echeancesTraitees(2), escaladeDe("S-000001")}},
	{nom: "un second passage de l'échéancier ne traite rien deux fois",
		given: []etape{contratOuvert(), declaration(), joursPasses(25), echeancier()},
		when:  echeancier(),
		then:  []constat{echeancesTraitees(0)}},
	{nom: "une résiliation rétroactive revoit tous les dossiers du contrat",
		given: []etape{contratOuvert(), declaration(), expertiseDe(1000), declaration()},
		when:  resiliationAu(1, 3),
		then:  []constat{etatDe("S-000001", sinistre.AnnulationDemandee), etatDe("S-000002", sinistre.Refuse)}},
	{nom: "une déclaration rejouée sous la même clé rend le même dossier",
		given: []etape{contratOuvert(), declarationCle("k-0001-abcd", survenu)},
		when:  declarationCle("k-0001-abcd", survenu),
		then:  []constat{numero("S-000001"), rejouee(true), dossiersDuContrat(1)}},
	{nom: "la même clé pour une autre déclaration est refusée",
		given: []etape{contratOuvert(), declarationCle("k-0001-abcd", survenu)},
		when:  declarationCle("k-0001-abcd", survenu.AddDate(0, 0, 1)),
		then:  []constat{refuseAvec(app.ErrCleReutilisee), dossiersDuContrat(1)}},
	{nom: "deux envois simultanés sous la même clé n'ouvrent qu'un dossier",
		given: []etape{contratOuvert()},
		when:  declarationsSimultanees("k-0002-abcd"),
		then:  []constat{memeDossier(), dossiersDuContrat(1)}},
}

// Service joue les scénarios du service sur des unités de travail neuves.
func Service(t *testing.T, newUoW NewUnitOfWork) {
	for _, sc := range scenariosService {
		t.Run(sc.nom, func(t *testing.T) {
			m := &monde{ctx: context.Background(), maintenant: time.Date(2026, 3, 16, 9, 0, 0, 0, time.UTC)}
			uow := newUoW(t)
			m.sinistres = app.NewSinistreService(uow, func() time.Time { return m.maintenant })
			m.couvertures = app.NewCouvertureService(uow, m.sinistres.PolitiqueResiliation())
			for _, e := range sc.given {
				if err := e.faire(m); err != nil {
					t.Fatalf("given %s : %v", e.phrase, err)
				}
			}
			m.err = sc.when.faire(m)
			var b strings.Builder
			ok := true
			fmt.Fprintf(&b, "\n  %s\n", sc.nom)
			for k, e := range sc.given {
				fmt.Fprintf(&b, "    %-5s %s\n", map[bool]string{true: "given", false: "and"}[k == 0], e.phrase)
			}
			fmt.Fprintf(&b, "    %-5s %s\n", "when", sc.when.phrase)
			for k, c := range sc.then {
				mot := map[bool]string{true: "then", false: "and"}[k == 0]
				if e := c.ecart(m); e != "" {
					ok = false
					fmt.Fprintf(&b, "    %-5s %s   ✗ obtenu : %s\n", mot, c.phrase, e)
					continue
				}
				fmt.Fprintf(&b, "    %-5s %s\n", mot, c.phrase)
			}
			if !ok {
				t.Error(b.String())
			}
		})
	}
}
