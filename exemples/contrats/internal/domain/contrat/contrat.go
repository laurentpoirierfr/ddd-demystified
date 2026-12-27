// Package contrat est le domaine du contexte Contrats : l'agrégat Contrat,
// ses invariants et ses événements, sans aucune dépendance technique (ni
// base, ni HTTP, ni messagerie). C'est l'agrégat de la partie IV du livre,
// déplacé dans le service.
package contrat

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Numero identifie un contrat pour toute sa vie : H-1042 pour une
// habitation, A-5520 pour une automobile.
type Numero string

var formatNumero = regexp.MustCompile(`^[HA]-[0-9]{4,10}$`)

// LireNumero vérifie le format d'un numéro.
func LireNumero(s string) (Numero, error) {
	if !formatNumero.MatchString(s) {
		return "", fmt.Errorf("numéro de contrat %q invalide", s)
	}
	return Numero(s), nil
}

// Nature d'une garantie : un code stable, utilisable dans une URL.
type Nature string

// Natures de garantie.
const (
	Incendie             Nature = "incendie"
	DegatDesEaux         Nature = "degat-des-eaux"
	Vol                  Nature = "vol"
	BrisDeGlace          Nature = "bris-de-glace"
	CatastropheNaturelle Nature = "catastrophe-naturelle"
	// DommagesElectriques : les appareils abîmés par une surtension ou la
	// foudre. Ajoutée au chapitre VIII.7 ; elle étend la garantie incendie.
	DommagesElectriques Nature = "dommages-electriques"
)

// Natures connues, dans l'ordre d'affichage.
var Natures = []Nature{Incendie, DegatDesEaux, Vol, BrisDeGlace, CatastropheNaturelle, DommagesElectriques}

// Valide dit si la nature existe.
func (n Nature) Valide() bool {
	for _, x := range Natures {
		if n == x {
			return true
		}
	}
	return false
}

// Garantie est une entité locale à l'agrégat, identifiée par sa nature.
// Vetuste est la part de la valeur perdue avec l'âge des biens, en pour
// cent, retirée des dommages avant la franchise : un téléviseur de six ans
// n'est pas remboursé au prix du neuf (chapitre VIII.7). Zéro : rien n'est
// retiré.
type Garantie struct {
	Nature    Nature
	Franchise valeur.Franchise
	Plafond   valeur.Montant
	Vetuste   int64
}

// VetusteMax borne la vétusté d'une garantie, en pour cent.
const VetusteMax = 80

// Bien est le logement assuré : un objet-valeur.
type Bien struct {
	Adresse string
	Valeur  valeur.Montant
}

// Assure est le titulaire du contrat.
type Assure struct {
	Nom      string
	Courriel string
}

// Erreurs : ErrInvalide pour une demande mal formée, ErrRegle pour une règle
// du contrat qu'une demande bien formée enfreint.
var (
	ErrInvalide = errors.New("demande invalide")
	ErrRegle    = errors.New("règle du contrat")

	ErrSansGarantie      = regle("sans-garantie", "un contrat couvre au moins une garantie")
	ErrGarantieEnDouble  = regle("garantie-en-double", "garantie déjà souscrite")
	ErrGarantieAbsente   = regle("garantie-absente", "garantie absente du contrat")
	ErrCatNatObligatoire = regle("catnat-obligatoire", "la garantie catastrophe naturelle accompagne toute garantie de dommages aux biens")
	ErrPlafondSuperieur  = regle("plafond-superieur", "le plafond dépasse la valeur déclarée du bien")
	ErrContratResilie    = regle("contrat-resilie", "contrat résilié : il ne se modifie plus")
	ErrIncendieRequis    = regle("incendie-requis", "la garantie dommages électriques étend une garantie incendie")
	ErrVetusteHorsBornes = regle("vetuste-hors-bornes", "la vétusté va de 0 à 80 %")
	ErrFinAvantEffet     = regle("fin-avant-effet", "la résiliation précède la date d'effet")
	// Les règles des avenants datés (chapitre V.8).
	ErrEffetFutur        = regle("effet-futur", "un avenant prend effet au plus tard le jour de sa saisie")
	ErrEffetAvantContrat = regle("effet-avant-contrat", "un avenant ne prend pas effet avant la souscription")
	ErrDejaSuspendu      = regle("deja-suspendu", "contrat déjà suspendu")
	ErrPasSuspendu       = regle("pas-suspendu", "contrat non suspendu")
)

