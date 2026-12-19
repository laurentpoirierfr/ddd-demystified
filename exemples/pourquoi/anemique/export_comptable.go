package anemique

// ProvisionExportComptable est le calcul de l'export vers la comptabilité,
// écrit par l'équipe décisionnelle : il provisionne ce que la compagnie
// devra payer. Le plafond a été oublié.
func ProvisionExportComptable(c Contrat, s Sinistre) (float64, error) {
	return s.Dommages - c.Franchise, nil
}
