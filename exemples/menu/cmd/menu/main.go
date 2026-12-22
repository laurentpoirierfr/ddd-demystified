// Commande menu : le service du menu (chapitre VII.7). Il applique ses
// migrations au démarrage : changer le menu, c'est livrer une migration.
//
// Variables d'environnement :
//
//	HTTP_ADDRESS      adresse d'écoute (:8080)
//	POSTGRES_URL      la base du menu (obligatoire)
//	AUTH_ISSUER       l'émetteur des jetons, https://idp/realms/assurance (obligatoire)
//	AUTH_AUDIENCE     le destinataire attendu dans les jetons (menu)
//	AUTH_ROLES_CLAIM  la revendication qui porte les rôles (groups)
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/jeton"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/menu/internal/postgres"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("menu stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	url, issuer := os.Getenv("POSTGRES_URL"), os.Getenv("AUTH_ISSUER")
	if url == "" || issuer == "" {
		return errors.New("POSTGRES_URL and AUTH_ISSUER are required")
	}
	version, err := postgres.Migrate(url)
	if err != nil {
		return err
	}
	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pool.Close()
	lecteur, err := jeton.Nouveau(ctx, issuer, cmp.Or(os.Getenv("AUTH_AUDIENCE"), "menu"),
		cmp.Or(os.Getenv("AUTH_ROLES_CLAIM"), "groups"), time.Minute)
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	httpapi.New(mux, postgres.NewEntrees(pool), lecteur, log)
	srv := &http.Server{Addr: cmp.Or(os.Getenv("HTTP_ADDRESS"), ":8080"), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Info("menu ready", "http", srv.Addr, "schema", version, "issuer", issuer)
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
