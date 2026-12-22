// Command api expose l'API HTTP du contexte Sinistres : les couvertures des
// contrats, en lecture seule.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/config"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/health"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/httpmw"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/logger"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/telemetry"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

// run assemble et lance le binaire ; les tests l'appellent avec leurs propres
// arguments.
func run(ctx context.Context, args []string, out io.Writer) error {
	opts, printConfig, migrateOnly, err := configOptions(args)
	if err != nil {
		return err
	}
	if printConfig {
		text, err := config.Explain(opts)
		fmt.Fprint(out, text)
		return err
	}
	cfg, err := config.Load(opts)
	if err != nil {
		return err
	}
	log := logger.New(out, cfg.Log.Format, cfg.Log.SlogLevel(), cfg.Service.Name, version.Version)
	log.Info("configuration", "http", cfg.HTTP.Address, "postgres", cfg.Postgres.Redacted())
	// -migrate : les migrations seules, par le compte propriétaire du schéma
	// (le conteneur d'initialisation du pod, chapitre VIII.3) ; le service
	// démarre ensuite avec un compte qui n'a que les droits sur les données.
	if migrateOnly {
		v, err := postgres.Migrate(cfg.Postgres.URL)
		if err != nil {
			return err
		}
		log.Info("database migrated", "schema_version", v)
		return nil
	}

	// La télémétrie d'abord : les connexions créées ensuite (PostgreSQL)
	// utilisent son fournisseur de traces.
	shutdownTelemetry, err := telemetry.Setup(ctx, telemetry.Options{
		Enabled: cfg.Telemetry.Enabled, Endpoint: cfg.Telemetry.Endpoint, SampleRatio: cfg.Telemetry.SampleRatio,
		Service: cfg.Service.Name, Version: version.Version,
	})
	if err != nil {
		return err
	}
	defer func() {
		// Les dernières traces partent à l'arrêt, dans un délai borné.
		flush, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := shutdownTelemetry(flush); err != nil {
			log.Warn("telemetry shutdown", "err", err)
		}
	}()

	if cfg.Postgres.AutoMigrate {
		v, err := postgres.Migrate(cfg.Postgres.URL)
		if err != nil {
			return err
		}
		log.Info("database migrated", "schema_version", v)
	}
	pool, err := postgres.Connect(ctx, cfg.Postgres.URL, cfg.Postgres.MaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	// L'API lit les couvertures, que le worker tient à jour, et conduit les
	// sinistres. Les commandes pour Indemnisation partent dans l'outbox, dans
	// la transaction du sinistre ; c'est le worker qui les relaie vers NATS.
	// Les événements des sinistres partent de même dans l'outbox du journal.
	// L'API ne parle à aucun broker : elle répond même si Contrats, Redpanda
	// et NATS sont arrêtés. Le tableau de bord est lu dans son modèle de
	// lecture, que le worker tient à jour.
	wmLogger := watermill.NewSlogLogger(log.With("component", "watermill"))
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, wmLogger) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, wmLogger) },
	}).AvecAudit()
	// Le coffre (chapitre VII.5) : les données personnelles sont scellées
	// en base avec la clé du contrat.
	if cfg.Coffre.URL != "" {
		c, err := coffre.Ouvrir(ctx, cfg.Coffre.URL)
		if err != nil {
			return err
		}
		defer c.Fermer()
		uow.AvecCoffre(c)
	} else {
		log.Warn("coffre disabled: personal data stored in clear")
	}
	couvertures := app.NewCouvertureService(uow)
	sinistres := app.NewSinistreService(uow, time.Now)
	var apiOpts []httpapi.Option
	if cfg.Autorisation.Enabled {
		sinistres.ExigerAutorisation()
		apiOpts = append(apiOpts, httpapi.AvecAutorisation())
	} else {
		log.Warn("autorisation disabled: every caller may do anything")
	}

	h := health.New(2 * time.Second)
	h.Add("postgres", pool.Ping)
	mux := http.NewServeMux()
	h.Register(mux)
	httpapi.New(mux, couvertures, sinistres, postgres.NewTableau(pool), log, apiOpts...)
	// Route nomme chaque span par sa route : il se place juste devant mux.
	var handler = httpmw.Route(mux)
	if cfg.Autorisation.Enabled {
		handler = httpapi.Identite(handler)
	}

	srv := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           httpmw.Chain(handler, httpmw.RequestID, httpmw.Tracing, httpmw.AccessLog(log), httpmw.Recover(log)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	return runner.Run(ctx, log,
		runner.HTTPServer(srv, cfg.Shutdown.Timeout, h.ShuttingDown),
	)
}

// configOptions lit les options de la ligne de commande : le fichier désigné
// par -config ou CONFIG_FILE (obligatoire alors), sinon configs/api.yaml s'il
// existe ; -print-config affiche la configuration effective, sans démarrer ;
// -migrate applique les migrations, sans démarrer.
func configOptions(args []string) (opts config.Options, printConfig, migrateOnly bool, err error) {
	fs := flag.NewFlagSet("api", flag.ContinueOnError)
	file := fs.String("config", os.Getenv("CONFIG_FILE"), "YAML configuration file")
	printFlag := fs.Bool("print-config", false, "print the effective configuration and the source of each value, then exit")
	migrateFlag := fs.Bool("migrate", false, "apply the database migrations, then exit")
	if err := fs.Parse(args); err != nil {
		return config.Options{}, false, false, err
	}
	opts = config.Options{
		File:         *file,
		FileRequired: *file != "",
		Defaults:     config.APIDefaults,
	}
	if opts.File == "" {
		opts.File = "configs/api.yaml"
	}
	return opts, *printFlag, *migrateFlag, nil
}
