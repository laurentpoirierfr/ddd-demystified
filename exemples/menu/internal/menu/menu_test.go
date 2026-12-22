package menu

import (
	"slices"
	"testing"
)

func TestDesRoles(t *testing.T) {
	for _, c := range []struct {
		connecte bool
		roles    []string
		want     []Profil
	}{
		{false, nil, []Profil{Anonyme}},
		{false, []string{"gestionnaire"}, []Profil{Anonyme}}, // sans jeton, des rôles ne comptent pas
		{true, nil, []Profil{Authentifie}},
		{true, []string{"assure", "offline_access"}, []Profil{Authentifie, Assure}},
		{true, []string{"gestionnaire-senior", "gestionnaire"}, []Profil{Authentifie, Gestionnaire, GestionnaireSenior}},
	} {
		if got := DesRoles(c.connecte, c.roles); !slices.Equal(got, c.want) {
			t.Errorf("%v %v : %v, attendu %v", c.connecte, c.roles, got, c.want)
		}
	}
}

func TestComposer(t *testing.T) {
	entrees := []Entree{
		{Chemin: "/devis", Ordre: 40, Profils: []Profil{Anonyme}},
		{Chemin: "/", Ordre: 10, Profils: []Profil{Anonyme, Authentifie}},
		{Chemin: "/contrats", Ordre: 20, Profils: []Profil{Assure}},
		{Chemin: "/urgence", Ordre: 30, Profils: []Profil{Anonyme, Assure}},
	}
	chemins := func(es []Entree) (cs []string) {
		for _, e := range es {
			cs = append(cs, e.Chemin)
		}
		return cs
	}
	if got := chemins(Composer(entrees, DesRoles(false, nil))); !slices.Equal(got, []string{"/", "/urgence", "/devis"}) {
		t.Errorf("anonyme : %v", got)
	}
	if got := chemins(Composer(entrees, DesRoles(true, []string{"assure"}))); !slices.Equal(got, []string{"/", "/contrats", "/urgence"}) {
		t.Errorf("assuré : %v", got)
	}
	if got := chemins(Composer(entrees, DesRoles(true, []string{"expert"}))); !slices.Equal(got, []string{"/"}) {
		t.Errorf("expert : %v", got)
	}
}
