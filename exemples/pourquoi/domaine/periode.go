package domaine

import (
	"errors"
	"time"
)

// ErrPeriodeInversee refuse une période qui finit avant de commencer.
var ErrPeriodeInversee = errors.New("la fin précède le début")

// Periode est une période de garantie, en jours civils, bornes comprises.
// Une fin nulle veut dire que le contrat court toujours.
type Periode struct{ debut, fin time.Time }

// NouvellePeriode construit une période ouverte, qui commence le jour debut.
func NouvellePeriode(debut time.Time) Periode {
	return Periode{debut: jour(debut)}
}

// Close renvoie la même période, terminée le jour fin.
func (p Periode) Close(fin time.Time) (Periode, error) {
	fin = jour(fin)
	if fin.Before(p.debut) {
		return Periode{}, ErrPeriodeInversee
	}
	return Periode{debut: p.debut, fin: fin}, nil
}

// Contient dit si le jour d fait partie de la période.
func (p Periode) Contient(d time.Time) bool {
	d = jour(d)
	if d.Before(p.debut) {
		return false
	}
	return p.fin.IsZero() || !d.After(p.fin)
}

func jour(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
