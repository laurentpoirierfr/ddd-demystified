// Package menu compose le menu d'une application selon le profil de la
// personne (chapitre VII.7). Le menu ne protège rien : il évite de montrer
// un geste qui serait refusé, et chaque service revérifie à l'appel
// (chapitre VII.3). Il se contente donc des rôles du jeton, sans demander
// aux contextes ce que la personne peut faire sur tel contrat.
package menu

import "slices"

// Profil : qui voit une entrée. Les rôles du jeton, plus deux profils que
// le jeton ne porte pas : anonyme (pas de jeton) et authentifie (n'importe
// quel jeton valide).
type Profil string

const (
	Anonyme            Profil = "anonyme"
	Authentifie        Profil = "authentifie"
	Assure             Profil = "assure"
	Gestionnaire       Profil = "gestionnaire"
	GestionnaireSenior Profil = "gestionnaire-senior"
	Expert             Profil = "expert"
)

// Profils est la liste des profils connus, dans l'ordre où ils s'affichent.
var Profils = []Profil{Anonyme, Authentifie, Assure, Gestionnaire, GestionnaireSenior, Expert}

// DesRoles rend les profils d'une personne. Sans jeton, l'anonyme est un
// profil à part entière, avec ses propres entrées. Avec un jeton, les rôles
// que le menu ne connaît pas sont ignorés.
func DesRoles(connecte bool, roles []string) []Profil {
	if !connecte {
		return []Profil{Anonyme}
	}
	ps := []Profil{Authentifie}
	for _, p := range Profils[2:] {
		if slices.Contains(roles, string(p)) {
			ps = append(ps, p)
		}
	}
	return ps
}

// Entree est une ligne du menu, et les profils qui la voient.
type Entree struct {
	Chemin  string // un chemin de l'application, ou une adresse complète si Externe
	Libelle string
	Ordre   int
	Externe bool
	Profils []Profil
}

// Composer rend, dans l'ordre, les entrées que voit au moins un des
// profils.
func Composer(entrees []Entree, profils []Profil) []Entree {
	var vues []Entree
	for _, e := range entrees {
		if slices.ContainsFunc(e.Profils, func(p Profil) bool { return slices.Contains(profils, p) }) {
			vues = append(vues, e)
		}
	}
	slices.SortStableFunc(vues, func(a, b Entree) int { return a.Ordre - b.Ordre })
	return vues
}