// ErreurRegle est une règle du contrat ; errors.Is la reconnaît comme
// ErrRegle. Son code est stable : il nomme la règle pour les programmes
// (l'API, l'écran), quand le message peut changer.
type ErreurRegle struct{ code, msg string }

func regle(code, msg string) *ErreurRegle { return &ErreurRegle{code, msg} }

// NouvelleRegle déclare une règle d'un autre paquet du domaine (le tarif,
// chapitre V.9) : l'API la traite comme une règle du contrat.
func NouvelleRegle(code, msg string) *ErreurRegle { return regle(code, msg) }

// Enfreinte : la règle e, enfreinte, avec le détail du cas.
func Enfreinte(e *ErreurRegle, detail string) error { return &refus{e, detail} }
func (e *ErreurRegle) Error() string                { return e.msg }
func (e *ErreurRegle) Code() string                 { return e.code }
func (e *ErreurRegle) Is(cible error) bool          { return cible == ErrRegle || cible == error(e) }

// refus est une règle enfreinte, avec le détail du cas : quelle garantie,
// quels montants.
type refus struct {
	regle  *ErreurRegle
	detail string
}

func (r *refus) Error() string { return r.regle.msg + " : " + r.detail }
func (r *refus) Unwrap() error { return r.regle }

func avec(e *ErreurRegle, f string, a ...any) error {
	return &refus{e, fmt.Sprintf(f, a...)}
}

// Refus explique une règle enfreinte : son code, et le message le plus
// précis disponible (la règle et son détail). ok est faux si err n'est pas
// une règle du contrat.
func Refus(err error) (code, message string, ok bool) {
	var r *refus
	if errors.As(err, &r) {
		return r.regle.code, r.Error(), true
	}
	var e *ErreurRegle
	if errors.As(err, &e) {
		return e.code, e.msg, true
	}
	return "", "", false
}

// ErreurChamp décrit un champ invalide.
type ErreurChamp struct {
	Champ   string // « assure.courriel », « garanties[1].plafond »
	Message string
}

// ErreurValidation regroupe les erreurs d'une demande : l'appelant les
// corrige en une fois.
type ErreurValidation struct{ Champs []ErreurChamp }

func (e *ErreurValidation) Error() string {
	parts := make([]string, len(e.Champs))
	for i, c := range e.Champs {
		parts[i] = c.Champ + " : " + c.Message
	}
	return "demande invalide : " + strings.Join(parts, " ; ")
}

// Is fait de toute ErreurValidation une ErrInvalide.
func (e *ErreurValidation) Is(cible error) bool { return cible == ErrInvalide }

// Contrat est la racine de l'agrégat. Ses champs sont privés : seules ses
// méthodes le modifient, et chacune garde les invariants.
type Contrat struct {
	numero     Numero
	assure     Assure
	bien       Bien
	periode    valeur.Periode
	garanties  []Garantie // celles d'aujourd'hui, selon ce qu'on sait
	suspendu   bool
	historique []Version // bitemporel (chapitre V.8)
	resilie    bool
	version    int // version lue en base ; 0 avant le premier enregistrement
	souscritLe time.Time
	modifieLe  time.Time
	evenements []Evenement
}

