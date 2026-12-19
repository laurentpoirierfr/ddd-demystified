// Package primitif est la même règle, écrite avec des types primitifs :
// des int64 et des float64 pour les montants.
package primitif

// Indemnite retire la franchise des dommages, puis plafonne. Trois
// paramètres du même type : rien n'empêche de les intervertir.
func Indemnite(dommages, franchise, plafond int64) int64 {
	r := dommages - franchise
	if r > plafond {
		r = plafond
	}
	return r
}

// Echeancier divise une prime annuelle en mensualités, en euros flottants,
// arrondies au centime.
func Echeancier(prime float64, n int) []float64 {
	parts := make([]float64, n)
	for i := range parts {
		parts[i] = float64(int(prime/float64(n)*100+0.5)) / 100
	}
	return parts
}
