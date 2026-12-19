// Package valeur rassemble les objets-valeurs du contexte Sinistres : un
// montant, une période, une franchise. Chacun est valide dès sa
// construction, immuable, et comparé par sa valeur. C'est le paquet du
// chapitre IV.1, copié depuis le contexte Contrats et non importé : chaque
// contexte reste maître de ses types (chapitre III.3).
package valeur

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrMontantInvalide signale un texte qui n'est pas un montant en euros.
var ErrMontantInvalide = errors.New("montant invalide")

// Montant est une somme en euros, jamais négative, exacte au centime. Le
// champ est privé : un Montant ne se fabrique que par ses constructeurs.
type Montant struct {
	centimes int64
}

// Euros construit un montant entier en euros. Un nombre négatif est une
// erreur de programmation : la fonction panique.
func Euros(e int64) Montant {
	if e < 0 {
		panic(fmt.Sprintf("valeur.Euros(%d) : montant négatif", e))
	}
	return Montant{e * 100}
}

// Centimes construit un montant à partir d'un nombre de centimes.
func Centimes(c int64) (Montant, error) {
	if c < 0 {
		return Montant{}, fmt.Errorf("%w : %d centimes, négatif", ErrMontantInvalide, c)
	}
	return Montant{c}, nil
}

// LireMontant lit un montant écrit à la française : « 1 500,00 € »,
// « 412 », « 34,5 ».
func LireMontant(s string) (Montant, error) {
	t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "€"))
	t = strings.NewReplacer(" ", "", "\u00a0", "", "\u202f", "").Replace(t)
	ent, dec, aDec := strings.Cut(t, ",")
	if ent == "" || strings.ContainsAny(ent, "+-") || (aDec && (dec == "" || len(dec) > 2)) {
		return Montant{}, fmt.Errorf("%w : %q", ErrMontantInvalide, s)
	}
	e, err := strconv.ParseInt(ent, 10, 64)
	if err != nil {
		return Montant{}, fmt.Errorf("%w : %q", ErrMontantInvalide, s)
	}
	c := int64(0)
	if aDec {
		if len(dec) == 1 {
			dec += "0"
		}
		if c, err = strconv.ParseInt(dec, 10, 64); err != nil || strings.ContainsAny(dec, "+-") {
			return Montant{}, fmt.Errorf("%w : %q", ErrMontantInvalide, s)
		}
	}
	return Montant{e*100 + c}, nil
}

// EnCentimes renvoie le nombre de centimes, pour la persistance.
func (m Montant) EnCentimes() int64 { return m.centimes }

// EstNul dit si le montant vaut zéro.
func (m Montant) EstNul() bool { return m.centimes == 0 }

// Plus renvoie la somme ; m n'est pas modifié.
func (m Montant) Plus(n Montant) Montant { return Montant{m.centimes + n.centimes} }

// AuDela renvoie la part de m qui dépasse le seuil, ou zéro.
func (m Montant) AuDela(seuil Montant) Montant {
	return Montant{max(0, m.centimes-seuil.centimes)}
}

// AuPlus renvoie m, limité au plafond.
func (m Montant) AuPlus(plafond Montant) Montant {
	return Montant{min(m.centimes, plafond.centimes)}
}

// AuMoins renvoie m, porté au plancher.
func (m Montant) AuMoins(plancher Montant) Montant {
	return Montant{max(m.centimes, plancher.centimes)}
}

// Pourcent renvoie p % de m, arrondi au centime le plus proche (la moitié
// vers le haut).
func (m Montant) Pourcent(p int64) Montant {
	return Montant{(m.centimes*p + 50) / 100}
}

// Repartir divise m en n parts qui diffèrent d'un centime au plus, les plus
// grandes d'abord, et dont la somme vaut exactement m.
func (m Montant) Repartir(n int) []Montant {
	parts := make([]Montant, n)
	q, r := m.centimes/int64(n), m.centimes%int64(n)
	for i := range parts {
		parts[i] = Montant{q}
		if int64(i) < r {
			parts[i].centimes++
		}
	}
	return parts
}

// String écrit le montant à la française : « 1 500,00 € ».
func (m Montant) String() string {
	e := strconv.FormatInt(m.centimes/100, 10)
	var b strings.Builder
	for i, ch := range e {
		if i > 0 && (len(e)-i)%3 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(ch)
	}
	return fmt.Sprintf("%s,%02d €", b.String(), m.centimes%100)
}

// MarshalJSON écrit le montant en centimes : un entier, sans ambiguïté.
func (m Montant) MarshalJSON() ([]byte, error) {
	return []byte(strconv.FormatInt(m.centimes, 10)), nil
}
