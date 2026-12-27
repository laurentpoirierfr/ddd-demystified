// Package e2e teste les binaires comme ils sont déployés : compilés, lancés
// comme des processus, configurés par leurs seules variables d'environnement,
// face à un vrai PostgreSQL et un vrai Redpanda, et utilisés par leur API
// HTTP. Sauté avec go test -short.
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

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/commandes"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/messaging"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/app/audit"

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
	natsURL := testenv.NATSURL(t)
	apiAddr, workerAddr := freeAddress(t), freeAddress(t)
	env := func(addr string) map[string]string {
		return map[string]string{"HTTP_ADDRESS": addr, "POSTGRES_URL": dbURL, "MESSAGING_REDPANDA_BROKERS": redpanda,
			"MESSAGING_NATS_URL": natsURL,
			"LOG_FORMAT":         "json", "TELEMETRY_ENABLED": "false", "SHUTDOWN_TIMEOUT": "5s",
			// La saga d'abord, sans identité (parties V et VI) ; l'autorisation
			// est vérifiée plus bas, par une seconde API.
			"AUTORISATION_ENABLED": "false"}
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

	// La saga : un sinistre déclaré et expertisé ; la commande de règlement
	// part par NATS, le test joue Indemnisation et répond.
	r = call(t, "POST", base+"/v1/sinistres", `{"contrat":"H-1042","nature":"degat-des-eaux","survenu_le":"2026-03-10","iban":"FR76 3000 6000 0112 3456 7890 189"}`)
	if r.code != http.StatusCreated || r.body["etat"] != "en_expertise" {
		t.Fatalf("déclaration : %d %v", r.code, r.body)
	}
	numero := r.body["numero"].(string)
	if r = call(t, "POST", base+"/v1/sinistres/"+numero+"/expertise", `{"dommages_centimes":345000}`); r.code != http.StatusOK {
		t.Fatalf("expertise : %d %v", r.code, r.body)
	}
	jouerIndemnisation(t, natsURL)
	for range 300 {
		if r = call(t, "GET", base+"/v1/sinistres/"+numero, ""); r.body["etat"] == "regle" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if r.body["etat"] != "regle" || r.body["indemnite_centimes"] != 315000.0 {
		t.Fatalf("sinistre : %v\n%s", r.body, worker.out.String())
	}

	// Le tableau de bord, tenu à jour par le journal des sinistres : quatre
	// événements (déclaré, expertisé, règlement demandé, réglé).
	for range 300 {
		if r = call(t, "GET", base+"/v1/tableau", ""); r.body["evenements"] == 4.0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if c, _ := r.body["compteurs"].([]any); r.body["evenements"] != 4.0 || len(c) != 1 {
		t.Fatalf("tableau : %v\n%s", r.body, worker.out.String())
	}

	// L'autorisation (chapitre VII.3) : une seconde API sur la même base,
	// avec la configuration par défaut. Les en-têtes d'identité sont ceux
	// que pose le sidecar.
	securiseeAddr := freeAddress(t)
	envSecurisee := env(securiseeAddr)
	delete(envSecurisee, "AUTORISATION_ENABLED")
	securisee := start(t, "api", envSecurisee)
	waitReady(t, securisee, securiseeAddr)
	sb := "http://" + securiseeAddr
	declaration := `{"contrat":"H-1042","nature":"incendie","survenu_le":"2026-03-12","iban":"FR76 3000 6000 0112 3456 7890 189"}`
	if r = callEn(t, "", "POST", sb+"/v1/sinistres", declaration); r.code != http.StatusNotFound {
		t.Errorf("déclaration anonyme : %d %v", r.code, r.body)
	}
	if r = callEn(t, "durand", "POST", sb+"/v1/sinistres", declaration); r.code != http.StatusNotFound {
		t.Errorf("déclaration de M. Durand sur H-1042 : %d %v", r.code, r.body)
	}
	r = callEn(t, "martin", "POST", sb+"/v1/sinistres", declaration)
	if r.code != http.StatusCreated {
		t.Fatalf("déclaration de Mme Martin : %d %v", r.code, r.body)
	}
	dossier := sb + "/v1/sinistres/" + r.body["numero"].(string)
	for _, c := range []struct {
		qui, methode, url, corps string
		code                     int
	}{
		{"durand", "GET", dossier, "", http.StatusNotFound},
		{"martin", "GET", dossier, "", http.StatusOK},
		{"roussel", "POST", dossier + "/expertise", `{"dommages_centimes":100000}`, http.StatusNotFound}, // pas encore missionné : il ne voit pas le dossier
		{"martin", "POST", dossier + "/mission", `{"expert":"roussel"}`, http.StatusForbidden},
		{"lefebvre", "POST", dossier + "/mission", `{"expert":"roussel"}`, http.StatusOK},
		{"martin", "POST", dossier + "/expertise", `{"dommages_centimes":100000}`, http.StatusForbidden},
		{"petit", "POST", dossier + "/expertise", `{"dommages_centimes":100000}`, http.StatusNotFound}, // pas son dossier
		{"roussel", "GET", dossier, "", http.StatusOK},
		{"roussel", "POST", dossier + "/expertise", `{"dommages_centimes":100000}`, http.StatusOK},
		{"martin", "GET", sb + "/v1/tableau", "", http.StatusForbidden},
		{"lefebvre", "GET", sb + "/v1/tableau", "", http.StatusOK},
	} {
		if r = callEn(t, c.qui, c.methode, c.url, c.corps); r.code != c.code {
			t.Errorf("%s %s %s : %d, attendu %d (%v)", c.qui, c.methode, c.url, r.code, c.code, r.body)
		}
	}
	securisee.stop(t)

	// Le journal d'audit (chapitre VII.4) : chaque geste de la seconde API,
	// permis ou refusé, chaîné. Celui de la première ? Ses gestes y sont
	// aussi, anonymes : le journal ne dépend pas de l'autorisation.
	pool, err := postgres.Connect(context.Background(), dbURL, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	journal, err := postgres.JournalAudit(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := audit.Verifier(journal); err != nil {
		t.Errorf("chaîne : %v", err)
	}
	compte := map[string]int{}
	for _, e := range journal {
		if e.Acteur != "" {
			compte[e.Acteur+" "+e.Geste+" "+string(e.Decision)]++
		}
	}
	for cle, n := range map[string]int{
		"martin declarer-sinistre permis": 1, "durand declarer-sinistre introuvable": 1,
		"durand lire-sinistre introuvable":  1,
		"lefebvre missionner-expert permis": 1, "martin missionner-expert refusé": 1,
		"roussel expertiser-sinistre introuvable": 1, "roussel expertiser-sinistre permis": 1,
		"martin lire-tableau refusé": 0, // le pilotage est refusé par l'adaptateur HTTP, pas consigné
	} {
		if compte[cle] != n {
			t.Errorf("%s : %d entrée(s), %d attendue(s)", cle, compte[cle], n)
		}
	}
	api.stop(t)
	worker.stop(t)
}

// Les personnes du realm assurance, telles que le sidecar les présente.
var personnes = map[string]struct{ courriel, roles string }{
	"martin":   {"martin@example.com", "assure"},
	"durand":   {"durand@example.com", "assure"},
	"lefebvre": {"lefebvre@example.com", "gestionnaire"},
	"roussel":  {"roussel@example.com", "expert"},
	"petit":    {"petit@example.com", "expert"},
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

// jouerIndemnisation lit la commande de règlement dans le stream
// INDEMNISATION et répond « effectué », comme le ferait Indemnisation.
func jouerIndemnisation(t *testing.T, url string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		t.Fatal(err)
	}
	cons, err := js.CreateOrUpdateConsumer(ctx, commandes.StreamIndemnisation, jetstream.ConsumerConfig{
		Durable: commandes.ConsommateurCommandes, AckPolicy: jetstream.AckExplicitPolicy})
	if err != nil {
		t.Fatal(err)
	}
	m, err := cons.Next(jetstream.FetchMaxWait(20 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Demande string `json:"demande"`
		Montant int64  `json:"montant_centimes"`
	}
	if err := json.Unmarshal(m.Data(), &c); err != nil || m.Subject() != "indemnisation.regler" || m.Headers().Get("ce-type") != "indemnisation.regler.v1" {
		t.Fatalf("commande : %s %s %v", m.Subject(), m.Data(), err)
	}
	rep := nats.NewMsg("sinistres.reglement-effectue")
	rep.Data = []byte(fmt.Sprintf(`{"demande":%q,"le":"2026-03-20T10:00:00Z"}`, c.Demande))
	rep.Header.Set("ce-id", "reponse-1")
	rep.Header.Set("ce-type", "sinistres.reglement-effectue.v1")
	if _, err := js.PublishMsg(ctx, rep); err != nil {
		t.Fatal(err)
	}
	_ = m.Ack()
}
