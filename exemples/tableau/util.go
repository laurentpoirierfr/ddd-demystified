package main

import (
	"bytes"
	"io"
	"regexp"
	"strings"
	"unicode"
)

var milliers = regexp.MustCompile(`(\d) (\d{3})`)

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }

// terminaisons de participes passés courants : déclaré, souscrit, émis,
// reçu, ouvert, atteint, clos… Une heuristique, pas une analyse grammaticale.
var terminaisons = []string{"é", "ée", "és", "ées", "i", "ie", "is", "ise", "ises",
	"it", "ite", "u", "ue", "us", "ues", "ert", "erte", "int", "inte", "os", "ose", "ait", "aite"}

// auPasse dit si le texte contient un participe passé probable.
func auPasse(texte string) bool {
	for _, mot := range strings.FieldsFunc(strings.ToLower(texte), func(r rune) bool {
		return !unicode.IsLetter(r)
	}) {
		if len([]rune(mot)) < 3 || strings.HasSuffix(mot, "oi") {
			continue // « envoi », « emploi » : des noms, pas des participes
		}
		for _, t := range terminaisons {
			if strings.HasSuffix(mot, t) {
				return true
			}
		}
	}
	return false
}

// lignes coupe un texte en lignes d'au plus n caractères.
func lignes(texte string, n int) []string {
	var out []string
	cur := ""
	// Une ponctuation haute reste avec le mot qui la précède.
	// De même pour « 1 500 € » : ni le nombre ni l'unité ne se coupent.
	texte = strings.NewReplacer(" ?", "\x00?", " !", "\x00!", " :", "\x00:", " €", "\x00€").Replace(texte)
	texte = milliers.ReplaceAllString(texte, "$1\x00$2")
	defer func() {
		for i := range out {
			out[i] = strings.ReplaceAll(out[i], "\x00", " ")
		}
	}()
	for _, mot := range strings.Fields(texte) {
		if cur == "" {
			cur = mot
		} else if len([]rune(cur))+1+len([]rune(mot)) <= n {
			cur += " " + mot
		} else {
			out = append(out, cur)
			cur = mot
		}
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}
