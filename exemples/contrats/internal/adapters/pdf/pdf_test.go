package pdf_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/pdf"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/apptest"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
)

func TestDeuxFoisLesMemesOctets(t *testing.T) {
	c := apptest.Souscrire(t, "H-1042", "martin@example.com")
	m := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	a, err := document.Etablir(c, m, m)
	if err != nil {
		t.Fatal(err)
	}
	un, deux := pdf.Attestation(a), pdf.Attestation(a)
	if !bytes.Equal(un, deux) {
		t.Fatal("deux impressions différentes")
	}
	s := string(un)
	if !strings.HasPrefix(s, "%PDF-1.4") || !strings.HasSuffix(s, "%%EOF\n") || !strings.Contains(s, "2 000,00 \x80") {
		t.Errorf("PDF inattendu :\n%s", s)
	}
}

// Les tables de renvoi doivent désigner le début de chaque objet.
func TestLesRenvois(t *testing.T) {
	b := pdf.Document([]byte("BT ET\n"), "titre (avec parenthèses)", "20260315100000Z")
	s := string(b)
	i := strings.Index(s, "xref\n")
	lignes := strings.Split(s[i:], "\n")[3:10]
	for n, l := range lignes {
		var pos int
		for _, ch := range l[:10] {
			pos = pos*10 + int(ch-'0')
		}
		if want := string(rune('1'+n)) + " 0 obj"; !strings.HasPrefix(s[pos:], want) {
			t.Errorf("objet %d : %q", n+1, s[pos:pos+8])
		}
	}
	if !strings.Contains(s, `(titre \(avec parenth`) {
		t.Error("parenthèses non échappées")
	}
}
