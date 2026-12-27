// Package e2e teste les binaires comme ils sont déployés : compilés, lancés
// comme des processus, configurés par leurs seules variables d'environnement,
// face à un vrai PostgreSQL et un vrai Redpanda, et
// utilisés par leur API HTTP. Sauté avec go test -short.
package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/testenv"
)

// binaries contient api et worker, compilés une fois pour tous les tests.
var binaries string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "e2e-bin-")
	if err != nil {
		panic(err)
	}
	binaries = dir
	for _, b := range []string{"api", "worker"} {
		cmd := exec.Command("go", "build", "-o", filepath.Join(dir, b), "github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/cmd/"+b)
		if out, err := cmd.CombinedOutput(); err != nil {
			panic(fmt.Sprintf("build %s: %v\n%s", b, err, out))
		}
	}
	testenv.Main(m, func() { os.RemoveAll(dir) })
}

// process est un binaire lancé, avec son journal.
type process struct {
	name string
	cmd  *exec.Cmd
	out  *syncBuffer
	done chan error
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

// start lance un binaire depuis un répertoire vide : sans configs/*.yaml, seul
// l'environnement compte, comme en production.
func start(t *testing.T, name string, env map[string]string) *process {
	t.Helper()
	cmd := exec.Command(filepath.Join(binaries, name))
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

// stop envoie SIGTERM, et vérifie un arrêt propre (code 0) dans le délai.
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
	case <-time.After(30 * time.Second):
		t.Errorf("%s: pas arrêté en 30 s", p.name)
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

func waitReady(t *testing.T, p *process, addr string) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		if r, err := http.Get("http://" + addr + "/health/ready"); err == nil {
			r.Body.Close()
			if r.StatusCode == http.StatusOK {
				return
			}
		}
		select {
		case err := <-p.done:
			t.Fatalf("%s s'est arrêté : %v", p.name, err)
		case <-time.After(200 * time.Millisecond):
		}
	}
	t.Fatalf("%s pas prêt en 60 s", p.name)
}

type response struct {
	code int
	hdr  http.Header
	body map[string]any
}

func call(t *testing.T, method, url, body string) response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	res := response{code: r.StatusCode, hdr: r.Header}
	_ = json.NewDecoder(r.Body).Decode(&res.body)
	return res
}

var brokers = []struct {
	name string
	env  func(t *testing.T) map[string]string
}{
	{"redpanda", func(t *testing.T) map[string]string {
		return map[string]string{"MESSAGING_REDPANDA_BROKERS": testenv.RedpandaBroker(t)}
	}},
}

