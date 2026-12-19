package anemique

import "errors"

// EstimationEspaceAssure est le calcul de l'espace assuré, écrit par l'équipe
// web : il affiche à l'assuré une estimation de son indemnité.
func EstimationEspaceAssure(c Contrat, s Sinistre) (float64, error) {
	if c.Statut != "actif" {
		return 0, errors.New("contrat non actif")
	}
	indemnite := s.Dommages - c.Franchise
	if indemnite > c.PlafondDegatsEaux {
		indemnite = c.PlafondDegatsEaux
	}
	return indemnite, nil
}