// Souscrire ouvre un contrat, ou refuse s'il est mal formé ou enfreint une
// règle.
func Souscrire(n Numero, a Assure, b Bien, effet time.Time, garanties []Garantie, maintenant time.Time) (*Contrat, error) {
	a.Nom, a.Courriel, b.Adresse = strings.TrimSpace(a.Nom), strings.TrimSpace(a.Courriel), strings.TrimSpace(b.Adresse)
	var champs []ErreurChamp
	if _, err := LireNumero(string(n)); err != nil {
		champs = append(champs, ErreurChamp{"numero", "format H-1234 ou A-1234"})
	}
	if a.Nom == "" || len(a.Nom) > 200 {
		champs = append(champs, ErreurChamp{"assure.nom", "de 1 à 200 caractères"})
	}
	if adr, err := mail.ParseAddress(a.Courriel); err != nil || adr.Address != a.Courriel {
		champs = append(champs, ErreurChamp{"assure.courriel", "adresse de courriel invalide"})
	}
	if b.Adresse == "" || len(b.Adresse) > 300 {
		champs = append(champs, ErreurChamp{"bien.adresse", "de 1 à 300 caractères"})
	}
	for i, g := range garanties {
		if !g.Nature.Valide() {
			champs = append(champs, ErreurChamp{fmt.Sprintf("garanties[%d].nature", i), "nature inconnue"})
		}
	}
	if len(champs) > 0 {
		return nil, &ErreurValidation{champs}
	}
	maintenant = maintenant.UTC()
	c := &Contrat{numero: n, assure: a, bien: b, periode: valeur.NouvellePeriode(effet),
		garanties: append([]Garantie(nil), garanties...), souscritLe: maintenant, modifieLe: maintenant}
	c.historique = []Version{{Du: c.periode.Debut(), Garanties: slices.Clone(c.garanties), SaisieLe: maintenant}}
	if err := c.verifier(); err != nil {
		return nil, fmt.Errorf("contrat %s : %w", n, err)
	}
	c.evenements = []Evenement{ContratSouscrit{Contrat: n, Assure: a, Bien: b, Effet: c.periode.Debut(),
		Garanties: c.Garanties(), Le: maintenant}}
	return c, nil
}

// verifier contrôle tous les invariants de l'agrégat.
func (c *Contrat) verifier() error { return verifierGaranties(c.garanties, c.bien) }

// verifierGaranties contrôle les invariants d'un ensemble de garanties :
// celles d'aujourd'hui, ou celles d'une version qu'un avenant rétroactif
// réécrit. Le bien n'a pas d'historique : c'est sa valeur d'aujourd'hui qui
// borne les plafonds de toutes les versions.
func verifierGaranties(garanties []Garantie, b Bien) error {
	if len(garanties) == 0 {
		return ErrSansGarantie
	}
	vues := map[Nature]bool{}
	for _, g := range garanties {
		if vues[g.Nature] {
			return avec(ErrGarantieEnDouble, "%s", g.Nature)
		}
		vues[g.Nature] = true
		if g.Plafond.EnCentimes() > b.Valeur.EnCentimes() {
			return avec(ErrPlafondSuperieur, "%s, %s pour un bien de %s", g.Nature, g.Plafond, b.Valeur)
		}
		if g.Vetuste < 0 || g.Vetuste > VetusteMax {
			return avec(ErrVetusteHorsBornes, "%s, %d %%", g.Nature, g.Vetuste)
		}
	}
	if vues[DommagesElectriques] && !vues[Incendie] {
		return ErrIncendieRequis
	}
	dommages := vues[Incendie] || vues[DegatDesEaux] || vues[Vol] || vues[BrisDeGlace] || vues[DommagesElectriques]
	if dommages && !vues[CatastropheNaturelle] {
		return ErrCatNatObligatoire
	}
	return nil
}

// modifier applique un changement à une copie, vérifie les invariants, et
// ne garde le changement, avec son événement, que s'ils tiennent.
func (c *Contrat) modifier(maintenant time.Time, f func(*Contrat) (Evenement, error)) error {
	if c.resilie {
		return fmt.Errorf("contrat %s : %w", c.numero, ErrContratResilie)
	}
	copie := *c
	copie.garanties = append([]Garantie(nil), c.garanties...)
	copie.historique = cloner(c.historique)
	copie.modifieLe = maintenant.UTC()
	e, err := f(&copie)
	if err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	if err := copie.verifier(); err != nil {
		return fmt.Errorf("contrat %s : %w", c.numero, err)
	}
	*c = copie
	c.evenements = append(c.evenements, e)
	return nil
}

// AjouterGarantie souscrit une garantie de plus, à compter du jour de la
// saisie. Amender fait de même à une autre date d'effet.
func (c *Contrat) AjouterGarantie(g Garantie, maintenant time.Time) error {
	if !g.Nature.Valide() {
		return &ErreurValidation{[]ErreurChamp{{"nature", "nature inconnue"}}}
	}
	return c.Amender(maintenant, Ajout(g), maintenant)
}

// RetirerGarantie retire une garantie, à compter du jour de la saisie.
func (c *Contrat) RetirerGarantie(n Nature, maintenant time.Time) error {
	return c.Amender(maintenant, Retrait(n), maintenant)
}

