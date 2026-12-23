package valeur

import (
	"encoding/json"
	"fmt"
)

// Franchise est la part des dommages qui reste à la charge de l'assuré.
// Elle est fixe, ou proportionnelle aux dommages avec un minimum et un
// maximum. Elle ne dépasse jamais les dommages.
type Franchise struct {
	fixe     Montant
	pourcent int64
	min, max Montant
}

// FranchiseFixe : toujours le même montant.
func FranchiseFixe(m Montant) Franchise { return Franchise{fixe: m} }

// FranchiseProportionnelle : p % des dommages, entre min et max.
func FranchiseProportionnelle(p int64, min, max Montant) (Franchise, error) {
	if p <= 0 || p > 100 {
		return Franchise{}, fmt.Errorf("franchise de %d %% : le taux doit être entre 1 et 100", p)
	}
	if max.centimes < min.centimes {
		return Franchise{}, fmt.Errorf("franchise : maximum %s sous le minimum %s", max, min)
	}
	return Franchise{pourcent: p, min: min, max: max}, nil
}

// Parametres renvoie de quoi reconstruire la franchise, pour la
// persistance : un montant fixe, ou un taux avec son minimum et son maximum.
func (f Franchise) Parametres() (fixe Montant, pourcent int64, min, max Montant) {
	return f.fixe, f.pourcent, f.min, f.max
}

// Sur renvoie la franchise appliquée à ces dommages.
func (f Franchise) Sur(dommages Montant) Montant {
	m := f.fixe
	if f.pourcent > 0 {
		m = dommages.Pourcent(f.pourcent).AuMoins(f.min).AuPlus(f.max)
	}
	return m.AuPlus(dommages)
}

// String décrit la franchise.
func (f Franchise) String() string {
	if f.pourcent == 0 {
		return "fixe " + f.fixe.String()
	}
	return fmt.Sprintf("%d %% des dommages, entre %s et %s", f.pourcent, f.min, f.max)
}

// ApresVetuste retire des dommages la vétusté des biens, p % : un appareil
// de six ans ne vaut plus le prix du neuf (chapitre VIII.7).
func ApresVetuste(dommages Montant, p int64) Montant {
	return dommages.AuDela(dommages.Pourcent(p))
}

// Indemnite applique la franchise puis le plafond : la règle des
// conditions générales, écrite avec les objets-valeurs.
func Indemnite(dommages Montant, f Franchise, plafond Montant) Montant {
	return dommages.AuDela(f.Sur(dommages)).AuPlus(plafond)
}

// MarshalJSON écrit la franchise en clair.
func (f Franchise) MarshalJSON() ([]byte, error) {
	if f.pourcent == 0 {
		return json.Marshal(map[string]any{"fixe": f.fixe})
	}
	return json.Marshal(map[string]any{"pourcent": f.pourcent, "min": f.min, "max": f.max})
}
