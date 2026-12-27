package etrangleur

import (
	"errors"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/acl"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/ancien"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/nouveau"
	"os"
	"testing"
)

func h1042() historique.Enreg {
	return historique.Enreg{NumPol: "H-1042", CdProd: "MRH", CdEtat: "01", DtEff: "20230301",
		DtEch: "0301", MtPrime: "000041200", CdFrac: "A", LstGar: "INC,DDE", AdrRisque: "12 rue des Lilas"}
}

func aiguillage(es ...historique.Enreg) (*Aiguillage, *ancien.Systeme) {
	a := ancien.Nouveau(es)
	return NouvelAiguillage(a, nouveau.Nouveau()), a
}

func TestUnContratReprisEstServiParLeNouveauContexte(t *testing.T) {
	g, _ := aiguillage(h1042())
	avant, p, err := g.Lire("H-1042")
	if err != nil || p != Ancien {
		t.Fatalf("avant la reprise : %v, %v", p, err)
	}
	if err := g.Reprendre("H-1042"); err != nil {
		t.Fatal(err)
	}
	apres, p, err := g.Lire("H-1042")
	if err != nil || p != Nouveau || apres.PrimeAnnuelle != avant.PrimeAnnuelle {
		t.Errorf("après la reprise : %v, %v, %+v", p, err, apres)
	}
}

func TestUnAvenantReprisEstReecritDansLAncienSysteme(t *testing.T) {
	g, a := aiguillage(h1042())
	if err := g.Reprendre("H-1042"); err != nil {
		t.Fatal(err)
	}
	if err := g.ChangerPrime("H-1042", 43000); err != nil {
		t.Fatal(err)
	}
	if e, _ := a.Lire("H-1042"); e.MtPrime != "000043000" {
		t.Errorf("ancien système : MT_PRIME=%s", e.MtPrime)
	}
}

func TestLeRetourArriereGardeLAvenant(t *testing.T) {
	g, _ := aiguillage(h1042())
	_ = g.Reprendre("H-1042")
	_ = g.ChangerPrime("H-1042", 43000)
	if err := g.Rendre("H-1042"); err != nil {
		t.Fatal(err)
	}
	c, p, _ := g.Lire("H-1042")
	if p != Ancien || c.PrimeAnnuelle != 43000 {
		t.Errorf("après le retour : %v, %d", p, c.PrimeAnnuelle)
	}
}

func TestPasDeRetourArriereAvantLaSynchronisation(t *testing.T) {
	g, a := aiguillage(h1042())
	_ = g.Reprendre("H-1042")
	a.Panne = func() bool { return true }
	if err := g.ChangerPrime("H-1042", 43000); err != nil {
		t.Fatal(err)
	}
	if err := g.Rendre("H-1042"); !errors.Is(err, ErrEnAttente) {
		t.Errorf("rendu malgré la file : %v", err)
	}
	a.Panne = nil
	if g.Synchroniser() != 0 || g.Rendre("H-1042") != nil {
		t.Error("toujours pas rendu après la synchronisation")
	}
}

func TestUnAllerRetourInexactEmpecheLaReprise(t *testing.T) {
	e := h1042()
	e.DtEch = "0315" // l'échéance ne tombe pas le jour de l'effet
	g, _ := aiguillage(e)
	if err := g.Reprendre("H-1042"); !errors.Is(err, ErrAllerRetour) {
		t.Fatalf("repris malgré l'écart : %v", err)
	}
	if g.Proprietaire("H-1042") != Ancien {
		t.Error("le contrat a changé de propriétaire")
	}
}

func TestLeProprietaireUniqueNeDivergeJamais(t *testing.T) {
	b := Simuler(ProprietaireUnique, 1, 200, 2000, 0.05)
	if b.Ecarts != 0 || b.Partiels != 0 {
		t.Errorf("propriétaire unique : %+v", b)
	}
	d := Simuler(DoubleEcriture, 1, 200, 2000, 0.05)
	if d.Ecarts == 0 {
		t.Errorf("double écriture sans écart : %+v", d)
	}
}

// Chaque contrat traduit de l'export se retraduit à l'identique : la
// synchronisation retour du chapitre III.6 n'abîme pas l'ancien système.
func TestAllerRetour(t *testing.T) {
	f, err := os.Open("../historique/export.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	es, err := historique.Lire(f)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range es {
		c, err := acl.Traduire(e)
		if err != nil {
			continue
		}
		n++
		if r := acl.VersHistorique(c); r != e {
			t.Errorf("%s : %+v relu %+v", e.NumPol, e, r)
		}
	}
	if n == 0 {
		t.Fatal("aucun contrat traduit")
	}
}