// La vie d'un contrat, de la requête HTTP au courrier du worker.
func TestVieDUnContrat(t *testing.T) {
	for _, broker := range brokers {
		t.Run(broker.name, func(t *testing.T) {
			dbURL := testenv.PostgresURL(t) // base vide, déjà migrée
			apiAddr, workerAddr := freeAddress(t), freeAddress(t)
			common := map[string]string{
				"POSTGRES_URL": dbURL, "LOG_FORMAT": "json", "TELEMETRY_ENABLED": "false", "SHUTDOWN_TIMEOUT": "5s",
				// Le parcours d'abord, sans identité ; l'autorisation est
				// vérifiée plus bas, par une seconde API.
				"AUTORISATION_ENABLED": "false",
			}
			for k, v := range broker.env(t) {
				common[k] = v
			}
			env := func(addr string) map[string]string {
				e := map[string]string{"HTTP_ADDRESS": addr}
				for k, v := range common {
					e[k] = v
				}
				return e
			}
			api := start(t, "api", env(apiAddr))
			worker := start(t, "worker", env(workerAddr))
			waitReady(t, api, apiAddr)
			waitReady(t, worker, workerAddr)
			base := "http://" + apiAddr

			// Souscrire, lire, lister.
			souscription := `{"numero":"H-1042","assure":{"nom":"Mme Martin","courriel":"martin@example.com"},
			  "bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
			  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
			    {"nature":"catastrophe-naturelle","franchise":{"fixe_centimes":38000},"plafond_centimes":14000000}]}`
			r := call(t, "POST", base+"/v1/contrats", souscription)
			if r.code != http.StatusCreated || r.body["version"] != 1.0 {
				t.Fatalf("souscription : %d %v", r.code, r.body)
			}
			if loc := r.hdr.Get("Location"); loc != "/v1/contrats/H-1042" {
				t.Errorf("Location %q", loc)
			}
			if r := call(t, "GET", base+"/v1/contrats/H-1042", ""); r.code != http.StatusOK || r.body["statut"] != "en-cours" {
				t.Errorf("lecture : %d %v", r.code, r.body)
			}
			if r := call(t, "GET", base+"/v1/contrats?limite=5", ""); r.code != http.StatusOK || len(r.body["contrats"].([]any)) != 1 {
				t.Errorf("liste : %d %v", r.code, r.body)
			}
			// Les erreurs du contrat d'API.
			if r := call(t, "POST", base+"/v1/contrats", `{"numero":"X"}`); r.code != http.StatusUnprocessableEntity || r.hdr.Get("Content-Type") != "application/problem+json" {
				t.Errorf("validation : %d %s", r.code, r.hdr.Get("Content-Type"))
			}
			// Une règle du métier, puis la résiliation, deux fois.
			if r := call(t, "DELETE", base+"/v1/contrats/H-1042/garanties/catastrophe-naturelle", ""); r.code != http.StatusConflict {
				t.Errorf("règle : %d %v", r.code, r.body)
			}
			if r := call(t, "POST", base+"/v1/contrats/H-1042/resiliation", `{"fin":"2026-12-31","motif":"e2e"}`); r.code != http.StatusOK || r.body["version"] != 2.0 {
				t.Errorf("résiliation : %d %v", r.code, r.body)
			}
			if r := call(t, "POST", base+"/v1/contrats/H-1042/resiliation", `{"fin":"2026-12-31"}`); r.code != http.StatusConflict {
				t.Errorf("seconde résiliation : %d", r.code)
			}

			// Le worker a reçu les deux événements, et écrit à l'assuré.
			sortes := attendreCourriers(t, dbURL, "H-1042", 2)
			if sortes != "contrat.resilie.v1,contrat.souscrit.v2" {
				t.Errorf("courriers : %s", sortes)
			}
			if !strings.Contains(worker.out.String(), `"msg":"event handled"`) {
				t.Errorf("journal du worker sans « event handled »")
			}

			// L'autorisation (chapitre VII.3) : une seconde API, avec la
			// configuration par défaut, et les en-têtes que pose le sidecar.
			securiseeAddr := freeAddress(t)
			envSecurisee := env(securiseeAddr)
			delete(envSecurisee, "AUTORISATION_ENABLED")
			securisee := start(t, "api", envSecurisee)
			waitReady(t, securisee, securiseeAddr)
			sb := "http://" + securiseeAddr
			autre := strings.NewReplacer("H-1042", "H-2001", "Mme Martin", "M. Durand", "martin@", "durand@").Replace(souscription)
			plafond := `{"plafond_centimes":20000000}` // 200 000 €, au-delà de la délégation
			for _, c := range []struct {
				qui, methode, url, corps string
				code                     int
			}{
				{"", "POST", sb + "/v1/contrats", autre, http.StatusForbidden},
				{"durand", "POST", sb + "/v1/contrats", autre, http.StatusForbidden},
				{"lefebvre", "POST", sb + "/v1/contrats", autre, http.StatusCreated},
				{"durand", "GET", sb + "/v1/contrats/H-2001", "", http.StatusOK},
				{"martin", "GET", sb + "/v1/contrats/H-2001", "", http.StatusNotFound},
				{"martin", "GET", sb + "/v1/contrats?limite=5", "", http.StatusOK},
				{"lefebvre", "GET", sb + "/v1/contrats?limite=5", "", http.StatusOK},
				{"durand", "PUT", sb + "/v1/contrats/H-2001/garanties/incendie/plafond", plafond, http.StatusForbidden},
				{"lefebvre", "PUT", sb + "/v1/contrats/H-2001/garanties/incendie/plafond", plafond, http.StatusForbidden},
				{"garnier", "PUT", sb + "/v1/contrats/H-2001/garanties/incendie/plafond", plafond, http.StatusOK},
				{"martin", "POST", sb + "/v1/contrats/H-2001/resiliation", `{"fin":"2026-12-31"}`, http.StatusNotFound},
				{"durand", "POST", sb + "/v1/contrats/H-2001/resiliation", `{"fin":"2026-12-31"}`, http.StatusOK},
			} {
				if r := callEn(t, c.qui, c.methode, c.url, c.corps); r.code != c.code {
					t.Errorf("%s %s %s : %d, attendu %d (%v)", c.qui, c.methode, c.url, r.code, c.code, r.body)
				}
			}
			// Un assuré ne liste que ses contrats, même s'il demande ceux d'un
			// autre (chapitre VII.7).
			r = callEn(t, "durand", "GET", sb+"/v1/contrats?courriel=martin@example.com&limite=5", "")
			if cs, _ := r.body["contrats"].([]any); r.code != http.StatusOK || len(cs) != 1 || cs[0].(map[string]any)["numero"] != "H-2001" {
				t.Errorf("M. Durand liste les contrats de Mme Martin : %d %v", r.code, r.body)
			}
			securisee.stop(t)

			api.stop(t)
			worker.stop(t)
		})
	}
}

// attendreCourriers attend n courriers pour le contrat, et renvoie leurs
// sortes, triées.
func attendreCourriers(t *testing.T, dbURL, numero string, n int) string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var sortes string
	for range 300 {
		err := conn.QueryRow(ctx, `SELECT coalesce(string_agg(sorte, ',' ORDER BY sorte), '') FROM courriers WHERE numero = $1`, numero).Scan(&sortes)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(sortes, ",")+1 == n && sortes != "" {
			return sortes
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("%s : courriers %q après 30 s", numero, sortes)
	return ""
}

// Les personnes du realm assurance, telles que le sidecar les présente.
var personnes = map[string]struct{ courriel, roles string }{
	"martin":   {"martin@example.com", "assure"},
	"durand":   {"durand@example.com", "assure"},
	"lefebvre": {"lefebvre@example.com", "gestionnaire"},
	"garnier":  {"garnier@example.com", "gestionnaire-senior,gestionnaire"},
}

// callEn appelle comme la personne qui (vide : anonyme), avec les en-têtes
// d'identité que pose le sidecar.
func callEn(t *testing.T, qui, method, url, body string) response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if p, ok := personnes[qui]; ok {
		req.Header.Set("X-Forwarded-User", "sub-"+qui)
		req.Header.Set("X-Forwarded-Preferred-Username", qui)
		req.Header.Set("X-Forwarded-Email", p.courriel)
		req.Header.Set("X-Forwarded-Groups", p.roles)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	res := response{code: r.StatusCode, hdr: r.Header}
	_ = json.NewDecoder(r.Body).Decode(&res.body)
	return res
}
