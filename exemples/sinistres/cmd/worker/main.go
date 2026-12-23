// Command worker lit le journal des événements du contexte Contrats dans
// Redpanda, et tient les couvertures à jour. Il conduit aussi la saga
// d'indemnisation en arrière-plan : il relaie vers NATS les commandes de
// l'outbox, applique les réponses d'Indemnisation, et fait échoir les
// échéances. Il expose seulement ses sondes de santé en HTTP.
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
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/coffre"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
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
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

// run assemble et lance le binaire ; les tests l'appellent avec leurs propres
// arguments.
func run(ctx context.Context, args []string, out io.Writer) error {
	opts, printConfig, err := configOptions(args)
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

	wmLogger := watermill.NewSlogLogger(log.With("component", "watermill"))
	uow := postgres.NewUnitOfWork(pool, postgres.Sorties{
		Outbox:  func(tx pgx.Tx) app.Outbox { return commandes.NewOutbox(tx, wmLogger) },
		Journal: func(tx pgx.Tx) app.Journal { return messaging.NewJournal(tx, wmLogger) },
	})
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
	sinistres := app.NewSinistreService(uow, time.Now)
	// Une résiliation reçue de Contrats revoit, dans la même transaction, les
	// sinistres du contrat : c'est là que commencent les compensations.
	couvertures := app.NewCouvertureService(uow, sinistres.PolitiqueResiliation())
	broker, err := messaging.NewBroker(messaging.OptionsFrom(cfg), wmLogger)
	if err != nil {
		return err
	}
	defer broker.Close()
	// Valider à l'entrée (chapitre VII.6) : seuls les événements signés par
	// Contrats sont appliqués.
	var verifieur *messaging.Verifieur
	if len(cfg.Signature.Contrats) > 0 {
		if verifieur, err = messaging.NouveauVerifieur(cfg.Signature.Contrats); err != nil {
			return err
		}
	} else {
		log.Warn("signature check disabled: unsigned events from Contrats accepted")
	}
	consumer, err := messaging.Consumer(broker, couvertures, log, wmLogger,
		messaging.ConsumerConfig{
			Verifieur:     verifieur,
			Name:          app.ConsommateurCouvertures,
			MaxDeliveries: cfg.Consumer.MaxDeliveries,
			AckWait:       cfg.Consumer.AckWait,
			Retries:       cfg.Consumer.Retries,
			RetryInterval: cfg.Consumer.RetryInterval,
			Backoff:       cfg.Consumer.Backoff,
		})
	if err != nil {
		return err
	}

	// Le journal des sinistres : l'outbox relayée vers Redpanda, et les deux
	// projections qui le lisent, chacune dans son groupe.
	journal, err := messaging.JournalForwarder(pool, broker.Publisher(), wmLogger, cfg.Saga.OutboxPollInterval)
	if err != nil {
		return err
	}
	projection := func(nom string, p app.Projection) (runner.Component, error) {
		return messaging.ProjectionConsumer(broker, p, log, wmLogger, messaging.ConsumerConfig{
			Name: nom, MaxDeliveries: cfg.Consumer.MaxDeliveries, AckWait: cfg.Consumer.AckWait, Retries: cfg.Consumer.Retries,
			RetryInterval: cfg.Consumer.RetryInterval, Backoff: cfg.Consumer.Backoff,
		})
	}
	tableau, err := projection(app.ConsommateurTableau, postgres.NewTableau(pool))
	if err != nil {
		return err
	}
	delais, err := projection(app.ConsommateurDelais, postgres.NewDelaisExpertise(pool))
	if err != nil {
		return err
	}

	// La messagerie de la saga : NATS JetStream.
	nc, err := commandes.Connect(cfg.Messaging.NATS.URL, cfg.Service.Name)
	if err != nil {
		return err
	}
	defer nc.Close()
	natsPub, err := commandes.NewPublisher(nc, wmLogger)
	if err != nil {
		return err
	}
	forwarder, err := commandes.Forwarder(pool, natsPub, wmLogger, cfg.Saga.OutboxPollInterval)
	if err != nil {
		return err
	}
	reponses, err := commandes.Consumer(nc, sinistres, log, wmLogger, commandes.ConsumerConfig{
		MaxDeliveries: cfg.Consumer.MaxDeliveries, AckWait: cfg.Consumer.AckWait, Retries: cfg.Consumer.Retries,
		RetryInterval: cfg.Consumer.RetryInterval, Backoff: cfg.Consumer.Backoff, EnVol: cfg.Saga.EnVol,
	})
	if err != nil {
		return err
	}

	h := health.New(2 * time.Second)
	h.Add("postgres", pool.Ping)
	h.Add(broker.Name(), broker.Check)
	h.Add("nats", commandes.Check(nc))
	mux := http.NewServeMux()
	h.Register(mux)
	srv := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           httpmw.Chain(httpmw.Route(mux), httpmw.RequestID, httpmw.Tracing, httpmw.AccessLog(log), httpmw.Recover(log)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return runner.Run(ctx, log,
		runner.HTTPServer(srv, cfg.Shutdown.Timeout, h.ShuttingDown),
		consumer, journal, tableau, delais, forwarder, reponses, echeancier(sinistres, cfg.Saga.EcheancierInterval, log),
		scelleur(pool, log),
	)
}

// echeancier fait échoir, à intervalle régulier, les échéances arrivées à
// terme. Plusieurs workers peuvent tourner ensemble : chaque échéance est
// réservée par celui qui la traite.
func echeancier(s *app.SinistreService, every time.Duration, log *slog.Logger) runner.Component {
	return runner.Component{Name: "echeancier", Run: func(ctx context.Context) error {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			n, err := s.Echoir(ctx)
			if err != nil && ctx.Err() == nil {
				log.WarnContext(ctx, "echeancier", "err", err)
			} else if n > 0 {
				log.InfoContext(ctx, "echeances", "traitees", n)
			}
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
			}
		}
	}}
}

// scelleur enchaîne au journal d'audit, toutes les 250 ms, les entrées
// mises en attente par les gestes (chapitre VIII.9) : un verrou de la tête
// par lot, et non par geste. Un lot plein est suivi d'un autre sans
// attendre.
func scelleur(pool *pgxpool.Pool, log *slog.Logger) runner.Component {
	return runner.Component{Name: "scelleur", Run: func(ctx context.Context) error {
		t := time.NewTicker(250 * time.Millisecond)
		defer t.Stop()
		for {
			n, err := postgres.ScellerAudit(ctx, pool, 1000)
			if err != nil && ctx.Err() == nil {
				log.WarnContext(ctx, "scelleur", "err", err)
			}
			if n == 1000 {
				continue
			}
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
			}
		}
	}}
}

// configOptions lit les options de la ligne de commande : le fichier désigné
// par -config ou CONFIG_FILE (obligatoire alors), sinon configs/worker.yaml s'il
// existe ; -print-config affiche la configuration effective, sans démarrer.
func configOptions(args []string) (config.Options, bool, error) {
	fs := flag.NewFlagSet("worker", flag.ContinueOnError)
	file := fs.String("config", os.Getenv("CONFIG_FILE"), "YAML configuration file")
	printConfig := fs.Bool("print-config", false, "print the effective configuration and the source of each value, then exit")
	if err := fs.Parse(args); err != nil {
		return config.Options{}, false, err
	}
	opts := config.Options{
		File:         *file,
		FileRequired: *file != "",
		Defaults:     config.WorkerDefaults,
	}
	if opts.File == "" {
		opts.File = "configs/worker.yaml"
	}
	return opts, *printConfig, nil
}
