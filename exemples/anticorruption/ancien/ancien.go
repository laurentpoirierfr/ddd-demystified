// Package ancien simule l'ancien système de gestion : il garde ses
// enregistrements dans son propre format, et une écriture peut y échouer
// (une panne, un verrou, un délai dépassé).
package ancien

import (
	"errors"
	"sort"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
)

// ErrPanne est l'échec d'une écriture.
var ErrPanne = errors.New("ancien système : écriture en échec")

// Systeme est l'ancien système de gestion.
type Systeme struct {
	enregs map[string]historique.Enreg
	// Panne, si elle est donnée, décide de l'échec de chaque écriture.
	Panne func() bool
}

// Nouveau renvoie un ancien système chargé des enregistrements donnés.
func Nouveau(es []historique.Enreg) *Systeme {
	s := &Systeme{enregs: make(map[string]historique.Enreg, len(es))}
	for _, e := range es {
		s.enregs[e.NumPol] = e
	}
	return s
}

// Lire renvoie l'enregistrement d'un contrat.
func (s *Systeme) Lire(num string) (historique.Enreg, bool) {
	e, ok := s.enregs[num]
	return e, ok
}

// Ecrire enregistre un contrat, à moins d'une panne.
func (s *Systeme) Ecrire(e historique.Enreg) error {
	if s.Panne != nil && s.Panne() {
		return ErrPanne
	}
	s.enregs[e.NumPol] = e
	return nil
}

// Numeros renvoie les numéros des contrats, dans l'ordre.
func (s *Systeme) Numeros() []string {
	out := make([]string, 0, len(s.enregs))
	for n := range s.enregs {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