// ModifierPlafond change le plafond d'une garantie, à compter du jour de la
// saisie.
func (c *Contrat) ModifierPlafond(n Nature, plafond valeur.Montant, maintenant time.Time) error {
	return c.Amender(maintenant, PorterPlafond(n, plafond), maintenant)
}

// ChangerBien enregistre un déménagement, ou une nouvelle valeur du bien.
func (c *Contrat) ChangerBien(b Bien, maintenant time.Time) error {
	b.Adresse = strings.TrimSpace(b.Adresse)
	if b.Adresse == "" || len(b.Adresse) > 300 {
		return &ErreurValidation{[]ErreurChamp{{"adresse", "de 1 à 300 caractères"}}}
	}
	return c.modifier(maintenant, func(x *Contrat) (Evenement, error) {
		ancien := x.bien
		x.bien = b
		return BienChange{Contrat: x.numero, Ancien: ancien, Nouveau: b, Le: x.modifieLe}, nil
	})
}

// Resilier met fin au contrat le jour fin.
func (c *Contrat) Resilier(fin time.Time, motif string, maintenant time.Time) error {
	return c.modifier(maintenant, func(x *Contrat) (Evenement, error) {
		p, err := x.periode.Close(fin)
		if err != nil {
			return nil, ErrFinAvantEffet
		}
		x.periode, x.resilie = p, true
		return ContratResilie{Contrat: x.numero, Fin: fin.UTC(), Motif: strings.TrimSpace(motif), Le: x.modifieLe}, nil
	})
}

// RetirerEvenements renvoie les événements survenus depuis la lecture, et
// les oublie : le cas d'usage les écrit dans la boîte d'envoi, une fois.
func (c *Contrat) RetirerEvenements() []Evenement {
	e := c.evenements
	c.evenements = nil
	return e
}

// Accesseurs : des copies, jamais l'état interne.
func (c *Contrat) Numero() Numero          { return c.numero }
func (c *Contrat) Assure() Assure          { return c.assure }
func (c *Contrat) Bien() Bien              { return c.bien }
func (c *Contrat) Periode() valeur.Periode { return c.periode }
func (c *Contrat) Resilie() bool           { return c.resilie }
func (c *Contrat) Version() int            { return c.version }
func (c *Contrat) SouscritLe() time.Time   { return c.souscritLe }
func (c *Contrat) ModifieLe() time.Time    { return c.modifieLe }
func (c *Contrat) Garanties() []Garantie   { return append([]Garantie(nil), c.garanties...) }

// Etat est la photographie d'un contrat, pour la persistance.
type Etat struct {
	Numero     Numero
	Assure     Assure
	Bien       Bien
	Periode    valeur.Periode
	Garanties  []Garantie
	Suspendu   bool
	Historique []Version
	Resilie    bool
	Version    int
	SouscritLe time.Time
	ModifieLe  time.Time
}

// Etat renvoie la photographie du contrat.
func (c *Contrat) Etat() Etat {
	return Etat{c.numero, c.assure, c.bien, c.periode, c.Garanties(), c.suspendu, cloner(c.historique),
		c.resilie, c.version, c.souscritLe, c.modifieLe}
}

// Reconstituer refait un contrat lu en base, et vérifie ses invariants.
func Reconstituer(e Etat) (*Contrat, error) {
	c := &Contrat{numero: e.Numero, assure: e.Assure, bien: e.Bien, periode: e.Periode,
		garanties: append([]Garantie(nil), e.Garanties...), suspendu: e.Suspendu, historique: cloner(e.Historique),
		resilie: e.Resilie, version: e.Version, souscritLe: e.SouscritLe, modifieLe: e.ModifieLe}
	if len(c.historique) == 0 {
		// Un contrat enregistré avant l'historique : une seule version, ses
		// garanties d'aujourd'hui depuis l'effet.
		c.historique = []Version{{Du: c.periode.Debut(), Garanties: slices.Clone(c.garanties), Suspendu: c.suspendu, SaisieLe: c.souscritLe}}
	}
	// Suspendu se lit dans la version courante sans fin : un avenant prend
	// effet au plus tard le jour de sa saisie, il n'y a pas de version à
	// venir.
	for _, v := range c.historique {
		if v.Courante() && v.Au.IsZero() {
			c.suspendu = v.Suspendu
		}
	}
	if err := c.verifier(); err != nil {
		return nil, fmt.Errorf("contrat %s en base : %w", e.Numero, err)
	}
	return c, nil
}
