// Package encaissement appelle les cotisations des contrats et suit leur
// paiement (chapitre V.12) : l'échéancier d'un contrat, l'appel de chaque
// échéance, sa présentation au prélèvement SEPA, son rejet, l'impayé.
//
// C'est un sous-domaine de support (chapitre III.1) : peu de règles, mais
// celles-là ne pardonnent pas. Un prélèvement en double, ou un impayé
// oublié, se voient tout de suite.
package encaissement

import (
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Délais de la convention d'encaissement et du Code des assurances.
const (
	// DelaiRepresentation : un prélèvement rejeté faute de provision est
	// présenté de nouveau une semaine plus tard.
	DelaiRepresentation = 7 * 24 * time.Hour
	// PresentationsMax : au-delà, l'appel est impayé.
	PresentationsMax = 2
	// DelaiSuspension : trente jours après la mise en demeure, la garantie
	// est suspendue (article L113-3 du Code des assurances).
	DelaiSuspension = 30 * 24 * time.Hour
)

// Erreurs.
var (
	ErrEcheancier = errors.New("échéancier invalide")
	ErrEtat       = errors.New("geste impossible à cet état de l'appel")
)

// Mandat est l'autorisation de prélèvement que l'assuré a signée : sa
// référence unique (RUM) et le compte à débiter.
type Mandat struct {
	RUM  string
	IBAN string
}

// Echeancier dit comment un contrat paie sa prime : combien par an, en
// combien de fois, à partir de quand, sur quel mandat.
type Echeancier struct {
	Contrat       contrat.Numero
	PrimeAnnuelle valeur.Montant
	// Fois : 1 (annuel), 4 (trimestriel) ou 12 (mensuel).
	Fois   int
	Debut  time.Time
	Mandat Mandat
}

// NouvelEcheancier vérifie un échéancier.
func NouvelEcheancier(e Echeancier) (Echeancier, error) {
	switch {
	case e.Fois != 1 && e.Fois != 4 && e.Fois != 12:
		return Echeancier{}, fmt.Errorf("%w : %d échéances par an (1, 4 ou 12)", ErrEcheancier, e.Fois)
	case e.PrimeAnnuelle.EstNul():
		return Echeancier{}, fmt.Errorf("%w : prime nulle", ErrEcheancier)
	case e.Mandat.RUM == "" || e.Mandat.IBAN == "":
		return Echeancier{}, fmt.Errorf("%w : mandat de prélèvement incomplet", ErrEcheancier)
	}
	e.Debut = contrat.JourDe(e.Debut)
	return e, nil
}

// Echeance est une date à laquelle une part de la prime est due.
type Echeance struct {
	Le      time.Time
	Montant valeur.Montant
}

// Echeances rend les échéances dues jusqu'au jour inclus. La prime de
// chaque année se répartit au centime près, les premières parts portant
// les centimes qui restent : 365,00 € en douze fois font huit fois
// 30,42 €, puis quatre fois 30,41 €.
func (e Echeancier) Echeances(jusqua time.Time) []Echeance {
	parts := e.PrimeAnnuelle.Repartir(e.Fois)
	pas := 12 / e.Fois
	var out []Echeance
	for i := 0; ; i++ {
		le := moisPlus(e.Debut, i*pas)
		if le.After(jusqua) {
			return out
		}
		out = append(out, Echeance{Le: le, Montant: parts[i%e.Fois]})
	}
}

// Etat d'un appel de cotisation.
type Etat string

const (
	// APresenter : l'appel attend son prélèvement.
	APresenter Etat = "a_presenter"
	// Presente : le prélèvement est parti, on attend le relevé.
	Presente Etat = "presente"
	// Paye : le prélèvement est passé.
	Paye Etat = "paye"
	// Impaye : rejeté pour de bon ; l'assuré est mis en demeure.
	Impaye Etat = "impaye"
	// Suspendu : impayé trente jours après la mise en demeure ; la garantie
	// du contrat est suspendue.
	Suspendu Etat = "suspendu"
)

// Appel est l'appel d'une échéance : ce que l'assuré doit, et où en est
// son paiement.
type Appel struct {
	Ref           string // H-1042/2026-04
	Contrat       contrat.Numero
	Echeance      time.Time
	Montant       valeur.Montant
	Mandat        Mandat
	Etat          Etat
	Presentations int       // nombre de prélèvements présentés
	PresenterLe   time.Time // pas avant ce jour
	Motif         string    // le dernier rejet
	MiseEnDemeure time.Time
	Version       int
}

// NouvelAppel appelle une échéance de l'échéancier.
func NouvelAppel(e Echeancier, ech Echeance) *Appel {
	return &Appel{Ref: fmt.Sprintf("%s/%s", e.Contrat, ech.Le.Format("2006-01")), Contrat: e.Contrat,
		Echeance: ech.Le, Montant: ech.Montant, Mandat: e.Mandat, Etat: APresenter, PresenterLe: ech.Le}
}

// Prelevement est la demande faite au prestataire de paiement. Son
// identifiant est aussi sa clé d'idempotence : présenté deux fois, il
// n'est débité qu'une fois.
type Prelevement struct {
	ID      string // H-1042/2026-04/P1
	Appel   string
	Montant valeur.Montant
	Mandat  Mandat
	Le      time.Time
}

// Courant identifie le prélèvement en cours ; vide s'il n'y en a pas eu.
func (a *Appel) Courant() string {
	if a.Presentations == 0 {
		return ""
	}
	return fmt.Sprintf("%s/P%d", a.Ref, a.Presentations)
}

// Presenter présente l'appel au prélèvement.
func (a *Appel) Presenter(maintenant time.Time) (Prelevement, error) {
	if a.Etat != APresenter {
		return Prelevement{}, fmt.Errorf("%w : présenter l'appel %s, %s", ErrEtat, a.Ref, a.Etat)
	}
	if contrat.JourDe(maintenant).Before(a.PresenterLe) {
		return Prelevement{}, fmt.Errorf("%w : l'appel %s se présente à partir du %s", ErrEtat, a.Ref, a.PresenterLe.Format("02/01/2006"))
	}
	a.Presentations++
	a.Etat = Presente
	return Prelevement{ID: a.Courant(), Appel: a.Ref, Montant: a.Montant, Mandat: a.Mandat, Le: maintenant}, nil
}

// Motif de rejet d'un prélèvement, dans les mots de l'encaissement.
type Motif string

const (
	ProvisionInsuffisante Motif = "provision insuffisante"
	CompteClos            Motif = "compte clos"
	MandatInvalide        Motif = "mandat invalide"
	Conteste              Motif = "contesté par le débiteur"
)

// Retentable dit si un nouveau prélèvement a une chance de passer.
func (m Motif) Retentable() bool { return m == ProvisionInsuffisante }

// Resultat est ce que le relevé du prestataire dit d'un prélèvement.
type Resultat struct {
	Prelevement string
	Paye        bool
	Motif       Motif // si rejeté
}

// Constater applique le résultat d'un prélèvement. Un résultat qui ne
// porte pas sur le prélèvement en cours ne change rien : Constater renvoie
// faux.
func (a *Appel) Constater(r Resultat, maintenant time.Time) bool {
	if a.Etat != Presente || r.Prelevement != a.Courant() {
		return false
	}
	switch {
	case r.Paye:
		a.Etat = Paye
	case r.Motif.Retentable() && a.Presentations < PresentationsMax:
		a.Etat, a.Motif = APresenter, string(r.Motif)
		a.PresenterLe = contrat.JourDe(maintenant.Add(DelaiRepresentation))
	default:
		a.Etat, a.Motif = Impaye, string(r.Motif)
		a.MiseEnDemeure = contrat.JourDe(maintenant)
	}
	return true
}

// SuspendreLe est le jour où l'impayé suspend la garantie ; zéro si
// l'appel n'est pas impayé.
func (a *Appel) SuspendreLe() time.Time {
	if a.Etat != Impaye {
		return time.Time{}
	}
	return a.MiseEnDemeure.Add(DelaiSuspension)
}

// Suspendre note que la garantie du contrat est suspendue pour cet impayé.
func (a *Appel) Suspendre(maintenant time.Time) error {
	if a.Etat != Impaye || contrat.JourDe(maintenant).Before(a.SuspendreLe()) {
		return fmt.Errorf("%w : suspendre pour l'appel %s, %s", ErrEtat, a.Ref, a.Etat)
	}
	a.Etat = Suspendu
	return nil
}

// moisPlus avance de n mois, au même jour, ou au dernier jour du mois s'il
// est plus court. AddDate normalise : le 31 janvier plus un mois y est le
// 3 mars, et février n'aurait pas d'échéance.
func moisPlus(d time.Time, n int) time.Time {
	premier := time.Date(d.Year(), d.Month()+time.Month(n), 1, 0, 0, 0, 0, d.Location())
	dernier := premier.AddDate(0, 1, -1).Day()
	return premier.AddDate(0, 0, min(d.Day(), dernier)-1)
}
