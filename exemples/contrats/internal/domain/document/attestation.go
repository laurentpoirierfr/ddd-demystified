// Package document établit les documents que la compagnie remet à ses
// assurés (chapitre V.13) : l'attestation d'assurance, une vue datée du
// contrat, figée au moment où elle est remise.
//
// Un document n'est pas un agrégat : il ne change jamais. Ce qui change,
// c'est le contrat, et l'attestation qu'on en tirerait demain. Celle qui a
// été remise, elle, s'archive telle quelle.
package document

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
)

// ErrPasDeCouverture : le contrat ne couvre pas le jour demandé (hors de sa
// période, suspendu, ou pas encore connu).
var ErrPasDeCouverture = errors.New("pas d'attestation possible")

// Ligne est une garantie, telle que l'attestation la montre.
type Ligne struct {
	Libelle   string
	Plafond   string
	Franchise string
}

// Attestation dit que le contrat couvrait le bien, tel jour, et comment,
// selon ce que la compagnie en savait quand elle l'a établie.
type Attestation struct {
	Numero    contrat.Numero
	Assure    string
	Adresse   string
	Periode   string // la période du contrat
	Jour      time.Time
	EtablieLe time.Time // l'instant où la compagnie l'établit, et ce qu'elle savait alors
	Garanties []Ligne
}

// libelles : les natures, dans la langue de l'assuré.
var libelles = map[contrat.Nature]string{
	contrat.Incendie:             "Incendie",
	contrat.DegatDesEaux:         "Dégât des eaux",
	contrat.Vol:                  "Vol",
	contrat.BrisDeGlace:          "Bris de glace",
	contrat.CatastropheNaturelle: "Catastrophe naturelle",
	contrat.DommagesElectriques:  "Dommages électriques",
}

// Etablir tire l'attestation du contrat pour le jour donné, telle que la
// compagnie la connaît à l'instant maintenant.
func Etablir(c *contrat.Contrat, jour, maintenant time.Time) (Attestation, error) {
	v, err := c.Couverture(jour, maintenant)
	if err != nil {
		return Attestation{}, fmt.Errorf("%w : %w", ErrPasDeCouverture, err)
	}
	if v.Suspendu {
		return Attestation{}, fmt.Errorf("%w : la garantie du contrat %s est suspendue au %s", ErrPasDeCouverture, c.Numero(), jour.Format("02/01/2006"))
	}
	a := Attestation{Numero: c.Numero(), Assure: c.Assure().Nom, Adresse: c.Bien().Adresse,
		Periode: periode(c), Jour: contrat.JourDe(jour), EtablieLe: maintenant.UTC().Truncate(time.Second)}
	for _, n := range contrat.Natures {
		for _, g := range v.Garanties {
			if g.Nature == n {
				a.Garanties = append(a.Garanties, Ligne{Libelle: libelles[n], Plafond: g.Plafond.String(), Franchise: g.Franchise.String()})
			}
		}
	}
	return a, nil
}

// periode : la période du contrat, en toutes lettres.
func periode(c *contrat.Contrat) string {
	p := c.Periode()
	if fin, ok := p.Fin(); ok {
		return fmt.Sprintf("du %s au %s", p.Debut().Format("02/01/2006"), fin.Format("02/01/2006"))
	}
	return "depuis le " + p.Debut().Format("02/01/2006")
}

// Lignes est le texte de l'attestation, ligne à ligne, tel qu'il s'imprime.
func (a Attestation) Lignes() []string {
	l := []string{
		"ATTESTATION D'ASSURANCE HABITATION",
		"",
		fmt.Sprintf("La compagnie atteste que le contrat %s, souscrit par %s,", a.Numero, a.Assure),
		"garantit le logement situé " + a.Adresse + ",",
		fmt.Sprintf("le %s, au titre des garanties suivantes :", a.Jour.Format("02/01/2006")),
		"",
	}
	for _, g := range a.Garanties {
		l = append(l, fmt.Sprintf("- %s : plafond %s, franchise %s", g.Libelle, g.Plafond, g.Franchise))
	}
	return append(l, "",
		"Période du contrat : "+a.Periode+".",
		"Établie le "+a.EtablieLe.Format("02/01/2006 à 15:04")+" UTC, pour valoir ce que de droit.",
	)
}

// Empreinte est le SHA-256 d'un contenu, en hexadécimal : son nom dans
// l'archive.
func Empreinte(contenu []byte) string {
	h := sha256.Sum256(contenu)
	return hex.EncodeToString(h[:])
}
