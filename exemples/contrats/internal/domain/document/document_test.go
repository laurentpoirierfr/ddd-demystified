package document_test

import (
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
)

func le(m time.Month, j int) time.Time { return time.Date(2026, m, j, 10, 0, 0, 0, time.UTC) }

func sceau(nom string) (document.Sceau, ed25519.PublicKey) {
	graine := sha256.Sum256([]byte(nom))
	k := ed25519.NewKeyFromSeed(graine[:])
	return document.Sceau{Kid: nom, Cle: k}, k.Public().(ed25519.PublicKey)
}

func TestLAttestation(t *testing.T) {
	c := apptest.Souscrire(t, "H-1042", "martin@example.com")
	a, err := document.Etablir(c, le(3, 15), le(3, 15))
	if err != nil {
		t.Fatal(err)
	}
	texte := strings.Join(a.Lignes(), "\n")
	for _, attendu := range []string{"contrat H-1042, souscrit par Mme Martin", "le 15/03/2026", "- Dégât des eaux : plafond 2 000,00 €"} {
		if !strings.Contains(texte, attendu) {
			t.Errorf("%q absent de :\n%s", attendu, texte)
		}
	}
	if _, err := document.Etablir(c, time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC), le(3, 15)); !errors.Is(err, document.ErrPasDeCouverture) {
		t.Errorf("hors période : %v", err)
	}
}

func TestLeSceau(t *testing.T) {
	s1, p1 := sceau("sceau-2026")
	s2, p2 := sceau("sceau-2026b")
	tr := document.Trousseau{
		"sceau-2026":  {Publique: p1, Du: le(1, 1), Au: le(7, 1)},
		"sceau-2026b": {Publique: p2, Du: le(7, 1)},
	}
	doc := []byte("une attestation")
	sig := s1.Sceller(document.Empreinte(doc), le(3, 15))
	if err := tr.Verifier(doc, sig); err != nil {
		t.Errorf("signature du 15/03 : %v", err)
	}
	if err := tr.Verifier([]byte("une attestatioN"), sig); !errors.Is(err, document.ErrSceau) {
		t.Errorf("un octet changé : %v", err)
	}
	faux := sig
	faux.Le = le(3, 16)
	if err := tr.Verifier(doc, faux); !errors.Is(err, document.ErrSceau) {
		t.Errorf("date changée : %v", err)
	}
	if err := tr.Verifier(doc, s1.Sceller(document.Empreinte(doc), le(8, 1))); !errors.Is(err, document.ErrSceau) {
		t.Errorf("clé retirée, signature d'août : %v", err)
	}
	if err := tr.Verifier(doc, s2.Sceller(document.Empreinte(doc), le(8, 1))); err != nil {
		t.Errorf("nouvelle clé : %v", err)
	}
	k := tr["sceau-2026"]
	k.Revoquee = le(5, 1)
	tr["sceau-2026"] = k
	if err := tr.Verifier(doc, s1.Sceller(document.Empreinte(doc), le(6, 1))); !errors.Is(err, document.ErrSceau) {
		t.Errorf("clé révoquée : %v", err)
	}
	// Ce que la révocation ne sait pas faire : une signature antidatée.
	if err := tr.Verifier(doc, s1.Sceller(document.Empreinte(doc), le(3, 10))); err != nil {
		t.Errorf("antidatée : %v", err)
	}
}

func TestLArchive(t *testing.T) {
	s, p := sceau("sceau-2026")
	tr := document.Trousseau{"sceau-2026": {Publique: p, Du: le(1, 1)}}
	doc := []byte("une attestation")
	a := document.Archiver("attestation", "H-1042", doc, s.Sceller(document.Empreinte(doc), le(3, 15)), le(3, 15))
	if a.ConserverJusqua.Format(time.DateOnly) != "2031-03-15" {
		t.Errorf("conservation : %s", a.ConserverJusqua)
	}
	if err := tr.VerifierArchive(a); err != nil {
		t.Error(err)
	}
	a.Contenu = []byte("une autre attestation")
	if err := tr.VerifierArchive(a); !errors.Is(err, document.ErrSceau) {
		t.Errorf("contenu modifié : %v", err)
	}
}
