// Command api expose l'API HTTP des contrats. Il porte aussi le relais
// de l'outbox, qui publie les événements dans le journal Redpanda.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/httpapi"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/tarif"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/config"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/health"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/httpmw"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/logger"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/telemetry"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/platform/version"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

// outboxPollInterval est le délai entre deux lectures de l'outbox : la latence
// maximale entre l'enregistrement d'un événement et sa publication.
const outboxPollInterval = 200 * time.Millisecond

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
		return migrer(ctx, cfg.Postgres.URL, log)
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
		if err := migrer(ctx, cfg.Postgres.URL, log); err != nil {
			return err
		}
	}
	pool, err := postgres.Connect(ctx, cfg.Postgres.URL, cfg.Postgres.MaxConns)
	if err != nil {
		return err
	}
	defer pool.Close()

	// La messagerie : les événements sont écrits dans l'outbox, avec les
	// données, puis le forwarder les publie dans Redpanda.
	wmLogger := watermill.NewSlogLogger(log.With("component", "watermill"))
	broker, err := messaging.NewBroker(messaging.OptionsFrom(cfg), wmLogger)
	if err != nil {
		return err
	}
	defer broker.Close()
	forwarder, err := messaging.Forwarder(pool, broker.Publisher(), wmLogger, outboxPollInterval)
	if err != nil {
		return err
	}

	// Le coffre (chapitre VII.5) : les données personnelles des événements
	// sont scellées avec la clé du contrat, pour pouvoir les effacer d'un
	// journal qui ne se réécrit pas.
	var options []messaging.Option
	if cfg.Coffre.URL != "" {
		c, err := coffre.Ouvrir(ctx, cfg.Coffre.URL)
		if err != nil {
			return err
		}
		defer c.Fermer()
		options = append(options, messaging.AvecCoffre(c))
	} else {
		log.Warn("coffre disabled: personal data published in clear")
	}
	// La signature (chapitre VII.6) : les consommateurs savent que
	// l'événement vient de Contrats, et qu'il n'a pas changé.
	if cfg.Signature.Cle != "" {
		s, err := messaging.NouveauSignataire(cfg.Signature.Cle)
		if err != nil {
			return err
		}
		options = append(options, messaging.AvecSignature(s))
	} else {
		log.Warn("signature disabled: events published unsigned")
	}
	uow := postgres.NewUnitOfWork(pool, func(tx pgx.Tx) app.Outbox { return messaging.NewOutbox(tx, wmLogger, options...) }).AvecAudit()
	contrats := app.NewContratService(uow, time.Now)
	if cfg.Autorisation.Enabled {
		contrats.ExigerAutorisation()
	} else {
		log.Warn("autorisation disabled: every caller may do anything")
	}

	h := health.New(2 * time.Second)
	h.Add("postgres", pool.Ping)
	h.Add(broker.Name(), broker.Check)
	mux := http.NewServeMux()
	h.Register(mux)
	api := httpapi.New(mux, contrats, log)
	// La tarification (chapitre V.9) : le devis est ouvert à l'anonyme ; les
	// grilles de référence sont publiées avec les migrations (migrer).
	devis := app.NewDevisService(uow, time.Now, nouvelIDDevis)
	if cfg.Autorisation.Enabled {
		devis.ExigerAutorisation()
	}
	httpapi.EnregistrerDevis(api, devis, log)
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
		// L'API accepte des commandes même si le broker est indisponible : les
		// événements attendent dans l'outbox, et le forwarder attend la
		// topologie (streams ou topics).
		runner.Component{Name: forwarder.Name, Run: func(ctx context.Context) error {
			err := messaging.WaitForTopology(ctx, broker, 2*time.Second, func(err error) {
				log.WarnContext(ctx, "waiting for the broker", "broker", broker.Name(), "err", err)
			})
			if err != nil {
				return nil // annulé pendant l'attente : arrêt normal
			}
			return forwarder.Run(ctx)
		}},
	)
}

// configOptions lit les options de la ligne de commande : le fichier désigné
// par -config ou CONFIG_FILE (obligatoire alors), sinon configs/api.yaml s'il
// existe ; -print-config affiche la configuration effective, sans démarrer ;
func nouvelIDDevis() string { return uuid.Must(uuid.NewV7()).String() }

// migrer applique les migrations, puis publie les grilles de tarif de
// référence si la base n'en a aucune (chapitre V.9) : ce sont des données de
// référence, écrites par le compte propriétaire du schéma, comme le schéma.
func migrer(ctx context.Context, url string, log *slog.Logger) error {
	v, err := postgres.Migrate(url)
	if err != nil {
		return err
	}
	log.Info("database migrated", "schema_version", v)
	pool, err := postgres.Connect(ctx, url, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	n, err := app.NewDevisService(postgres.NewUnitOfWork(pool, nil), time.Now, nouvelIDDevis).Amorcer(ctx, tarif.Reference())
	if err != nil {
		return fmt.Errorf("grilles de référence : %w", err)
	}
	if n > 0 {
		log.Info("grilles de référence publiées", "nombre", n)
	}
	return nil
}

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
