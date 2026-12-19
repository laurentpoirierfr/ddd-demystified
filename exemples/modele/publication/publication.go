// Package publication simule la publication des événements, avec des
// pannes, pour comparer trois façons de faire : enregistrer puis publier,
// publier puis enregistrer, et la boîte d'envoi (outbox). La base et le
// bus sont en mémoire ; seule compte l'ordre des étapes.
package publication

// Bilan d'une simulation.
type Bilan struct {
	Enregistres int // modifications validées en base
	Publies     int // événements reçus par les abonnés
	Perdus      int // enregistrés, jamais publiés
	Fantomes    int // publiés, jamais enregistrés
	Doublons    int // publiés plus d'une fois
}

// panne dit si l'opération i tombe en panne au point critique : une sur
// cinquante, toujours les mêmes.
func panne(i int) bool { return i%50 == 49 }

// EnregistrerPuisPublier : la transaction est validée, puis l'événement est
// envoyé au bus. Une panne entre les deux perd l'événement.
func EnregistrerPuisPublier(n int) Bilan {
	var b Bilan
	for i := range n {
		b.Enregistres++
		if panne(i) {
			b.Perdus++
			continue
		}
		b.Publies++
	}
	return b
}

// PublierPuisEnregistrer : l'événement part d'abord, puis la transaction
// est validée. Une panne entre les deux publie un fait qui n'a pas eu lieu.
func PublierPuisEnregistrer(n int) Bilan {
	var b Bilan
	for i := range n {
		b.Publies++
		if panne(i) {
			b.Fantomes++
			continue
		}
		b.Enregistres++
	}
	return b
}

// BoiteEnvoi : l'événement est écrit dans une table de la même base, dans
// la même transaction que le contrat. Un relais lit la table, publie, puis
// marque l'événement comme envoyé. Une panne du relais entre la publication
// et la marque fait republier l'événement au tour suivant.
func BoiteEnvoi(n int) Bilan {
	var b Bilan
	boite := []int{}
	for i := range n {
		b.Enregistres++ // le contrat et son événement, ensemble
		boite = append(boite, i)
	}
	envoyes := map[int]int{}
	for len(boite) > 0 {
		var reste []int
		for _, i := range boite {
			envoyes[i]++
			b.Publies++
			if panne(i) && envoyes[i] == 1 {
				reste = append(reste, i) // publié, mais pas marqué
			}
		}
		boite = reste
	}
	for _, k := range envoyes {
		if k > 1 {
			b.Doublons += k - 1
		}
	}
	return b
}
