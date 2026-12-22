// Commande cles : crée une paire de clés de signature des événements de
// Contrats (chapitre VII.6). La clé privée va à Contrats (SIGNATURE_CLE),
// la clé publique à chaque consommateur (SIGNATURE_CONTRATS de Sinistres).
//
//	cles
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging"
)

func main() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		fmt.Fprintln(os.Stderr, "cles :", err)
		os.Exit(1)
	}
	fmt.Printf("SIGNATURE_CLE=%s\n", base64.StdEncoding.EncodeToString(priv.Seed()))
	fmt.Printf("SIGNATURE_CONTRATS=%s\n", base64.StdEncoding.EncodeToString(pub))
	fmt.Printf("# clé %s\n", messaging.IDCle(pub))
}
