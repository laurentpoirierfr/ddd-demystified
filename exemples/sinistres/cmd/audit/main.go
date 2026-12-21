// Commande audit : lire et vérifier le journal d'audit de Sinistres
// (chapitre VII.4). Elle lit la base désignée par POSTGRES_URL.
//
//	audit                 le journal, une ligne par geste
//	audit -objet S-000001 les gestes sur un dossier
//	audit -verifier       vérifie la chaîne, et donne la tête
//	audit -publier FICHIER  vérifie la chaîne, et écrit sa tête (rang et
//	                      empreinte) dans FICHIER, à garder ailleurs
//	audit -ancre FICHIER  vérifie aussi que la tête publiée dans FICHIER
//	                      est encore dans la chaîne
package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "audit :", err)
		os.Exit(1)
	}
}

func run() error {
	objet := flag.String("objet", "", "seulement les gestes sur cet objet")
	verifier := flag.Bool("verifier", false, "vérifier la chaîne des empreintes")
	ancre := flag.String("ancre", "", "fichier « rang empreinte » d'une tête publiée ailleurs")
	publier := flag.String("publier", "", "écrire la tête « rang empreinte » dans ce fichier")
	flag.Parse()
	ctx := context.Background()
	pool, err := postgres.Connect(ctx, os.Getenv("POSTGRES_URL"), 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	journal, err := postgres.JournalAudit(ctx, pool)
	if err != nil {
		return err
	}
	if !*verifier && *ancre == "" && *publier == "" {
		for _, e := range journal {
			if *objet == "" || e.Objet == *objet {
				fmt.Println(Ligne(e))
			}
		}
		return nil
	}
	tete, err := audit.Verifier(journal)
	if err != nil {
		fmt.Printf("chaîne rompue : %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("chaîne intacte : %d entrées, tête %s\n", len(journal), court(tete))
	if *publier != "" {
		if err := os.WriteFile(*publier, fmt.Appendf(nil, "%d %x\n", len(journal), tete), 0o644); err != nil {
			return err
		}
		fmt.Printf("tête publiée : entrée %d, %s\n", len(journal), court(tete))
	}
	if *ancre != "" {
		return comparer(journal, *ancre)
	}
	return nil
}

// comparer confronte la chaîne à une tête publiée ailleurs : une chaîne
// recalculée de bout en bout reste cohérente, mais ne passe plus par elle.
func comparer(journal []audit.Entree, fichier string) error {
	b, err := os.ReadFile(fichier)
	if err != nil {
		return err
	}
	champs := strings.Fields(string(b))
	if len(champs) != 2 {
		return fmt.Errorf("ancre %s : « rang empreinte » attendu", fichier)
	}
	seq, err := strconv.ParseInt(champs[0], 10, 64)
	if err != nil {
		return err
	}
	attendue, err := hex.DecodeString(champs[1])
	if err != nil {
		return err
	}
	if seq < 1 || seq > int64(len(journal)) || !bytes.Equal(journal[seq-1].Empreinte, attendue) {
		fmt.Printf("ancre %d %s : absente de la chaîne, le journal a été réécrit\n", seq, court(attendue))
		os.Exit(2)
	}
	fmt.Printf("ancre %d %s : présente\n", seq, court(attendue))
	return nil
}

// Ligne : une entrée, lisible.
func Ligne(e audit.Entree) string {
	qui := e.Acteur
	if qui == "" {
		qui = "(anonyme)"
	}
	l := fmt.Sprintf("%3d  %s  %s %s %s %s", e.Seq, e.Le.Local().Format("15:04:05"),
		col(qui, 9), col(e.Geste, 21), col(e.Objet, 8), col(string(e.Decision), 11))
	if e.Motif != "" {
		l += "  « " + e.Motif + " »"
	} else if e.Quoi != "" {
		l += "  " + e.Quoi
	}
	if e.Version > 0 {
		l += fmt.Sprintf("  (v%d)", e.Version)
	}
	return strings.TrimRight(l, " ")
}

// col complète s à n lettres (et non n octets, comme %-ns : « refusé »).
func col(s string, n int) string { return s + strings.Repeat(" ", max(0, n-utf8.RuneCountInString(s))) }

func court(b []byte) string { return hex.EncodeToString(b)[:12] + "…" }
