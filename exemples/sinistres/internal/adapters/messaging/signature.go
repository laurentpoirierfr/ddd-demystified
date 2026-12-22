package messaging

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/ThreeDotsLabs/watermill/message"
)

// HeaderSignature porte la signature d'un événement de Contrats
// (chapitre VII.6) : « ed25519:<clé>:<signature> ».
const HeaderSignature = "ce_signature"

// Les refus du vérificateur : le message part en DLQ, sans être appliqué.
var (
	ErrNonSigne        = errors.New("événement non signé")
	ErrCleInconnue     = errors.New("signé par une clé inconnue")
	ErrSignatureFausse = errors.New("signature fausse : le message a été modifié, ou ne vient pas de cette clé")
)

// Verifieur vérifie que les événements viennent de Contrats, et n'ont pas
// changé depuis. Il accepte plusieurs clés publiques : l'ancienne et la
// nouvelle, pendant un changement de clé.
type Verifieur struct{ cles map[string]ed25519.PublicKey }

// NouveauVerifieur lit des clés publiques, en base64.
func NouveauVerifieur(publiques []string) (*Verifieur, error) {
	v := &Verifieur{cles: map[string]ed25519.PublicKey{}}
	for _, p := range publiques {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p))
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("clé publique de Contrats : %d octets en base64 attendus", ed25519.PublicKeySize)
		}
		h := sha256.Sum256(b)
		v.cles[hex.EncodeToString(h[:4])] = b
	}
	if len(v.cles) == 0 {
		return nil, errors.New("aucune clé publique de Contrats")
	}
	return v, nil
}

// Verifier rend nil si le message est signé par une clé connue, et
// inchangé.
func (v *Verifieur) Verifier(msg *message.Message) error {
	s := msg.Metadata.Get(HeaderSignature)
	if s == "" {
		return ErrNonSigne
	}
	parts := strings.SplitN(s, ":", 3)
	if len(parts) != 3 || parts[0] != "ed25519" {
		return ErrSignatureFausse
	}
	cle, ok := v.cles[parts[1]]
	if !ok {
		return fmt.Errorf("%w (%s)", ErrCleInconnue, parts[1])
	}
	sig, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || !ed25519.Verify(cle, formeSignee(msg), sig) {
		return ErrSignatureFausse
	}
	return nil
}

// formeSignee : la même que celle de Contrats (messaging.FormeSignee).
func formeSignee(msg *message.Message) []byte {
	var b strings.Builder
	for _, h := range []string{HeaderSpecVersion, HeaderID, HeaderType, HeaderSource, HeaderSubject, HeaderTime, HeaderContentType} {
		b.WriteString(msg.Metadata.Get(h))
		b.WriteByte(0x1f)
	}
	b.Write(msg.Payload)
	return []byte(b.String())
}
