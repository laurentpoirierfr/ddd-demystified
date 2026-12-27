// Package pdf imprime une attestation en PDF (chapitre V.13), sans
// bibliothèque : une page A4, du texte en Helvetica, et rien qui dépende
// de l'heure de l'impression. Le même document donne toujours les mêmes
// octets, et donc la même empreinte.
//
// Un vrai service prendrait une bibliothèque, ou un modèle HTML rendu par
// un navigateur sans tête ; il devrait alors vérifier la même propriété,
// car beaucoup d'outils glissent la date du jour dans le fichier.
package pdf

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
)

// Modele est la mise en page : la taille du titre, et une ligne de pied.
type Modele struct {
	Titre int // en points
	Pied  string
}

// Courant est le modèle en service.
var Courant = Modele{Titre: 14}

// Attestation imprime l'attestation avec le modèle en service.
func Attestation(a document.Attestation) []byte { return Courant.Imprimer(a) }

// Imprimer imprime l'attestation avec ce modèle.
func (m Modele) Imprimer(a document.Attestation) []byte {
	lignes := a.Lignes()
	if m.Pied != "" {
		lignes = append(lignes, "", m.Pied)
	}
	var flux bytes.Buffer
	fmt.Fprintf(&flux, "BT\n/F2 %d Tf\n56 770 Td\n%d TL\n", m.Titre, m.Titre+4)
	for i, l := range lignes {
		if i == 1 {
			flux.WriteString("/F1 10 Tf\n15 TL\n")
		}
		fmt.Fprintf(&flux, "(%s) Tj T*\n", texte(l))
	}
	flux.WriteString("ET\n")
	return Document(flux.Bytes(), "Attestation d'assurance "+string(a.Numero), a.EtablieLe.Format("20060102150405Z"))
}

// Document assemble un PDF d'une page autour d'un flux de dessin.
func Document(flux []byte, titre, date string) []byte {
	objets := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents 4 0 R " +
			"/Resources << /Font << /F1 5 0 R /F2 6 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(flux), flux),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Title (%s) /CreationDate (D:%s) /Producer (exemples/contrats) >>", texte(titre), date),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	positions := make([]int, len(objets))
	for i, o := range objets {
		positions[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objets)+1)
	for _, p := range positions {
		fmt.Fprintf(&b, "%010d 00000 n \n", p)
	}
	// L'identifiant du fichier vient de son contenu, pas du hasard.
	id := sha256.Sum256(b.Bytes())
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info %d 0 R /ID [<%x> <%x>] >>\nstartxref\n%d\n%%%%EOF\n",
		len(objets)+1, len(objets), id[:16], id[:16], xref)
	return b.Bytes()
}

// texte encode une chaîne pour Helvetica en WinAnsi, et échappe ce que la
// syntaxe des chaînes PDF réserve.
func texte(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '€':
			b.WriteByte(0x80)
		case r == '’':
			b.WriteByte(0x92)
		case r == '\u202f' || r == '\u00a0':
			b.WriteByte(' ')
		case r < 0x80 || (r >= 0xa0 && r <= 0xff):
			b.WriteByte(byte(r))
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}
