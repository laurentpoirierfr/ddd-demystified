package temps

import (
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

func d(m time.Month, j int) time.Time { return time.Date(2026, m, j, 0, 0, 0, 0, time.UTC) }

func historique() *Bitemporel {
	h := &Bitemporel{}
	h.Enregistrer(valeur.Euros(2000), d(1, 1), d(1, 1))
	h.Enregistrer(valeur.Euros(5000), d(3, 1), d(4, 5)) // avenant rétroactif
	h.Enregistrer(valeur.Euros(3000), d(7, 1), d(6, 1)) // avenant à effet futur
	return h
}

func TestLesQuatreQuestions(t *testing.T) {
	h := historique()
	cas := []struct {
		effet, connu time.Time
		attendu      int64
	}{
		{d(3, 10), d(3, 20), 2000}, // ce qu'on a utilisé pour régler le sinistre
		{d(3, 10), d(7, 15), 5000}, // ce qui s'appliquait vraiment
		{d(8, 1), d(5, 1), 5000},   // l'avenant de juillet n'était pas encore saisi
		{d(8, 1), d(7, 15), 3000},
		{d(2, 1), d(7, 15), 2000}, // avant l'avenant rétroactif : inchangé
	}
	for _, c := range cas {
		v, ok := h.Lire(c.effet, c.connu)
		if !ok || v != valeur.Euros(c.attendu) {
			t.Errorf("effet %s, connu le %s : %s, attendu %d €", c.effet.Format(time.DateOnly), c.connu.Format(time.DateOnly), v, c.attendu)
		}
	}
}

func TestOnNEffaceJamais(t *testing.T) {
	h := historique()
	for _, l := range h.Lignes {
		if l.SaisiLe.IsZero() {
			t.Error("ligne sans date de saisie")
		}
	}
	if len(h.Lignes) != 5 {
		t.Errorf("%d lignes, attendu 5", len(h.Lignes))
	}
}
