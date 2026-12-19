package dates

import (
	"testing"
	"time"
)

func d(m time.Month, j int) time.Time { return time.Date(2026, m, j, 0, 0, 0, 0, time.UTC) }

func TestJoursOuvres(t *testing.T) {
	if n := JoursOuvres(d(2, 27), d(3, 3)); n != 2 {
		t.Fatalf("du vendredi 27/02 au mardi 03/03 : %d, attendu 2", n)
	}
	if n := JoursOuvres(d(2, 20), d(3, 3)); n != 7 {
		t.Fatalf("du vendredi 20/02 au mardi 03/03 : %d, attendu 7", n)
	}
}
