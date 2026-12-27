// Package e2e teste le BFF comme il est déployé : compilé, lancé comme un
// processus, configuré par ses seules variables d'environnement, face à deux
// doublures de Contrats et de Sinistres (des serveurs HTTP du test, qui
// répondent comme eux). Le parcours face aux vrais services est celui des
// démonstrations du chapitre VI.1. Sauté avec go test -short.
package e2e_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var binaries string

func TestMain(m *testing.M) {
	flag.Parse() // testing.Short() lit les options de la ligne de commande
	code := func() int {
		if testing.Short() {
			return m.Run()
		}
		dir, err := os.MkdirTemp("", "bff-e2e-")
		if err != nil {
			panic(err)
		}
		defer os.RemoveAll(dir)
		binaries = dir
		for _, b := range []string{"bff"} {
			out, err := exec.Command("go", "build", "-o", filepath.Join(dir, b), "github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/cmd/"+b).CombinedOutput()
			if err != nil {
				panic(fmt.Sprintf("build %s: %v\n%s", b, err, out))
			}
		}
		return m.Run()
	}()
	os.Exit(code)
}

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

type process struct {
	name string
	cmd  *exec.Cmd
	out  *syncBuffer
	done chan error
}

// start lance un binaire depuis un répertoire vide : sans configs/bff.yaml,
// seul l'environnement compte, comme en production.
func start(t *testing.T, name string, env map[string]string, args ...string) *process {
	t.Helper()
	cmd := exec.Command(filepath.Join(binaries, name), args...)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME")}
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	p := &process{name: name, cmd: cmd, out: &syncBuffer{}, done: make(chan error, 1)}
	cmd.Stdout, cmd.Stderr = p.out, p.out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { p.done <- cmd.Wait() }()
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			<-p.done
		}
		if t.Failed() {
			t.Logf("journal de %s :\n%s", name, p.out.String())
		}
	})
	return p
}

func (p *process) stop(t *testing.T) {
	t.Helper()
	// Le client HTTP du test peut garder une connexion ouverte qui n'a
	// encore porté aucune requête : le transport en compose une d'avance,
	// puis réutilise une connexion libérée entre-temps. Le serveur la voit
	// « nouvelle », et Shutdown ne ferme une telle connexion qu'au bout de
	// 5 s, le délai même de l'arrêt : l'arrêt échouerait. Le test en a fini
	// avec ce serveur ; il ferme ses connexions inactives.
	http.DefaultClient.CloseIdleConnections()
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-p.done:
		if err != nil {
			t.Errorf("%s: arrêt en erreur : %v", p.name, err)
		}
	case <-time.After(20 * time.Second):
		t.Errorf("%s: pas arrêté en 20 s", p.name)
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

func waitHTTP(t *testing.T, p *process, url string) {
	t.Helper()
	for range 200 {
		if r, err := http.Get(url); err == nil {
			r.Body.Close()
			if r.StatusCode < 500 {
				return
			}
		}
		select {
		case err := <-p.done:
			t.Fatalf("%s s'est arrêté : %v", p.name, err)
		case <-time.After(50 * time.Millisecond):
		}
	}
	t.Fatalf("%s ne répond pas : %s", p.name, url)
}

type response struct {
	code int
	hdr  http.Header
	body []byte
}

func (r response) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.body, &m); err != nil {
		t.Fatalf("%v : %s", err, r.body)
	}
	return m
}

func call(t *testing.T, method, url, body string) response {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var b bytes.Buffer
	_, _ = b.ReadFrom(r.Body)
	return response{code: r.StatusCode, hdr: r.Header, body: b.Bytes()}
}

// doublure est un backend du test, qu'on peut faire tomber en panne.
type doublure struct {
	srv    *httptest.Server
	panne  atomic.Bool
	recues atomic.Int32
}

func doubler(t *testing.T, h http.HandlerFunc) *doublure {
	d := &doublure{}
	d.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.recues.Add(1)
		if d.panne.Load() {
			http.Error(w, "panne", http.StatusServiceUnavailable)
			return
		}
		h(w, r)
	}))
	t.Cleanup(d.srv.Close)
	return d
}

