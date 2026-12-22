package messaging

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// La signature couvre les attributs et les données : la clé publique la
// vérifie, et la moindre modification la rend fausse.
func TestSignataire(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	s, err := NouveauSignataire(base64.StdEncoding.EncodeToString(priv.Seed()))
	if err != nil {
		t.Fatal(err)
	}
	_, msg, err := Encode(contrat.PlafondModifie{Contrat: "H-1042", Nature: contrat.Incendie, Le: t0}, "msg-1", t0)
	if err != nil {
		t.Fatal(err)
	}
	s.Signer(msg)
	parts := strings.SplitN(msg.Metadata.Get(HeaderSignature), ":", 3)
	if len(parts) != 3 || parts[0] != "ed25519" || parts[1] != IDCle(pub) {
		t.Fatalf("signature = %q", msg.Metadata.Get(HeaderSignature))
	}
	sig, _ := base64.RawStdEncoding.DecodeString(parts[2])
	if !ed25519.Verify(pub, FormeSignee(msg), sig) {
		t.Error("la signature ne se vérifie pas")
	}
	msg.Metadata.Set(HeaderSubject, "H-7777")
	if ed25519.Verify(pub, FormeSignee(msg), sig) {
		t.Error("un sujet modifié garde une signature valide")
	}
	if _, err := NouveauSignataire("trop court"); err == nil {
		t.Error("une clé illisible doit être refusée")
	}
}
