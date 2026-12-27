package entrepot

import (
	"context"
	"fmt"
	"time"
)

// Ligne : la sinistralité d'une garantie, une année, dans un segment du
// portefeuille.
type Ligne struct {
	Annee      int
	Nature     string
	Segment    string  // « tous », ou une tranche de valeur du bien
	Contrats   int     // contrats exposés dans l'année
	Exposition float64 // en contrats-années
	Sinistres  int     // dossiers survenus dans l'année, refus exclus
	Frequence  float64 // sinistres par contrat-année
	CoutMoyen  int64   // indemnité moyenne des dossiers réglés, en centimes
	Masquee    bool    // moins de k contrats : chiffres retenus
}

// Tranche : la valeur du bien, généralisée. La valeur exacte désigne
// presque un bien à elle seule ; la tranche, des centaines. L'entrepôt ne
// garde que la tranche.
func Tranche(centimes int64) string {
	switch {
	case centimes < 20000000:
		return "1. moins de 200 k€"
	case centimes < 40000000:
		return "2. 200 à 400 k€"
	case centimes < 100000000:
		return "3. 400 k€ à 1 M€"
	}
	return "4. 1 M€ et plus"
}

// Sinistralite calcule, pour chaque année jusqu'à fin (exclue) et chaque
// garantie, l'exposition, la fréquence et le coût moyen ; par tranche de
// valeur si parTranche. Une case de moins de k contrats est masquée : ses
// chiffres ne sortent pas de l'entrepôt.
func (e *Entrepot) Sinistralite(ctx context.Context, fin time.Time, parTranche bool, k int) ([]Ligne, error) {
	segment := "'tous'"
	if parTranche {
		segment = "c.tranche"
	}
	rows, err := e.pool.Query(ctx, fmt.Sprintf(`
WITH annees AS (
    SELECT generate_series(extract(year FROM min(du))::int, extract(year FROM $1::date - 1)::int) AS y FROM garanties
), expo AS (
    SELECT a.y, g.nature, %[1]s AS seg, count(DISTINCT g.contrat_p) AS contrats,
           sum(least(coalesce(g.au, c.fin, $1::date), make_date(a.y + 1, 1, 1), $1::date)
               - greatest(g.du, make_date(a.y, 1, 1))) / 365.25 AS expo
    FROM garanties g JOIN contrats c USING (contrat_p) CROSS JOIN annees a
    WHERE g.du < make_date(a.y + 1, 1, 1) AND coalesce(g.au, c.fin, $1::date) > make_date(a.y, 1, 1)
    GROUP BY 1, 2, 3
), sin AS (
    SELECT extract(year FROM s.survenu)::int AS y, s.nature, %[1]s AS seg,
           count(*) FILTER (WHERE s.etat <> 'refuse') AS n,
           coalesce(avg(s.indemnite_centimes) FILTER (WHERE s.etat = 'regle'), 0)::bigint AS cout
    FROM sinistres s JOIN contrats c USING (contrat_p)
    GROUP BY 1, 2, 3
)
SELECT x.y, x.nature, x.seg, x.contrats, x.expo::float8, coalesce(s.n, 0)::int, coalesce(s.cout, 0)
FROM expo x LEFT JOIN sin s USING (y, nature, seg)
ORDER BY x.y, x.nature, x.seg`, segment), fin)
	if err != nil {
		return nil, fmt.Errorf("sinistralité : %w", err)
	}
	defer rows.Close()
	var out []Ligne
	for rows.Next() {
		var l Ligne
		if err := rows.Scan(&l.Annee, &l.Nature, &l.Segment, &l.Contrats, &l.Exposition, &l.Sinistres, &l.CoutMoyen); err != nil {
			return nil, err
		}
		if l.Exposition > 0 {
			l.Frequence = float64(l.Sinistres) / l.Exposition
		}
		if l.Contrats < k {
			l = Ligne{Annee: l.Annee, Nature: l.Nature, Segment: l.Segment, Masquee: true}
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
