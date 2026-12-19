// Package dates montre les quatre dates d'un sinistre, et ce que chacune
// décide.
package dates

import "time"

// JoursOuvres compte les jours du lundi au vendredi après debut, jusqu'à fin
// incluse. Les jours fériés sont ignorés dans cet exemple.
func JoursOuvres(debut, fin time.Time) int {
	n := 0
	for d := debut.AddDate(0, 0, 1); !d.After(fin); d = d.AddDate(0, 0, 1) {
		if d.Weekday() != time.Saturday && d.Weekday() != time.Sunday {
			n++
		}
	}
	return n
}

// DansLeDelai dit si la déclaration respecte le délai, compté à partir du
// jour où l'assuré a eu connaissance du sinistre.
func DansLeDelai(connaissance, declaration time.Time, delai int) bool {
	return JoursOuvres(connaissance, declaration) <= delai
}
