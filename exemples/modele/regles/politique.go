package regles

import (
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/modele/valeur"
)

// ProposerPlafond est une commande que la politique demande d'envoyer à un
// gestionnaire : réviser le plafond d'une garantie.
type ProposerPlafond struct {
	Contrat contrat.Numero
	Nature  contrat.Nature
	Plafond valeur.Montant
}

// QuandBienChange est une politique réactive, au sens de l'Event Storming
// (le post-it lilas) : « quand le bien change de valeur, alors proposer de
// réviser les plafonds incendie et catastrophe naturelle ». Fonction pure :
// un événement en entrée, des commandes en sortie.
func QuandBienChange(e contrat.BienChange, garanties []contrat.Garantie) []ProposerPlafond {
	var out []ProposerPlafond
	cible := e.Nouveau.Valeur.Pourcent(80) // 80 % de la valeur du bien
	for _, g := range garanties {
		if g.Nature != contrat.Incendie && g.Nature != contrat.CatastropheNaturelle {
			continue
		}
		if g.Plafond != cible {
			out = append(out, ProposerPlafond{e.Contrat, g.Nature, cible})
		}
	}
	return out
}
