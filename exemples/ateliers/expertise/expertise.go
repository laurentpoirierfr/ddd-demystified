// Package expertise décide si un sinistre demande un expert. Il en existe
// deux versions : la première, écrite d'après le mur de processus, et la
// seconde, écrite d'après la carte d'exemples.
package expertise

// Centimes est un montant en centimes d'euro.
type Centimes int64

// Seuil au-delà duquel un expert est missionné : 1 500 €.
const Seuil Centimes = 150000

// Sinistre rassemble ce que la règle regarde.
type Sinistre struct {
	Nature     string   // "degats-des-eaux", "vol-effraction"…
	Estimation Centimes // dommages estimés à la déclaration, TTC
	Franchise  Centimes
}

// AvecExpertV1 est la première version : le développeur a compris
// « dommages » comme l'indemnité probable, franchise déduite.
func AvecExpertV1(s Sinistre) bool {
	return s.Estimation-s.Franchise > Seuil
}

// AvecExpertV2 suit la carte d'exemples : le seuil s'apprécie sur
// l'estimation TTC, avant franchise, strictement au-delà de 1 500 €, et un
// vol avec effraction est toujours expertisé.
func AvecExpertV2(s Sinistre) bool {
	if s.Nature == "vol-effraction" {
		return true
	}
	return s.Estimation > Seuil
}
