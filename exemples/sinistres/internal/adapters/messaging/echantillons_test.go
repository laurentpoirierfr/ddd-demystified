package messaging_test

// Lire, avec le décodeur de Sinistres, les messages que Contrats a encodés
// avec le sien (chapitre V.10.1) : ECHANTILLONS désigne le dossier que le
// test TestEchantillons de Contrats a rempli. Sans la variable, rien.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
)

func TestLireLesEchantillons(t *testing.T) {
	dir := os.Getenv("ECHANTILLONS")
	if dir == "" {
		t.Skip("ECHANTILLONS non défini")
	}
	fichiers, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, f := range fichiers {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var e struct {
			Entetes map[string]string `json:"entetes"`
			Donnees json.RawMessage   `json:"donnees"`
		}
		if err := json.Unmarshal(b, &e); err != nil {
			t.Fatal(err)
		}
		msg := message.NewMessage(e.Entetes[messaging.HeaderID], message.Payload(e.Donnees))
		for k, v := range e.Entetes {
			msg.Metadata.Set(k, v)
		}
		typ := e.Entetes[messaging.HeaderType]
		fait, err := messaging.Decode(msg)
		switch {
		case errors.Is(err, messaging.ErrIgnore):
			t.Logf("  %-30s ignoré", typ)
		case err != nil:
			t.Logf("  %-30s REFUSÉ : %v", typ, err)
		default:
			t.Logf("  %-30s %T %+v", typ, fait, fait)
		}
	}
}