func repondre(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

func TestBFF(t *testing.T) {
	if testing.Short() {
		t.Skip("compile et lance le binaire")
	}
	contrats := doubler(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/contrats/H-1042" {
			repondre(w, 404, `{"status":404}`)
			return
		}
		repondre(w, 200, `{"numero":"H-1042","assure":{"nom":"Mme Martin","courriel":"martin@example.com"},
			"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01","statut":"en-cours",
			"garanties":[{"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000}],"version":1}`)
	})
	sinistres := doubler(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/v1/sinistres":
			repondre(w, 200, `{"items":[{"numero":"S-000001","nature":"degat-des-eaux","survenu_le":"2026-03-14","etat":"en_expertise",
				"iban":"FR76 **** **** 0189","escalade":true,"historique":[{"le":"2026-03-16T09:00:00Z","quoi":"déclaration"}]}]}`)
		case r.Method == "POST" && r.URL.Path == "/v1/sinistres":
			repondre(w, 201, `{"numero":"S-000002","nature":"degat-des-eaux","survenu_le":"2026-03-18","etat":"en_expertise","historique":[]}`)
		default:
			repondre(w, 404, `{"status":404}`)
		}
	})
	bffAddr := freeAddress(t)
	bff := start(t, "bff", map[string]string{
		"HTTP_ADDRESS":             bffAddr,
		"ROUTES_CONTRATS_PREFIX":   "/api/contrats",
		"ROUTES_CONTRATS_TARGET":   contrats.srv.URL + "/v1/contrats",
		"ROUTES_CONTRATS_METHODS":  "GET",
		"ROUTES_CONTRATS_TIMEOUT":  "500ms",
		"ROUTES_SINISTRES_PREFIX":  "/api/sinistres",
		"ROUTES_SINISTRES_TARGET":  sinistres.srv.URL + "/v1/sinistres",
		"ROUTES_SINISTRES_TIMEOUT": "500ms",
		"TELEMETRY_ENABLED":        "false",
		"SHUTDOWN_TIMEOUT":         "5s",
	})
	waitHTTP(t, bff, "http://"+bffAddr+"/health/ready")
	base := "http://" + bffAddr

	t.Run("proxy", func(t *testing.T) {
		if r := call(t, "GET", base+"/api/contrats/H-1042", ""); r.code != 200 || r.json(t)["numero"] != "H-1042" {
			t.Errorf("lecture du contrat : %d %s", r.code, r.body)
		}
		avant := contrats.recues.Load()
		if r := call(t, "POST", base+"/api/contrats/H-1042/resiliation", `{}`); r.code != 405 || r.hdr.Get("Allow") != "GET" {
			t.Errorf("résiliation depuis l'espace assuré : %d %s", r.code, r.body)
		}
		avant2 := sinistres.recues.Load()
		if r := call(t, "POST", base+"/api/sinistres/S-000001/expertise", `{"dommages_centimes":1}`); r.code != 404 {
			t.Errorf("expertise depuis l'espace assuré : %d %s", r.code, r.body)
		}
		if contrats.recues.Load() != avant || sinistres.recues.Load() != avant2 {
			t.Error("une requête refusée a atteint un backend")
		}
	})

	t.Run("composition", func(t *testing.T) {
		r := call(t, "GET", base+"/api/espace/H-1042", "")
		if e := r.json(t); r.code != 200 || e["partial"] != false || len(e["sinistres"].([]any)) != 1 ||
			strings.Contains(string(r.body), "escalade") || strings.Contains(string(r.body), "courriel") {
			t.Errorf("espace : %d %s", r.code, r.body)
		}
		r = call(t, "POST", base+"/api/espace/H-1042/sinistres", `{"nature":"degat-des-eaux","survenu_le":"2026-03-18","iban":"FR76 3000 6000 0112 3456 7890 189"}`)
		if r.code != 201 || r.json(t)["numero"] != "S-000002" {
			t.Errorf("déclaration : %d %s", r.code, r.body)
		}
	})

	t.Run("frontend", func(t *testing.T) {
		if _, err := os.Stat("../../frontend/dist/index.html"); err != nil {
			t.Skip("frontend non construit (make web) : le binaire sert la page d'avertissement")
		}
		r := call(t, "GET", base+"/contrats/H-1042", "")
		if r.code != 200 || !strings.Contains(string(r.body), `<div id="root">`) || r.hdr.Get("Content-Security-Policy") == "" {
			t.Errorf("lien direct : %d %v", r.code, r.hdr)
		}
	})

	t.Run("pannes", func(t *testing.T) {
		sinistres.panne.Store(true)
		r := call(t, "GET", base+"/api/espace/H-1042", "")
		if e := r.json(t); r.code != 200 || e["partial"] != true || e["sinistres"] != nil {
			t.Errorf("espace sans Sinistres : %d %s", r.code, r.body)
		}
		contrats.panne.Store(true)
		if r := call(t, "GET", base+"/api/espace/H-1042", ""); r.code != http.StatusBadGateway || strings.Contains(string(r.body), "127.0.0.1") {
			t.Errorf("espace sans Contrats : %d %s", r.code, r.body)
		}
	})

	bff.stop(t)
}
