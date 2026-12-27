// Package tarif est la tarification du contexte Contrats (chapitre V.9) :
// les règles du chapitre IV.5, portées dans le service. Une grille de tarif
// est versionnée et datée ; un devis garde la version qui l'a calculé, et
// s'explique après coup en refaisant le calcul. Comme le paquet contrat, il
// ne dépend d'aucune technique : ni base, ni HTTP, ni horloge.
package tarif

import (
	"errors"
	"fmt"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Parametres sont les nombres d'une grille : ils changent chaque année, la
// façon de calculer reste.
type Parametres struct {
	CentimesM2Maison int64          // prix du m² d'une maison, en centimes
	CentimesM2Appart int64          // prix du m² d'un appartement, en centimes
	Zones            map[int]int64  // coefficient de zone, en %
	ParSinistre      int64          // majoration par sinistre des trois dernières années, en %
	Secondaire       int64          // majoration d'une résidence secondaire, en %
	OptionVol        valeur.Montant // forfait de l'option vol
	OptionBris       valeur.Montant // forfait de l'option bris de glace
	Minimum          valeur.Montant // prime minimale
}

// Grille est une version d'une grille de tarif. Depuis : elle s'applique
// aux contrats qui prennent effet ce jour-là ou après. PublieeLe : l'instant
// où elle est entrée en vigueur dans le système. Une grille publiée ne se
// modifie jamais : une erreur se corrige par une nouvelle version, au même
// Depuis, qui la remplace pour les devis suivants.
type Grille struct {
	ID        int64 // identifiant en base ; 0 : pas encore publiée
	Nom       string
	Version   int
	Depuis    time.Time
	PublieeLe time.Time
	Motif     string
	Parametres
}

// Ref nomme la grille dans un devis ou une explication : « habitation 2027,
// version 2 ».
func (g Grille) Ref() string {
	return fmt.Sprintf("%s %d, version %d", g.Nom, g.Depuis.Year(), g.Version)
}

// Erreurs de la tarification.
var (
	ErrAucuneGrille     = errors.New("aucune grille ne s'applique à cette date d'effet")
	ErrNonSouscriptible = contrat.NouvelleRegle("non-souscriptible", "risque non souscriptible")
)

// Choisir rend la grille qui tarife un contrat prenant effet le jour effet,
// selon ce qu'on savait à l'instant connuLe : parmi les grilles publiées à
// cet instant, celle du Depuis le plus récent qui précède l'effet, et parmi
// ses versions, la dernière. C'est la même question à deux dates que
// l'historique des garanties (chapitre V.8).
func Choisir(grilles []Grille, effet, connuLe time.Time) (Grille, error) {
	effet = contrat.JourDe(effet)
	var choisie Grille
	trouvee := false
	for _, g := range grilles {
		if g.PublieeLe.After(connuLe) || g.Depuis.After(effet) {
			continue
		}
		if !trouvee || g.Depuis.After(choisie.Depuis) || (g.Depuis.Equal(choisie.Depuis) && g.Version > choisie.Version) {
			choisie, trouvee = g, true
		}
	}
	if !trouvee {
		return Grille{}, fmt.Errorf("effet le %s : %w", effet.Format(time.DateOnly), ErrAucuneGrille)
	}
	return choisie, nil
}

// Corriger prépare la version suivante d'une grille publiée : mêmes nom et
// Depuis, d'autres paramètres, et la raison de la correction.
func Corriger(publiees []Grille, depuis time.Time, p Parametres, motif string, maintenant time.Time) (Grille, error) {
	depuis = contrat.JourDe(depuis)
	derniere := 0
	nom := ""
	for _, g := range publiees {
		nom = g.Nom
		if g.Depuis.Equal(depuis) && g.Version > derniere {
			derniere = g.Version
		}
	}
	if len(p.Zones) == 0 || p.Minimum.EstNul() {
		return Grille{}, &contrat.ErreurValidation{Champs: []contrat.ErreurChamp{{Champ: "parametres", Message: "zones et minimum obligatoires"}}}
	}
	return Grille{Nom: nom, Version: derniere + 1, Depuis: depuis, PublieeLe: maintenant.UTC(), Motif: motif, Parametres: p}, nil
}

// Ligne est une étape du calcul : la règle appliquée (un code stable), ce
// qu'elle dit, et la prime après elle.
type Ligne struct {
	Regle string
	Texte string
	Apres valeur.Montant
}

// Calculer rend la prime annuelle d'un risque, et le calcul ligne à ligne :
// une règle qui s'explique (chapitre IV.5). Le risque doit être valide.
func (g Grille) Calculer(r Risque) (valeur.Montant, []Ligne) {
	var lignes []Ligne
	p := valeur.Montant{}
	note := func(regle string, apres valeur.Montant, f string, a ...any) {
		p = apres
		lignes = append(lignes, Ligne{regle, fmt.Sprintf(f, a...), p})
	}
	parM2, sorte := g.CentimesM2Appart, "appartement"
	if r.Maison {
		parM2, sorte = g.CentimesM2Maison, "maison"
	}
	base, _ := valeur.Centimes(parM2 * int64(r.Surface))
	note("base", base, "%s, %d m² × %d,%02d €", sorte, r.Surface, parM2/100, parM2%100)
	note("zone", p.Pourcent(g.Zones[r.Zone]), "zone %d : × %d %%", r.Zone, g.Zones[r.Zone])
	if r.SinistresTroisAns > 0 {
		maj := g.ParSinistre * int64(r.SinistresTroisAns)
		note("sinistres", p.Pourcent(100+maj), "%d sinistre(s) en trois ans : + %d %%", r.SinistresTroisAns, maj)
	}
	if !r.ResidencePrincipale {
		note("secondaire", p.Pourcent(100+g.Secondaire), "résidence secondaire : + %d %%", g.Secondaire)
	}
	if r.Veut(contrat.Vol) {
		note("option-vol", p.Plus(g.OptionVol), "option vol : + %s", g.OptionVol)
	}
	if r.Veut(contrat.BrisDeGlace) {
		note("option-bris", p.Plus(g.OptionBris), "option bris de glace : + %s", g.OptionBris)
	}
	if p.AuMoins(g.Minimum) != p {
		note("minimum", g.Minimum, "minimum de prime : %s", g.Minimum)
	}
	return p, lignes
}

// Reference rend les grilles de la compagnie (fictives), celles du chapitre
// IV.5 : 2026, publiée à la mi-décembre 2025, et 2027, publiée à la
// mi-décembre 2026. Le service les publie au démarrage si la base n'en a
// aucune ; ensuite, seule une correction en ajoute.
func Reference() []Grille {
	return []Grille{
		{Nom: "habitation", Version: 1, Depuis: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			PublieeLe: time.Date(2025, 12, 15, 9, 0, 0, 0, time.UTC), Motif: "grille de l'année",
			Parametres: Parametres{CentimesM2Maison: 210, CentimesM2Appart: 160, Zones: map[int]int64{1: 100, 2: 115, 3: 130},
				ParSinistre: 15, Secondaire: 20, OptionVol: valeur.Euros(45), OptionBris: valeur.Euros(25), Minimum: valeur.Euros(120)}},
		{Nom: "habitation", Version: 1, Depuis: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			PublieeLe: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC), Motif: "grille de l'année",
			Parametres: Parametres{CentimesM2Maison: 218, CentimesM2Appart: 166, Zones: map[int]int64{1: 100, 2: 115, 3: 140},
				ParSinistre: 15, Secondaire: 20, OptionVol: valeur.Euros(48), OptionBris: valeur.Euros(25), Minimum: valeur.Euros(125)}},
	}
}
