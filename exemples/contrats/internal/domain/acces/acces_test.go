package acces

import (
	"errors"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

var (
	martin   = Acteur{"s1", "martin", "martin@example.com", []Role{Assure}}
	durand   = Acteur{"s2", "durand", "durand@example.com", []Role{Assure}}
	lefebvre = Acteur{"s3", "lefebvre", "lefebvre@example.com", []Role{Gestionnaire}}
	garnier  = Acteur{"s4", "garnier", "garnier@example.com", []Role{Gestionnaire, Senior}}
)

func TestVoir(t *testing.T) {
	for _, c := range []struct {
		a      Acteur
		permis bool
	}{{Acteur{}, false}, {martin, true}, {durand, false}, {lefebvre, true}} {
		err := Voir(c.a, "martin@example.com")
		if (err == nil) != c.permis || (err != nil && !errors.Is(err, ErrInvisible)) {
			t.Errorf("%q : %v", c.a.Identifiant, err)
		}
	}
	if err := Voir(Acteur{Roles: []Role{Assure}}, ""); err == nil {
		t.Error("un courriel vide fait de l'appelant le titulaire d'un contrat sans courriel")
	}
}

// Lister : un assuré ne liste que ses contrats, quoi qu'il demande.
func TestLister(t *testing.T) {
	for _, c := range []struct {
		a               Acteur
		demande, filtre string
		permis          bool
	}{
		{lefebvre, "", "", true},
		{lefebvre, "durand@example.com", "durand@example.com", true},
		{martin, "", "martin@example.com", true},
		{martin, "durand@example.com", "martin@example.com", true},
		{Acteur{Roles: []Role{Assure}}, "", "", false},
		{Acteur{}, "", "", false},
	} {
		f, err := Lister(c.a, c.demande)
		if (err == nil) != c.permis || f != c.filtre {
			t.Errorf("%q demande %q : filtre %q, %v", c.a.Identifiant, c.demande, f, err)
		}
	}
}

// La délégation : relever un plafond au-delà demande un senior ; le
// baisser, non.
func TestDelegation(t *testing.T) {
	haut, bas := valeur.Euros(200_000), valeur.Euros(140_000)
	for _, c := range []struct {
		nom             string
		a               Acteur
		ancien, nouveau valeur.Montant
		permis          bool
	}{
		{"gestionnaire, dans sa délégation", lefebvre, bas, valeur.Euros(150_000), true},
		{"gestionnaire, au-delà", lefebvre, bas, haut, false},
		{"senior, au-delà", garnier, bas, haut, true},
		{"gestionnaire, baisse d'un plafond déjà au-delà", lefebvre, valeur.Euros(300_000), haut, true},
		{"assuré", martin, bas, valeur.Euros(145_000), false},
	} {
		err := ModifierPlafond(c.a, c.ancien, c.nouveau)
		if (err == nil) != c.permis || (err != nil && !errors.Is(err, ErrRefuse)) {
			t.Errorf("%s : %v", c.nom, err)
		}
	}
}
