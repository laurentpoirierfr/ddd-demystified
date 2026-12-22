package jeton

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

const emetteur = "https://idp.example/realms/assurance"

func cle(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func signer(t *testing.T, k *rsa.PrivateKey, claims map[string]any) string {
	t.Helper()
	s, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: k}, nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(claims)
	jws, err := s.Sign(b)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := jws.CompactSerialize()
	return c
}

func TestLire(t *testing.T) {
	k, autre := cle(t), cle(t)
	l := AvecCles(emetteur, "menu", "groups", &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&k.PublicKey}})
	maintenant := time.Now()
	jeton := func(m map[string]any) map[string]any {
		c := map[string]any{"iss": emetteur, "aud": []string{"contrats", "menu"}, "sub": "u-martin",
			"exp": maintenant.Add(5 * time.Minute).Unix(), "iat": maintenant.Unix(), "groups": []string{"assure", "offline_access"}}
		for n, v := range m {
			if v == nil {
				delete(c, n)
			} else {
				c[n] = v
			}
		}
		return c
	}

	p, err := l.Lire(t.Context(), "")
	if err != nil || p.Connecte {
		t.Errorf("sans en-tête : %+v %v, attendu l'anonyme", p, err)
	}
	p, err = l.Lire(t.Context(), "Bearer "+signer(t, k, jeton(nil)))
	if err != nil || !p.Connecte || p.Sujet != "u-martin" || !slices.Equal(p.Roles, []string{"assure", "offline_access"}) {
		t.Errorf("un jeton valide : %+v %v", p, err)
	}
	for nom, entete := range map[string]string{
		"Basic":             "Basic bWFydGluOm1hcnRpbg==",
		"Bearer vide":       "Bearer ",
		"pas un jeton":      "Bearer abc",
		"une autre clé":     "Bearer " + signer(t, autre, jeton(nil)),
		"un autre émetteur": "Bearer " + signer(t, k, jeton(map[string]any{"iss": "https://ailleurs.example"})),
		"pas pour le menu":  "Bearer " + signer(t, k, jeton(map[string]any{"aud": []string{"contrats", "sinistres"}})),
		"expiré":            "Bearer " + signer(t, k, jeton(map[string]any{"exp": maintenant.Add(-time.Minute).Unix()})),
	} {
		if p, err := l.Lire(t.Context(), entete); !errors.Is(err, ErrInvalide) || p.Connecte {
			t.Errorf("%s : %+v %v, attendu ErrInvalide", nom, p, err)
		}
	}
}
