// La règle de dépendance de l'architecture hexagonale, vérifiée à chaque
// go test : le domaine au centre ne dépend de rien, les cas d'usage ne
// dépendent que du domaine, et rien au centre ne connaît un adaptateur.
package internal_test

import (
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/"

// regle : ce qu'un paquet de la couche peut importer dans le module, et
// s'il peut importer une bibliothèque tierce.
type regle struct {
	couche   string
	permis   []string
	tierces  bool
	pourquoi string
}

var regles = []regle{
	{"internal/domain/", []string{"internal/domain/"}, false, "le domaine ne dépend de rien"},
	{"internal/app/", []string{"internal/domain/", "internal/app"}, false, "les cas d'usage ne dépendent que du domaine"},
	{"internal/platform/", []string{"internal/platform/"}, true, "la plateforme ignore le métier"},
	{"internal/adapters/", []string{"internal/domain/", "internal/app", "internal/platform/", "internal/adapters/"}, true,
		"un adaptateur ne dépend pas des programmes"},
}

func TestRegleDeDependance(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", module+"...").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, ligne := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		champs := strings.Fields(ligne)
		paquet := strings.TrimPrefix(champs[0], module)
		for _, r := range regles {
			if !strings.HasPrefix(paquet, r.couche) {
				continue
			}
			for _, imp := range champs[1:] {
				if interne, ok := strings.CutPrefix(imp, module); ok {
					if !aUnPrefixe(interne, r.permis) {
						t.Errorf("%s importe %s : %s", paquet, interne, r.pourquoi)
					}
				} else if strings.Contains(strings.Split(imp, "/")[0], ".") && !r.tierces {
					t.Errorf("%s importe %s : %s", paquet, imp, r.pourquoi)
				}
			}
		}
	}
}

func aUnPrefixe(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
