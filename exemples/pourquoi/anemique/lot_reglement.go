package anemique

import "errors"

// ReglementLotNocturne est le calcul du lot qui prépare les virements chaque
// nuit, écrit par l'équipe des traitements : il plafonne, puis retire la
// franchise.
func ReglementLotNocturne(c Contrat, s Sinistre) (float64, error) {
	if s.Survenance.Before(c.DateEffet) {
		return 0, errors.New("sinistre antérieur au contrat")
	}
	if !c.DateFin.IsZero() && s.Survenance.After(c.DateFin) {
		return 0, errors.New("sinistre postérieur à la fin du contrat")
	}
	montant := s.Dommages
	if montant > c.PlafondDegatsEaux {
		montant = c.PlafondDegatsEaux
	}
	return montant - c.Franchise, nil
}
