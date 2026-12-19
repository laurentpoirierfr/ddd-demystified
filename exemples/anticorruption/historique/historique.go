// Package historique lit l'export de l'ancien système de gestion des
// contrats. Son modèle n'est pas le nôtre : codes à deux lettres, dates en
// texte, montants en centimes complétés de zéros. Ce paquet ne le corrige
// pas : il le lit tel quel.
package historique

import (
	"encoding/csv"
	"fmt"
	"io"
)

// Enreg est une ligne de l'export, champ pour champ.
type Enreg struct {
	NumPol, CdProd, CdEtat, DtEff, DtEch, MtPrime, CdFrac, LstGar, AdrRisque, CdMotifRes, DtRes string
}

// Lire renvoie les enregistrements de l'export.
func Lire(r io.Reader) ([]Enreg, error) {
	cr := csv.NewReader(r)
	cr.Comma = ';'
	lignes, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	var out []Enreg
	for i, l := range lignes[1:] {
		if len(l) != 11 {
			return nil, fmt.Errorf("ligne %d : %d colonnes", i+2, len(l))
		}
		out = append(out, Enreg{l[0], l[1], l[2], l[3], l[4], l[5], l[6], l[7], l[8], l[9], l[10]})
	}
	return out, nil
}
