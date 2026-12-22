// Package main lit le registre des menaces (menaces.yaml) et le confronte
// aux contrats OpenAPI publiés par Contrats, Sinistres et l'espace assuré
// (chapitre VII.1).
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"go.yaml.in/yaml/v3"
)

//go:embed menaces.yaml
var menacesYAML []byte

// Les six catégories STRIDE, dans leur ordre d'usage.
var stride = []string{"usurpation", "falsification", "repudiation", "divulgation", "deni", "elevation"}

// Menace : ce qu'un autre que l'acteur légitime pourrait faire d'une
// opération, et les exigences qui l'en empêchent.
type Menace struct {
	Stride    string   `yaml:"stride"`
	Quoi      string   `yaml:"quoi"`
	Exigences []string `yaml:"exigences"`
}

// Entree : une opération ou un flux, ses acteurs légitimes, ses menaces.
type Entree struct {
	Acteurs []string `yaml:"acteurs"`
	Menaces []Menace `yaml:"menaces"`
}

// Exigence : une règle de sécurité, et le chapitre qui la met en œuvre.
type Exigence struct {
	Quoi     string `yaml:"quoi"`
	Chapitre string `yaml:"chapitre"`
}

// Registre : le fichier menaces.yaml.
type Registre struct {
	Acteurs    map[string]string   `yaml:"acteurs"`
	Exigences  map[string]Exigence `yaml:"exigences"`
	Operations map[string]Entree   `yaml:"operations"`
	Flux       map[string]Entree   `yaml:"flux"`
}

func lireRegistre() (Registre, error) {
	var r Registre
	err := yaml.Unmarshal(menacesYAML, &r)
	return r, err
}

// Les contrats publiés, et le préfixe de leurs opérations dans le registre.
var contrats = map[string]string{
	"contrats":  "contrats/api/openapi.yaml",
	"sinistres": "sinistres/api/openapi.yaml",
	"espace":    "espace-assure/api/openapi.yaml",
	"menu":      "menu/api/openapi.yaml",
}

// operationsPubliees rend les opérations de chaque contrat OpenAPI, sous la
// forme contexte.operationId. exemples est le dossier des exemples.
func operationsPubliees(exemples string) ([]string, error) {
	var ops []string
	for contexte, chemin := range contrats {
		b, err := os.ReadFile(filepath.Join(exemples, chemin))
		if err != nil {
			return nil, err
		}
		var spec struct {
			Paths map[string]map[string]struct {
				OperationID string `yaml:"operationId"`
			} `yaml:"paths"`
		}
		if err := yaml.Unmarshal(b, &spec); err != nil {
			return nil, fmt.Errorf("%s : %w", chemin, err)
		}
		for _, methodes := range spec.Paths {
			for _, op := range methodes {
				if op.OperationID != "" {
					ops = append(ops, contexte+"."+op.OperationID)
				}
			}
		}
	}
	sort.Strings(ops)
	return ops, nil
}

// Ecarts : ce qui sépare le registre des contrats publiés, et ce qui est
// mal formé dans le registre. Vide quand tout va bien.
func Ecarts(r Registre, publiees []string) []string {
	var e []string
	connue := map[string]bool{}
	for _, op := range publiees {
		connue[op] = true
		if _, ok := r.Operations[op]; !ok {
			e = append(e, "opération publiée sans entrée dans le registre : "+op)
		}
	}
	for _, nom := range cles(r.Operations) {
		if !connue[nom] {
			e = append(e, "entrée du registre pour une opération qui n'est plus publiée : "+nom)
		}
	}
	verifier := func(nom string, en Entree) {
		if len(en.Menaces) == 0 {
			e = append(e, nom+" : aucune menace")
		}
		for _, a := range en.Acteurs {
			if _, ok := r.Acteurs[a]; !ok {
				e = append(e, nom+" : acteur inconnu "+a)
			}
		}
		for _, m := range en.Menaces {
			if !contient(stride, m.Stride) {
				e = append(e, nom+" : catégorie inconnue "+m.Stride)
			}
			if len(m.Exigences) == 0 {
				e = append(e, nom+" : « "+m.Quoi+" » sans exigence")
			}
			for _, x := range m.Exigences {
				if _, ok := r.Exigences[x]; !ok {
					e = append(e, nom+" : exigence inconnue "+x)
				}
			}
		}
	}
	for _, nom := range cles(r.Operations) {
		verifier(nom, r.Operations[nom])
	}
	for _, nom := range cles(r.Flux) {
		verifier(nom, r.Flux[nom])
	}
	return e
}

func cles[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for c := range m {
		k = append(k, c)
	}
	sort.Strings(k)
	return k
}

func contient(l []string, v string) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}
