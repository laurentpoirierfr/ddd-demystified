package coffre_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
)

func TestMain(m *testing.M) { testenv.Main(m) }

// Sceller, ouvrir, oublier : la valeur scellée ne contient pas le clair, se
// rouvre sous son sujet seulement, et plus du tout une fois la clé oubliée.
func TestCoffre(t *testing.T) {
	ctx := context.Background()
	c, err := coffre.Ouvrir(ctx, testenv.PostgresURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Fermer()

	scelle, err := c.Sceller(ctx, "H-1042", "martin@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !coffre.Scelle(scelle) || strings.Contains(scelle, "martin") {
		t.Fatalf("valeur scellée = %q", scelle)
	}
	autre, _ := c.Sceller(ctx, "H-1042", "martin@example.com")
	if autre == scelle {
		t.Error("deux scellements identiques : le nonce doit changer à chaque fois")
	}
	if v, err := c.OuvrirValeur(ctx, "H-1042", scelle); err != nil || v != "martin@example.com" {
		t.Errorf("ouvrir = %q, %v", v, err)
	}
	if v, err := c.OuvrirValeur(ctx, "H-1042", "en clair"); err != nil || v != "en clair" {
		t.Errorf("une valeur en clair est rendue telle quelle : %q, %v", v, err)
	}
	if v, err := c.Sceller(ctx, "H-1042", ""); err != nil || v != "" {
		t.Errorf("une valeur vide reste vide : %q, %v", v, err)
	}
	// Recopiée sous un autre sujet, la valeur ne s'ouvre pas.
	if _, err := c.Sceller(ctx, "H-2077", "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OuvrirValeur(ctx, "H-2077", scelle); err == nil {
		t.Error("une valeur de H-1042 s'ouvre sous H-2077")
	}

	if ok, err := c.Oublier(ctx, "H-1042"); err != nil || !ok {
		t.Fatalf("oublier = %v, %v", ok, err)
	}
	if _, err := c.OuvrirValeur(ctx, "H-1042", scelle); !errors.Is(err, coffre.ErrOubliee) {
		t.Errorf("après l'oubli : %v, attendu ErrOubliee", err)
	}
	if ok, _ := c.Oublier(ctx, "H-1042"); ok {
		t.Error("oublier deux fois : la seconde ne trouve plus rien")
	}
}
