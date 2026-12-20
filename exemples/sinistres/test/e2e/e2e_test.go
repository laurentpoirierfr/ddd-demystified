// Package e2e teste les binaires comme ils sont déployés : compilés, lancés
// comme des processus, configurés par leurs seules variables d'environnement,
// face à un vrai PostgreSQL et un vrai Redpanda, et utilisés par leur API
// HTTP. Sauté avec go test -short.
package e2e_test

import (
	"bytes"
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

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/testenv"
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
		cmd := exec.Command("go", "build", "-o", filepath.Join(dir, b), "github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/cmd/"+b)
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

// publier publie un événement comme le fait l'outbox de Contrats : dans le
// journal contrats, clé = numéro du contrat, les attributs CloudEvents en
// en-têtes, les données JSON en corps.
func publier(t *testing.T, pub message.Publisher, typ, contrat, data string) {
	t.Helper()
	id := fmt.Sprintf("%s-%s-%d", contrat, typ, time.Now().UnixNano())
	msg := message.NewMessage(id, []byte(data))
	for k, v := range map[string]string{
		"ce_specversion": "1.0", "ce_id": id, "ce_type": typ, "ce_source": "assurance/contrats",
		"ce_subject": contrat, "content-type": "application/json",
	} {
		msg.Metadata.Set(k, v)
	}
	if err := pub.Publish(messaging.TopicContrats, msg); err != nil {
		t.Fatal(err)
	}
}

// La vie d'une couverture : les événements de Contrats arrivent au worker,
// qui la tient à jour ; l'API répond à partir d'elle.
func TestCouverture(t *testing.T) {
	dbURL := testenv.PostgresURL(t) // base vide, déjà migrée
	redpanda := testenv.RedpandaBroker(t)
	apiAddr, workerAddr := freeAddress(t), freeAddress(t)
	env := func(addr string) map[string]string {
		return map[string]string{"HTTP_ADDRESS": addr, "POSTGRES_URL": dbURL, "MESSAGING_REDPANDA_BROKERS": redpanda,
			"LOG_FORMAT": "json", "TELEMETRY_ENABLED": "false", "SHUTDOWN_TIMEOUT": "5s"}
	}
	api := start(t, "api", env(apiAddr))
	worker := start(t, "worker", env(workerAddr))
	waitReady(t, api, apiAddr)
	waitReady(t, worker, workerAddr) // le worker a créé le topic contrats
	base := "http://" + apiAddr

	if r := call(t, "GET", base+"/v1/couvertures/H-1042", ""); r.code != http.StatusNotFound {
		t.Errorf("avant la souscription : %d", r.code)
	}
	broker, err := messaging.NewRedpanda(messaging.RedpandaConfig{Brokers: []string{redpanda}, Partitions: 3, ReplicationFactor: 1}, watermill.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	defer broker.Close()
	js := broker.Publisher()
	publier(t, js, "contrat.souscrit.v1", "H-1042", `{"contrat":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},
		"bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":18000000},"effet":"2026-01-01","le":"2026-01-01T09:00:00Z",
		"garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
		{"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000}]}`)
	publier(t, js, "contrat.plafond-modifie.v1", "H-1042",
		`{"contrat":"H-1042","nature":"degat-des-eaux","ancien_centimes":200000,"nouveau_centimes":500000,"le":"2026-03-01T10:00:00Z"}`)

	var r response
	for range 300 {
		if r = call(t, "GET", base+"/v1/couvertures/H-1042", ""); r.code == http.StatusOK && r.body["version"] == 2.0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if r.code != http.StatusOK || r.body["version"] != 2.0 {
		t.Fatalf("couverture : %d %v\n%s", r.code, r.body, worker.out.String())
	}
	r = call(t, "GET", base+"/v1/couvertures/H-1042/verification?nature=degat-des-eaux&date=2026-03-10", "")
	if g, _ := r.body["garantie"].(map[string]any); r.code != http.StatusOK || r.body["couvert"] != true || g["plafond_centimes"] != 500000.0 {
		t.Errorf("vérification : %d %v", r.code, r.body)
	}
	r = call(t, "GET", base+"/v1/couvertures/H-1042/verification?nature=vol&date=2026-03-10", "")
	if r.code != http.StatusOK || r.body["couvert"] != false {
		t.Errorf("vol : %d %v", r.code, r.body)
	}
	if !strings.Contains(worker.out.String(), `"msg":"event handled"`) {
		t.Errorf("journal du worker sans « event handled »")
	}
	api.stop(t)
	worker.stop(t)
}
