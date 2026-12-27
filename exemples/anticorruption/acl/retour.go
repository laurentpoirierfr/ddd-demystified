package acl

import (
	"fmt"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
)

// Les tables du retour : les mêmes, retournées. Un contrat repris par le
// contexte Contrats est réécrit dans l'ancien système tant que celui-ci
// vit (chapitre III.6) : ses éditions et la comptabilité le lisent encore,
// et un retour arrière doit y retrouver le contrat à jour.
var (
	produitsRetour = inverser(produits)
	etatsRetour    = inverser(etats)
	fracsRetour    = inverser(fracs)
	garsRetour     = inverser(gars)
	motifsRetour   = inverser(motifs)
)

func inverser[K, V comparable](m map[K]V) map[V]K {
	r := make(map[V]K, len(m))
	for k, v := range m {
		r[v] = k
	}
	return r
}

// VersHistorique traduit un contrat dans le format de l'ancien système. Le
// contrat a passé ses invariants : chaque valeur a son code.
func VersHistorique(c contrats.Contrat) historique.Enreg {
	var gs []string
	for _, g := range c.Garanties {
		gs = append(gs, garsRetour[g])
	}
	e := historique.Enreg{
		NumPol:    c.Numero,
		CdProd:    produitsRetour[c.Produit],
		CdEtat:    etatsRetour[c.Etat],
		DtEff:     c.Effet.Format("20060102"),
		DtEch:     fmt.Sprintf("%02d%02d", c.Echeance, c.Effet.Day()),
		MtPrime:   fmt.Sprintf("%09d", c.PrimeAnnuelle),
		CdFrac:    fracsRetour[c.Fractionnement],
		LstGar:    strings.Join(gs, ","),
		AdrRisque: c.Risque,
	}
	if c.Resiliation != nil {
		e.DtRes = c.Resiliation.Fin.Format("20060102")
		e.CdMotifRes = motifsRetour[c.Resiliation.Motif]
	}
	return e
}
