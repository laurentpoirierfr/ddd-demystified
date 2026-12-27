package etrangleur

import (
	"fmt"
	"math/rand/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/acl"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/ancien"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/nouveau"
)

// Strategie est la façon d'écrire un avenant pendant la cohabitation.
type Strategie string

// Stratégies comparées.
const (
	// DoubleEcriture écrit chaque avenant dans les deux systèmes, l'un
	// après l'autre.
	DoubleEcriture Strategie = "double écriture"
	// ProprietaireUnique écrit chez le propriétaire, puis réécrit dans
	// l'ancien système par une file que l'on reprend jusqu'au succès.
	ProprietaireUnique Strategie = "propriétaire unique"
)

// Bilan d'une simulation.
type Bilan struct {
	Avenants  int // avenants demandés
	Acceptes  int // confirmés à l'appelant
	Refuses   int // refusés à l'appelant (une écriture a échoué)
	Partiels  int // refusés, mais déjà écrits dans l'ancien système
	EnAttente int // à la fin des avenants, encore à réécrire dans l'ancien système
	Ecarts    int // après la dernière synchronisation, contrats différents d'un système à l'autre
}

// Simuler fait passer des avenants sur des contrats repris, avec un taux
// d'échec de chaque écriture. La graine fixe le tirage : deux exécutions
// donnent le même bilan.
func Simuler(s Strategie, graine uint64, nContrats, nAvenants int, taux float64) Bilan {
	tirage := rand.New(rand.NewPCG(graine, graine))
	es := make([]historique.Enreg, nContrats)
	for i := range es {
		es[i] = historique.Enreg{NumPol: fmt.Sprintf("H-%06d", i), CdProd: "MRH", CdEtat: "01",
			DtEff: "20230301", DtEch: "0301", MtPrime: fmt.Sprintf("%09d", 30000+i), CdFrac: "A",
			LstGar: "INC,DDE", AdrRisque: fmt.Sprintf("%d rue des Lilas 69003 LYON", i+1)}
	}
	a, n := ancien.Nouveau(es), nouveau.Nouveau()
	g := NouvelAiguillage(a, n)
	for _, e := range es {
		if err := g.Reprendre(e.NumPol); err != nil {
			panic(err)
		}
	}
	panne := func() bool { return tirage.Float64() < taux }
	a.Panne, n.Panne = panne, panne

	b := Bilan{Avenants: nAvenants}
	for range nAvenants {
		num := es[tirage.IntN(nContrats)].NumPol
		prime := int64(30000 + tirage.IntN(20000))
		var err error
		switch s {
		case DoubleEcriture:
			c, _ := n.Lire(num)
			c.PrimeAnnuelle = prime
			if err = a.Ecrire(acl.VersHistorique(c)); err == nil {
				if err = n.Ecrire(c); err != nil {
					b.Partiels++
				}
			}
		case ProprietaireUnique:
			err = g.ChangerPrime(num, prime)
		}
		if err != nil {
			b.Refuses++
		} else {
			b.Acceptes++
		}
	}
	b.EnAttente = g.EnAttente()
	// La file est reprise jusqu'à ce qu'elle soit vide : chaque passage a
	// la même chance d'échouer, aucun avenant n'est abandonné.
	for g.Synchroniser() > 0 {
		continue
	}
	b.Ecarts = g.Divergents()
	return b
}
