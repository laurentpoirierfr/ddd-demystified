package valeur

import (
	"errors"
	"fmt"
	"time"
)

// ErrPeriodeInvalide signale une période qui finit avant de commencer.
var ErrPeriodeInvalide = errors.New("période invalide")

// Periode est une période de garantie : elle commence le jour Debut à
// 0 h, et finit le jour Fin à 0 h, exclu. Une fin nulle veut dire « en
// cours ».
type Periode struct {
	debut, fin time.Time
}

func jour(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// NouvellePeriode construit une période ouverte, qui court depuis debut.
func NouvellePeriode(debut time.Time) Periode {
	return Periode{debut: jour(debut)}
}

// PeriodeDu construit une période close, du jour debut inclus au jour fin
// exclu.
func PeriodeDu(debut, fin time.Time) (Periode, error) {
	p := Periode{jour(debut), jour(fin)}
	if !p.fin.After(p.debut) {
		return Periode{}, fmt.Errorf("%w : du %s au %s", ErrPeriodeInvalide,
			p.debut.Format(time.DateOnly), p.fin.Format(time.DateOnly))
	}
	return p, nil
}

// Close renvoie la même période, terminée le jour fin ; p n'est pas
// modifiée.
func (p Periode) Close(fin time.Time) (Periode, error) {
	return PeriodeDu(p.debut, fin)
}

// Contient dit si l'instant t tombe dans la période.
func (p Periode) Contient(t time.Time) bool {
	return !t.Before(p.debut) && (p.fin.IsZero() || t.Before(p.fin))
}

// Debut renvoie le premier jour.
func (p Periode) Debut() time.Time { return p.debut }

// Fin renvoie le jour de fin, exclu, et faux si la période est ouverte.
func (p Periode) Fin() (time.Time, bool) { return p.fin, !p.fin.IsZero() }

// String écrit « du 2026-01-01 au 2026-02-28 » ou « depuis le 2026-01-01 ».
func (p Periode) String() string {
	if p.fin.IsZero() {
		return "depuis le " + p.debut.Format(time.DateOnly)
	}
	return fmt.Sprintf("du %s au %s", p.debut.Format(time.DateOnly), p.fin.Format(time.DateOnly))
}
