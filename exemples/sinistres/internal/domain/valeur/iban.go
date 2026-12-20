package valeur

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
	"unicode"
)

// ErrIBANInvalide : le numéro de compte ne respecte pas la norme ISO 13616.
var ErrIBANInvalide = errors.New("IBAN invalide")

// IBAN est un numéro de compte bancaire international, contrôlé à la
// création : deux lettres de pays, deux chiffres de contrôle, puis le
// numéro national. Les chiffres de contrôle détectent toute faute de frappe
// sur un caractère, et la plupart des inversions.
type IBAN struct{ code string }

// LireIBAN contrôle et normalise un IBAN (espaces retirés, majuscules).
func LireIBAN(s string) (IBAN, error) {
	code := strings.ToUpper(strings.Join(strings.Fields(s), ""))
	if len(code) < 15 || len(code) > 34 {
		return IBAN{}, fmt.Errorf("%w : %d caractères", ErrIBANInvalide, len(code))
	}
	for i, r := range code {
		lettre, chiffre := r >= 'A' && r <= 'Z', unicode.IsDigit(r)
		if (i < 2 && !lettre) || (i >= 2 && i < 4 && !chiffre) || (!lettre && !chiffre) {
			return IBAN{}, fmt.Errorf("%w : caractère %q en position %d", ErrIBANInvalide, r, i+1)
		}
	}
	// Contrôle modulo 97 : les quatre premiers caractères passent à la fin,
	// chaque lettre devient un nombre (A = 10… Z = 35), et le tout doit
	// valoir 1 modulo 97.
	var chiffres strings.Builder
	for _, r := range code[4:] + code[:4] {
		if unicode.IsDigit(r) {
			chiffres.WriteRune(r)
		} else {
			fmt.Fprintf(&chiffres, "%d", r-'A'+10)
		}
	}
	n, _ := new(big.Int).SetString(chiffres.String(), 10)
	if new(big.Int).Mod(n, big.NewInt(97)).Int64() != 1 {
		return IBAN{}, fmt.Errorf("%w : clé de contrôle fausse", ErrIBANInvalide)
	}
	return IBAN{code: code}, nil
}

// String rend l'IBAN par groupes de quatre caractères.
func (i IBAN) String() string {
	var b strings.Builder
	for k, r := range i.code {
		if k > 0 && k%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Code rend l'IBAN sans espaces.
func (i IBAN) Code() string { return i.code }

// Masque rend l'IBAN sans ses chiffres du milieu, pour les journaux et les
// écrans : FR76 **** **** 0189.
func (i IBAN) Masque() string {
	if len(i.code) < 8 {
		return i.code
	}
	return i.code[:4] + " **** **** " + i.code[len(i.code)-4:]
}
