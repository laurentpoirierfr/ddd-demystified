package messaging_test

// Les attentes de Sinistres envers Contrats (chapitre V.10) : le fichier
// versionné api/attentes-contrats.json doit être celui que déduit le code.
// UPDATE_ATTENTES=1 go test -run TestLesAttentesSontAJour le régénère.

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
)

const fichierAttentes = "../../../api/attentes-contrats.json"

func TestLesAttentesSontAJour(t *testing.T) {
	a := messaging.LesAttentes()
	if os.Getenv("UPDATE_ATTENTES") != "" {
		if err := os.WriteFile(fichierAttentes, a.JSON(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range a.Evenements {
		requis, facultatifs := 0, 0
		for _, c := range e.Champs {
			if c.Facultatif {
				facultatifs++
			} else {
				requis++
			}
		}
		t.Logf("  contrat.%-17s %-7s %2d champs lus, dont %d facultatifs", e.Nom, strings.Join(e.Versions, ", "), requis+facultatifs, facultatifs)
	}
	actuel, err := os.ReadFile(fichierAttentes)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actuel, a.JSON()) {
		t.Error("api/attentes-contrats.json n'est plus à jour : UPDATE_ATTENTES=1 go test -run TestLesAttentesSontAJour")
	}
}
