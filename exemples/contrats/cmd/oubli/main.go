// Commande oubli : efface les données personnelles de l'assuré d'un contrat
// (chapitre VII.5). Elle réécrit la base de Contrats, puis oublie la clé du
// contrat dans le coffre : les copies scellées (le journal d'événements, les
// couvertures de Sinistres, l'IBAN des dossiers) deviennent illisibles.
//
//	oubli -contrat H-1042
//
// Lit POSTGRES_URL (la base de Contrats) et COFFRE_URL. En production, ce
// geste est celui d'un cas d'usage autorisé et audité ; ici, l'outil montre
// le mécanisme.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
)

func main() {
	numero := flag.String("contrat", "", "le contrat dont l'assuré est oublié")
	flag.Parse()
	if err := run(context.Background(), *numero); err != nil {
		fmt.Fprintln(os.Stderr, "oubli :", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, numero string) error {
	if numero == "" || os.Getenv("POSTGRES_URL") == "" || os.Getenv("COFFRE_URL") == "" {
		return errors.New("usage : POSTGRES_URL=… COFFRE_URL=… oubli -contrat NUMÉRO")
	}
	pool, err := postgres.Connect(ctx, os.Getenv("POSTGRES_URL"), 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	c, err := coffre.Ouvrir(ctx, os.Getenv("COFFRE_URL"))
	if err != nil {
		return err
	}
	defer c.Fermer()

	// La base d'abord : si l'oubli de la clé échoue, on recommence, et la
	// base est déjà vide. Dans l'autre ordre, un échec laisserait des données
	// en clair, et plus de clé pour savoir qu'il faut les effacer.
	ok, err := postgres.EffacerDonneesPersonnelles(ctx, pool, numero)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("contrat %s introuvable", numero)
	}
	fmt.Printf("contrat %s : nom, courriel et adresse de l'assuré effacés de la base de Contrats\n", numero)
	oubliee, err := c.Oublier(ctx, numero)
	if err != nil {
		return err
	}
	if oubliee {
		fmt.Printf("contrat %s : clé oubliée dans le coffre ; ses copies scellées ne se liront plus\n", numero)
	} else {
		fmt.Printf("contrat %s : pas de clé dans le coffre (déjà oubliée, ou jamais scellé)\n", numero)
	}
	return nil
}
