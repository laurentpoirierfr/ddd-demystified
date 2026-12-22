package messaging

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/ThreeDotsLabs/watermill/message"
)

// HeaderSignature porte la signature d'un événement (chapitre VII.6) :
// « ed25519:<clé>:<signature> ». La clé est désignée par son identifiant,
// pour qu'un consommateur en accepte plusieurs pendant un changement de clé.
const HeaderSignature = "ce_signature"

// Signataire signe les événements que publie Contrats, avec sa clé privée.
// Un consommateur qui a la clé publique sait qu'un message vient de
// Contrats, et qu'il n'a pas changé depuis : ni ses attributs, ni ses
// données.
type Signataire struct {
	cle ed25519.PrivateKey
	id  string
}

// NouveauSignataire lit une clé privée : sa graine, en base64.
func NouveauSignataire(graine string) (*Signataire, error) {
	b, err := base64.StdEncoding.DecodeString(graine)
	if err != nil || len(b) != ed25519.SeedSize {
		return nil, fmt.Errorf("clé de signature : %d octets en base64 attendus", ed25519.SeedSize)
	}
	cle := ed25519.NewKeyFromSeed(b)
	return &Signataire{cle: cle, id: IDCle(cle.Public().(ed25519.PublicKey))}, nil
}

// IDCle désigne une clé publique : les 8 premiers chiffres hexadécimaux de
// son empreinte.
func IDCle(pub ed25519.PublicKey) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:4])
}

// Signer ajoute la signature au message.
func (s *Signataire) Signer(msg *message.Message) {
	sig := ed25519.Sign(s.cle, FormeSignee(msg))
	msg.Metadata.Set(HeaderSignature, "ed25519:"+s.id+":"+base64.RawStdEncoding.EncodeToString(sig))
}

// FormeSignee est ce que couvre la signature : les attributs CloudEvents
// qui disent ce qu'est le message, puis ses données. Chaque champ est suivi
// d'un séparateur qui ne se saisit pas.
func FormeSignee(msg *message.Message) []byte {
	var b strings.Builder
	for _, h := range []string{HeaderSpecVersion, HeaderID, HeaderType, HeaderSource, HeaderSubject, HeaderTime, HeaderContentType} {
		b.WriteString(msg.Metadata.Get(h))
		b.WriteByte(0x1f)
	}
	b.Write(msg.Payload)
	return []byte(b.String())
}
