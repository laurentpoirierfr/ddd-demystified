package expertise

import (
	"os"
	"testing"

	"go.yaml.in/yaml/v3"
)

// Les exemples de la carte sont les tests : une seule source, lue par les
// humains à l'atelier et par go test.
func TestCarte(t *testing.T) {
	b, err := os.ReadFile("testdata/carte.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var carte struct {
		Regles []struct {
			Regle    string
			Exemples []struct {
				Cas        string
				Nature     string
				Estimation int64
				Franchise  int64
				Attendu    string
			}
		}
	}
	if err := yaml.Unmarshal(b, &carte); err != nil {
		t.Fatal(err)
	}
	for _, r := range carte.Regles {
		for _, e := range r.Exemples {
			t.Run(e.Cas, func(t *testing.T) {
				s := Sinistre{Nature: e.Nature, Estimation: Centimes(e.Estimation * 100),
					Franchise: Centimes(e.Franchise * 100)}
				if got := AvecExpertV2(s); got != (e.Attendu == "expert") {
					t.Errorf("%s : expert = %v, attendu %s", r.Regle, got, e.Attendu)
				}
			})
		}
	}
}
