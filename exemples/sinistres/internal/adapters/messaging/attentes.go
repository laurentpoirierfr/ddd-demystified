package messaging

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Les attentes de Sinistres envers Contrats (chapitre V.10) : ce qu'il lit
// des événements publiés, champ par champ. Elles se déduisent des
// structures de décodage ci-dessus, celles du lecteur tolérant : un champ
// qu'elles déclarent est un champ lu ; un champ qu'elles ignorent, Contrats
// est libre de le changer. Le fichier api/attentes-contrats.json en est la
// copie versionnée ; Contrats le vérifie contre ses propres messages.
//
// Un champ marqué attendu:"facultatif" peut manquer : son absence veut dire
// zéro (Contrats omet une franchise fixe nulle, par exemple).

// lus associe chaque événement lu à la structure qui le décode.
var lus = map[string]any{
	"souscrit":         contratSouscrit{},
	"garantie-ajoutee": garantieAjoutee{},
	"garantie-retiree": garantieRetireeV1{},
	"plafond-modifie":  plafondModifieV1{},
	"bien-change":      bienChangeV1{},
	"resilie":          contratResilieV1{},
}

// Attentes est le contrat d'un consommateur, tel qu'il l'écrit.
type Attentes struct {
	Consommateur string `json:"consommateur"`
	Producteur   string `json:"producteur"`
	Topic        string `json:"topic"`
	// Entetes : les attributs CloudEvents que le consommateur lit.
	Entetes []string `json:"entetes"`
	// Inconnus : ce que fait le consommateur d'un événement dont il ne
	// connaît pas le nom.
	Inconnus   string             `json:"inconnus"`
	Evenements []EvenementAttendu `json:"evenements"`
}

// EvenementAttendu : un événement lu, les versions comprises, les champs lus.
// Les champs sont ceux de la dernière version : les précédentes ne sont plus
// publiées, et le journal qui les garde est déjà écrit.
type EvenementAttendu struct {
	Nom      string         `json:"nom"`
	Versions []string       `json:"versions"`
	Champs   []ChampAttendu `json:"champs"`
}

// ChampAttendu : un chemin dans les données (garanties[].nature), la sorte
// de valeur JSON attendue, et s'il peut manquer.
type ChampAttendu struct {
	Chemin     string `json:"chemin"`
	Sorte      string `json:"sorte"`
	Facultatif bool   `json:"facultatif,omitempty"`
}

// LesAttentes rend les attentes de Sinistres, déduites de son code.
func LesAttentes() Attentes {
	a := Attentes{Consommateur: "sinistres", Producteur: "contrats", Topic: TopicContrats,
		Entetes: []string{HeaderID, HeaderType, HeaderSubject}, Inconnus: "ignoré"}
	noms := make([]string, 0, len(lus))
	for n := range lus {
		noms = append(noms, n)
	}
	slices.Sort(noms)
	for _, n := range noms {
		var champs []ChampAttendu
		parcourir(reflect.TypeOf(lus[n]), "", false, &champs)
		a.Evenements = append(a.Evenements, EvenementAttendu{Nom: n, Versions: connus[n], Champs: champs})
	}
	return a
}

// JSON rend les attentes dans la forme du fichier versionné.
func (a Attentes) JSON() []byte {
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

var typeInstant = reflect.TypeFor[time.Time]()

// parcourir descend dans une structure de décodage et note chaque feuille.
func parcourir(t reflect.Type, prefixe string, facultatif bool, champs *[]ChampAttendu) {
	for f := range t.Fields() {
		if f.Anonymous {
			parcourir(f.Type, prefixe, facultatif, champs)
			continue
		}
		nom, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if nom == "" || nom == "-" {
			continue
		}
		chemin := prefixe + nom
		fac := facultatif || f.Tag.Get("attendu") == "facultatif"
		switch ft := f.Type; {
		case ft == typeInstant:
			*champs = append(*champs, ChampAttendu{chemin, "string", fac})
		case ft.Kind() == reflect.Struct:
			parcourir(ft, chemin+".", fac, champs)
		case ft.Kind() == reflect.Slice && ft.Elem().Kind() == reflect.Struct:
			*champs = append(*champs, ChampAttendu{chemin, "array", fac})
			parcourir(ft.Elem(), chemin+"[].", fac, champs)
		default:
			*champs = append(*champs, ChampAttendu{chemin, sorte(ft), fac})
		}
	}
}

func sorte(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int32, reflect.Int64, reflect.Float64:
		return "number"
	case reflect.Slice:
		return "array"
	}
	panic(fmt.Sprintf("attentes : sorte inconnue %s", t))
}
