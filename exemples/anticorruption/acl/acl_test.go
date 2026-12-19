package acl

import (
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/contrats"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/historique"
)

func enreg() historique.Enreg {
	return historique.Enreg{NumPol: "H-1042", CdProd: "MRH", CdEtat: "01", DtEff: "20230301",
		DtEch: "0301", MtPrime: "000041200", CdFrac: "A", LstGar: "INC,DDE", AdrRisque: "12 rue des Lilas"}
}

func TestTraduitUnContratEnVigueur(t *testing.T) {
	c, err := Traduire(enreg())
	if err != nil {
		t.Fatal(err)
	}
	if c.Etat != contrats.EnVigueur || c.PrimeAnnuelle != 41200 || c.Echeance != time.March ||
		len(c.Garanties) != 2 || c.Garanties[1] != contrats.DegatDesEaux {
		t.Errorf("traduction inattendue : %+v", c)
	}
}

func TestRefuseCeQuElleNeSaitPasTraduire(t *testing.T) {
	cas := []struct {
		nom    string
		change func(*historique.Enreg)
		erreur string
	}{
		{"état inconnu", func(e *historique.Enreg) { e.CdEtat = "05" }, `état inconnu "05"`},
		{"garantie inconnue", func(e *historique.Enreg) { e.LstGar = "INC,PJ" }, `garantie inconnue "PJ"`},
		{"date impossible", func(e *historique.Enreg) { e.DtEff = "20240230" }, "date d'effet"},
		{"résilié sans date", func(e *historique.Enreg) { e.CdEtat = "09" }, "résilié sans date"},
		{"prime nulle", func(e *historique.Enreg) { e.MtPrime = "000000000" }, "prime annuelle nulle"},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			e := enreg()
			c.change(&e)
			_, err := Traduire(e)
			if err == nil || !strings.Contains(err.Error(), c.erreur) {
				t.Errorf("erreur %v, attendu %q", err, c.erreur)
			}
		})
	}
}
