// Command bff est le Backend For Frontend : il sert l'application React
// embarquée, relaie les appels /api/… vers les backends selon sa table de
// routage, et agrège pour l'interface ce qui demande plusieurs appels.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/frontend"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/auth"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/compose"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/config"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/health"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/httpmw"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/logger"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/runner"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/telemetry"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/version"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/proxy"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/web"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "bff:", err)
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
	log.Info("configuration", "http", cfg.HTTP.Address, "routes", len(cfg.Routes))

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

	h := health.New(2 * time.Second)
	mux := http.NewServeMux()
	h.Register(mux)

	routes, err := proxyRoutes(cfg)
	if err != nil {
		return err
	}
	transport := proxy.Transport()
	// La connexion (chapitre VII.2) : sans elle, les API sont ouvertes à tous.
	var protect func(http.Handler) http.Handler
	if cfg.Auth.Enabled {
		// Les sessions : en mémoire, ou dans Valkey pour plusieurs copies du
		// BFF (chapitre VIII.3), qui doit répondre pour que le BFF soit prêt.
		var store auth.Store
		if cfg.Auth.StoreURL != "" {
			v, err := auth.NewValkeyStore(cfg.Auth.StoreURL)
			if err != nil {
				return err
			}
			defer v.Close()
			h.Add("sessions", v.Ping)
			store = v
			log.Info("sessions", "store", "valkey")
		}
		a, err := auth.New(ctx, auth.Options{
			Issuer: cfg.Auth.Issuer, ClientID: cfg.Auth.ClientID, ClientSecret: cfg.Auth.ClientSecret,
			RedirectURL: cfg.Auth.RedirectURL, Scopes: cfg.Auth.Scopes, CookieSecure: cfg.Auth.CookieSecure,
			SessionTTL: cfg.Auth.SessionTTL, Sensitive: cfg.Auth.Sensitive, Recent: cfg.Auth.Recent,
			Anonymous: anonymousPrefixes(cfg), Store: store, Log: log,
		})
		if err != nil {
			return err
		}
		a.Register(mux)
		protect = a.Protect
		transport = auth.Transport(transport)
		log.Info("authentication", "issuer", cfg.Auth.Issuer, "client", cfg.Auth.ClientID)
	} else {
		log.Warn("authentication disabled: /api/ is open to anyone")
	}
	proxy.Register(mux, routes, proxy.Options{MaxBodyBytes: cfg.Proxy.MaxBodyBytes, Transport: transport, Log: log})
	for _, r := range routes {
		log.Info("route", "name", r.Name, "prefix", r.Prefix, "target", r.Target.Redacted(), "timeout", r.Timeout)
	}
	// Les API de l'espace assuré appellent les backends des routes contrats
	// et sinistres ; sans elles, il n'y a rien à composer.
	if contrats, sinistres, ok := composeBackends(routes); ok {
		compose.New(contrats, sinistres, transport, log).Register(mux)
		log.Info("composition", "endpoints", "GET /api/espace/{contrat}, POST /api/espace/{contrat}/sinistres")
	} else {
		log.Warn("composition disabled: routes contrats and sinistres are required")
	}

	// L'application React embarquée : tout ce qui n'est ni /api/, ni une sonde.
	app, err := web.Handler(frontend.Dist(), web.Options{CSP: cfg.Web.CSP})
	if err != nil {
		return err
	}
	mux.Handle("/", app)

	// Route nomme chaque span par sa route : il se place juste devant mux.
	var handler = httpmw.Route(mux)
	if protect != nil {
		handler = protect(handler)
	}
	srv := &http.Server{
		Addr:              cfg.HTTP.Address,
		Handler:           httpmw.Chain(handler, httpmw.RequestID, httpmw.Tracing, httpmw.AccessLog(log), httpmw.Recover(log)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second, // au-delà du plus long délai d'un backend
		IdleTimeout:       2 * time.Minute,
	}
	return runner.Run(ctx, log, runner.HTTPServer(srv, cfg.Shutdown.Timeout, h.ShuttingDown))
}

// proxyRoutes traduit la table de routage de la configuration.
func proxyRoutes(cfg config.Config) ([]proxy.Route, error) {
	var routes []proxy.Route
	for _, name := range config.RouteNames(cfg.Routes) {
		r := cfg.Routes[name]
		target, err := url.Parse(r.Target)
		if err != nil {
			return nil, fmt.Errorf("routes.%s.target: %w", name, err)
		}
		routes = append(routes, proxy.Route{Name: name, Prefix: r.Prefix, Target: target, Timeout: r.Timeout, Methods: r.Methods})
	}
	return routes, nil
}

// anonymousPrefixes rend les préfixes des routes ouvertes sans session.
func anonymousPrefixes(cfg config.Config) []string {
	var ps []string
	for _, name := range config.RouteNames(cfg.Routes) {
		if r := cfg.Routes[name]; r.Anonymous {
			ps = append(ps, r.Prefix)
		}
	}
	return ps
}

// composeBackends trouve les backends des routes contrats et sinistres.
func composeBackends(routes []proxy.Route) (contrats, sinistres compose.Backend, ok bool) {
	found := map[string]compose.Backend{}
	for _, r := range routes {
		found[r.Name] = compose.Backend{Name: r.Name, URL: r.Target, Timeout: r.Timeout}
	}
	contrats, okC := found["contrats"]
	sinistres, okS := found["sinistres"]
	return contrats, sinistres, okC && okS
}

// configOptions lit les options de la ligne de commande : le fichier désigné
// par -config ou CONFIG_FILE (obligatoire alors), sinon configs/bff.yaml s'il
// existe ; -print-config affiche la configuration effective, sans démarrer.
func configOptions(args []string) (config.Options, bool, error) {
	fs := flag.NewFlagSet("bff", flag.ContinueOnError)
	file := fs.String("config", os.Getenv("CONFIG_FILE"), "YAML configuration file")
	printConfig := fs.Bool("print-config", false, "print the effective configuration and the source of each value, then exit")
	if err := fs.Parse(args); err != nil {
		return config.Options{}, false, err
	}
	opts := config.Options{File: *file, FileRequired: *file != ""}
	if opts.File == "" {
		opts.File = "configs/bff.yaml"
	}
	return opts, *printConfig, nil
}
