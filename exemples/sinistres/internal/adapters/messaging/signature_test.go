package messaging

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/ThreeDotsLabs/watermill/message"
)

// signe produit un message signé comme le fait Contrats.
func signe(t *testing.T, priv ed25519.PrivateKey, id string) *message.Message {
	t.Helper()
	msg := message.NewMessage("m-1", []byte(`{"contrat":"H-1042"}`))
	for k, v := range map[string]string{HeaderSpecVersion: "1.0", HeaderID: "m-1", HeaderType: "contrat.souscrit.v1",
		HeaderSource: "assurance/contrats", HeaderSubject: "H-1042", HeaderTime: "2026-01-01T00:00:00Z", HeaderContentType: "application/json"} {
		msg.Metadata.Set(k, v)
	}
	msg.Metadata.Set(HeaderSignature, "ed25519:"+id+":"+base64.RawStdEncoding.EncodeToString(ed25519.Sign(priv, formeSignee(msg))))
	return msg
}

func TestVerifieur(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	autrePub, autrePriv, _ := ed25519.GenerateKey(rand.Reader)
	v, err := NouveauVerifieur([]string{base64.StdEncoding.EncodeToString(pub), base64.StdEncoding.EncodeToString(autrePub)})
	if err != nil {
		t.Fatal(err)
	}
	var id, autreID string
	for k, c := range v.cles {
		if c.Equal(pub) {
			id = k
		} else {
			autreID = k
		}
	}

	if err := v.Verifier(signe(t, priv, id)); err != nil {
		t.Errorf("message signé : %v", err)
	}
	if err := v.Verifier(signe(t, autrePriv, autreID)); err != nil {
		t.Errorf("signé par la seconde clé (changement de clé) : %v", err)
	}
	cas := map[string]struct {
		msg  func() *message.Message
		want error
	}{
		"non signé": {func() *message.Message { m := signe(t, priv, id); m.Metadata.Set(HeaderSignature, ""); return m }, ErrNonSigne},
		"données modifiées": {func() *message.Message {
			m := signe(t, priv, id)
			m.Payload = []byte(`{"contrat":"H-7777"}`)
			return m
		}, ErrSignatureFausse},
		"sujet modifié":      {func() *message.Message { m := signe(t, priv, id); m.Metadata.Set(HeaderSubject, "H-7777"); return m }, ErrSignatureFausse},
		"identifiant changé": {func() *message.Message { m := signe(t, priv, id); m.Metadata.Set(HeaderID, "copie-1"); return m }, ErrSignatureFausse},
		"clé inconnue":       {func() *message.Message { _, p, _ := ed25519.GenerateKey(rand.Reader); return signe(t, p, "00000000") }, ErrCleInconnue},
		"autre clé, même id": {func() *message.Message { return signe(t, autrePriv, id) }, ErrSignatureFausse},
	}
	for nom, c := range cas {
		if err := v.Verifier(c.msg()); !errors.Is(err, c.want) {
			t.Errorf("%s : %v, attendu %v", nom, err, c.want)
		}
	}
	if _, err := NouveauVerifieur([]string{"pas une clé"}); err == nil {
		t.Error("une clé illisible doit être refusée")
	}
}
