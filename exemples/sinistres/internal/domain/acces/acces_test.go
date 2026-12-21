package acces

import (
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// -matrice affiche la décision de chaque geste pour chaque personne, à côté
// de ce que permettraient les seuls rôles (chapitre VII.3.1).
var matrice = flag.Bool("matrice", false, "afficher la matrice des décisions")

// Le dossier S-000001 : déclaré sur le contrat de Mme Martin, confié à
// M. Roussel.
var dossier = Dossier{Titulaire: "martin@example.com", Expert: "roussel"}

var personnes = []struct {
	nom    string
	acteur Acteur
}{
	{"anonyme", Acteur{}},
	{"martin, titulaire", Acteur{"s1", "martin", "martin@example.com", []Role{Assure}}},
	{"durand, autre assuré", Acteur{"s2", "durand", "durand@example.com", []Role{Assure}}},
	{"lefebvre, gestionnaire", Acteur{"s3", "lefebvre", "lefebvre@example.com", []Role{Gestionnaire}}},
	{"roussel, missionné", Acteur{"s4", "roussel", "roussel@example.com", []Role{Expert}}},
	{"petit, autre expert", Acteur{"s5", "petit", "petit@example.com", []Role{Expert}}},
}

var gestes = []struct {
	nom    string
	regle  func(Acteur, Dossier) error
	roles  []Role // ceux qu'une politique par rôles seuls laisserait faire
	permis []string
}{
	{"voir", Voir, []Role{Assure, Gestionnaire, Expert}, []string{"martin, titulaire", "lefebvre, gestionnaire", "roussel, missionné"}},
	{"declarer", Declarer, []Role{Assure, Gestionnaire}, []string{"martin, titulaire", "lefebvre, gestionnaire"}},
	{"missionner", Missionner, []Role{Gestionnaire}, []string{"lefebvre, gestionnaire"}},
	{"expertiser", Expertiser, []Role{Expert}, []string{"roussel, missionné"}},
	{"rectifier", Rectifier, []Role{Assure}, []string{"martin, titulaire"}},
}

// La politique, geste par geste : qui passe, et comment les autres sont
// refusés (invisible pour qui ne voit pas le dossier, refusé avec un motif
// pour qui le voit).
func TestPolitique(t *testing.T) {
	ecarts := 0
	var sortie strings.Builder
	for _, g := range gestes {
		fmt.Fprintf(&sortie, "== %s\n", g.nom)
		for _, p := range personnes {
			err := g.regle(p.acteur, dossier)
			attendu := slices.Contains(g.permis, p.nom)
			if (err == nil) != attendu {
				t.Errorf("%s par %s : %v, permis attendu %v", g.nom, p.nom, err, attendu)
			}
			if err != nil && !errors.Is(err, ErrRefuse) && !errors.Is(err, ErrInvisible) {
				t.Errorf("%s par %s : erreur inattendue %v", g.nom, p.nom, err)
			}
			if err != nil && errors.Is(err, ErrInvisible) && Voir(p.acteur, dossier) == nil {
				t.Errorf("%s par %s : dit introuvable à qui voit le dossier", g.nom, p.nom)
			}
			parRoles := false
			for _, r := range g.roles {
				parRoles = parRoles || p.acteur.Est(r)
			}
			marque := ""
			if parRoles != (err == nil) {
				marque = "   ← les seuls rôles diraient " + map[bool]string{true: "oui", false: "non"}[parRoles]
				ecarts++
			}
			fmt.Fprintf(&sortie, "  %-24s %s%s\n", p.nom, decision(err), marque)
		}
	}
	fmt.Fprintf(&sortie, "\n%d décisions, dont %d où les seuls rôles se trompent\n", len(gestes)*len(personnes), ecarts)
	if *matrice {
		fmt.Print(sortie.String())
	}
}

func decision(err error) string {
	switch {
	case err == nil:
		return "oui"
	case errors.Is(err, ErrInvisible):
		return "introuvable"
	default:
		var r Refus
		errors.As(err, &r)
		return "refusé : " + r.Motif
	}
}

// Un assuré qui serait aussi expert n'expertise pas ses propres dossiers.
func TestPasJugeEtPartie(t *testing.T) {
	a := Acteur{"s9", "roussel", "martin@example.com", []Role{Assure, Expert}}
	if err := Expertiser(a, dossier); !errors.Is(err, ErrRefuse) {
		t.Errorf("expert titulaire du dossier : %v", err)
	}
}

// Un courriel vide ne fait de personne le titulaire d'un contrat sans
// courriel.
func TestCourrielVide(t *testing.T) {
	a := Acteur{"s8", "x", "", []Role{Assure}}
	if err := Voir(a, Dossier{}); !errors.Is(err, ErrInvisible) {
		t.Errorf("courriel vide : %v", err)
	}
}
