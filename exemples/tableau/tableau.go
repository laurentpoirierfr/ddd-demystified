package main

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// Tableau est un mur d'Event Storming, décrit colonne par colonne, de gauche
// à droite, dans l'ordre du temps.
type Tableau struct {
	Titre    string    `yaml:"titre"`
	Niveau   string    `yaml:"niveau"` // vue-ensemble, processus, conception
	Colonnes []Colonne `yaml:"colonnes"`
	// Agregats donne, au niveau conception, les invariants de chaque agrégat :
	// les règles qu'il garantit à tout instant.
	Agregats map[string][]string `yaml:"agregats"`
}

// Colonne est un moment de l'histoire. Ses post-it se lisent de haut en bas :
// qui, avec quelle information, demande quoi, à qui, ce qui se passe, et ce
// qui s'ensuit.
type Colonne struct {
	Phase      string `yaml:"phase"` // ouvre une nouvelle phase (événement pivot)
	Acteur     string `yaml:"acteur"`
	Lecture    string `yaml:"lecture"`
	Commande   string `yaml:"commande"`
	Agregat    string `yaml:"agregat"`
	Systeme    string `yaml:"systeme"`
	Evenement  string `yaml:"evenement"`
	Politique  string `yaml:"politique"`
	PointChaud string `yaml:"point-chaud"`

	acteurEstSysteme  bool // dessin : un système externe dans la rangée des acteurs
	agregatEstSysteme bool // dessin : un système externe dans la rangée des agrégats
}

var niveaux = map[string]bool{"vue-ensemble": true, "processus": true, "conception": true}

func lire(chemin string) (*Tableau, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	var t Tableau
	dec := yaml.NewDecoder(bytesReader(b))
	dec.KnownFields(true) // une faute de frappe dans une clé est une erreur
	if err := dec.Decode(&t); err != nil {
		return nil, fmt.Errorf("%s : %w", chemin, err)
	}
	if !niveaux[t.Niveau] {
		return nil, fmt.Errorf("%s : niveau inconnu %q", chemin, t.Niveau)
	}
	return &t, nil
}
