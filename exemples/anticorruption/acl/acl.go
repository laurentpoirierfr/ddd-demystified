// Package acl est la couche anticorruption du contexte Contrats face au
// système historique : elle traduit un enregistrement de l'export en
// contrat, et refuse ce qu'elle ne sait pas traduire au lieu de deviner.
package acl

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
)

// Les tables de traduction : tout le savoir sur les codes historiques est
// ici, et nulle part ailleurs.
var (
	produits = map[string]contrats.Produit{"MRH": contrats.Habitation, "AUTO": contrats.Automobile}
	etats    = map[string]contrats.Etat{"01": contrats.EnVigueur, "02": contrats.Suspendu, "09": contrats.Resilie}
	fracs    = map[string]contrats.Fractionnement{"A": contrats.Annuel, "S": contrats.Semestriel, "T": contrats.Trimestriel, "M": contrats.Mensuel}
	gars     = map[string]contrats.Garantie{
		"INC": contrats.Incendie, "DDE": contrats.DegatDesEaux, "VOL": contrats.Vol,
		"BDG": contrats.BrisDeGlace, "CAT": contrats.CatastropheNaturelle, "RC": contrats.ResponsabiliteCivile,
	}
	motifs = map[string]string{"01": "à l'échéance", "02": "vente du bien", "03": "non-paiement"}
)

// Traduire convertit un enregistrement historique en contrat valide.
func Traduire(e historique.Enreg) (contrats.Contrat, error) {
	var errs []error
	ko := func(f string, a ...any) { errs = append(errs, fmt.Errorf(f, a...)) }
	c := contrats.Contrat{Numero: e.NumPol, Risque: e.AdrRisque}
	var ok bool
	if c.Produit, ok = produits[e.CdProd]; !ok {
		ko("produit inconnu %q", e.CdProd)
	}
	if c.Etat, ok = etats[e.CdEtat]; !ok {
		ko("état inconnu %q", e.CdEtat)
	}
	if c.Fractionnement, ok = fracs[e.CdFrac]; !ok {
		ko("fractionnement inconnu %q", e.CdFrac)
	}
	var err error
	if c.Effet, err = date(e.DtEff); err != nil {
		ko("date d'effet %q invalide", e.DtEff)
	}
	if m, err := strconv.Atoi(e.DtEch[:min(2, len(e.DtEch))]); err != nil || m < 1 || m > 12 {
		ko("échéance %q invalide", e.DtEch)
	} else {
		c.Echeance = time.Month(m)
	}
	if c.PrimeAnnuelle, err = strconv.ParseInt(e.MtPrime, 10, 64); err != nil {
		ko("prime %q invalide", e.MtPrime)
	}
	for _, g := range strings.Split(e.LstGar, ",") {
		if x, ok := gars[g]; ok {
			c.Garanties = append(c.Garanties, x)
		} else {
			ko("garantie inconnue %q", g)
		}
	}
	if e.DtRes != "" || e.CdMotifRes != "" {
		fin, err := date(e.DtRes)
		if err != nil {
			ko("date de résiliation %q invalide", e.DtRes)
		}
		motif, ok := motifs[e.CdMotifRes]
		if !ok {
			ko("motif de résiliation inconnu %q", e.CdMotifRes)
		}
		c.Resiliation = &contrats.Resiliation{Fin: fin, Motif: motif}
	}
	if len(errs) > 0 {
		return contrats.Contrat{}, fmt.Errorf("traduction : %w", errors.Join(errs...))
	}
	if err := c.Valider(); err != nil {
		return contrats.Contrat{}, fmt.Errorf("invariant : %w", err)
	}
	return c, nil
}

func date(s string) (time.Time, error) {
	return time.Parse("20060102", s)
}
