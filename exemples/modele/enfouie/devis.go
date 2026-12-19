// Package enfouie montre une règle de tarification enfouie dans un
// gestionnaire HTTP : pour la tester, il faut un serveur, une base, et un
// formulaire. À ne pas faire.
package enfouie

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
)

// Devis calcule une prime au fil de la requête.
func Devis(base *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		surface, _ := strconv.Atoi(r.FormValue("surface"))
		var coef float64
		if err := base.QueryRow("SELECT coef FROM zone WHERE cp = $1", r.FormValue("cp")).Scan(&coef); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		prime := 2.10 * float64(surface) * coef
		if r.FormValue("type") == "appartement" {
			prime = 1.60 * float64(surface) * coef
		}
		var n int
		_ = base.QueryRow("SELECT count(*) FROM sinistre WHERE client = $1 AND date > now() - interval '3 years'",
			r.FormValue("client")).Scan(&n)
		prime *= 1 + 0.15*float64(n)
		if r.FormValue("vol") == "on" {
			prime += 45
		}
		if prime < 120 {
			prime = 120
		}
		_ = json.NewEncoder(w).Encode(map[string]float64{"prime": prime})
	}
}
