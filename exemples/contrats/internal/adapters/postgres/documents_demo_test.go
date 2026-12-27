package postgres_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/pdf"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/adapters/postgres"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app/audit"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/document"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// Les démonstrations du chapitre V.13 : l'attestation d'assurance de
// Mme Martin, son sceau, son archive.

var martin = acces.Acteur{ID: "u-martin", Identifiant: "martin", Courriel: "martin@example.com", Roles: []acces.Role{acces.Assure}}

// cle rend une clé de sceau tirée de son nom : les mêmes octets à chaque
// passage. Une vraie clé se tire au hasard, et ne sort pas de son coffre.
func cle(nom string) (document.Sceau, ed25519.PublicKey) {
	graine := sha256.Sum256([]byte("démonstration " + nom))
	k := ed25519.NewKeyFromSeed(graine[:])
	return document.Sceau{Kid: nom, Cle: k}, k.Public().(ed25519.PublicKey)
}

type docEnv struct {
	pool     *pgxpool.Pool
	h        *horloge
	contrats *app.ContratService
	docs     *app.DocumentService
}

func nouveauxDocuments(t *testing.T) *docEnv {
	t.Helper()
	pool, uow, _ := avecJournal(t)
	uow.AvecAudit()
	e := &docEnv{pool: pool, h: &horloge{}}
	e.contrats = app.NewContratService(uow, e.h.maintenant).ExigerAutorisation()
	s, _ := cle("sceau-2026")
	e.docs = app.NewDocumentService(uow, e.h.maintenant, e.contrats, s, pdf.Attestation)
	return e
}

// souscrireMartin : H-1042 souscrit le 01/01 par un gestionnaire.
func (e *docEnv) souscrireMartin(t *testing.T) {
	t.Helper()
	e.h.t = le(1, 1, 9)
	if _, err := e.contrats.Souscrire(comme(lefebvre), souscription("H-1042")); err != nil {
		t.Fatal(err)
	}
}

// avenants : le vol ajouté le 21/03, et le 05/04 l'avenant rétroactif du
// courrier égaré, plafond dégât des eaux 5 000 € au 01/03 (chapitre V.8).
func (e *docEnv) avenants(t *testing.T) {
	t.Helper()
	e.h.t = le(3, 21, 10)
	vol := contrat.Garantie{Nature: contrat.Vol, Franchise: valeur.FranchiseFixe(valeur.Euros(300)), Plafond: valeur.Euros(8000)}
	if _, err := e.contrats.Modifier(comme(lefebvre), "H-1042", nil, app.AjouterGarantie(vol)); err != nil {
		t.Fatal(err)
	}
	e.h.t = le(4, 5, 10)
	if _, err := e.contrats.Modifier(comme(lefebvre), "H-1042", nil,
		app.ModifierPlafondAu(contrat.DegatDesEaux, valeur.Euros(5000), le(3, 1, 0))); err != nil {
		t.Fatal(err)
	}
}

// texteDuPDF relit les lignes de texte d'un PDF imprimé par le paquet pdf.
func texteDuPDF(b []byte) []string {
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		s, ok := strings.CutSuffix(l, ") Tj T*")
		if !ok || !strings.HasPrefix(s, "(") {
			continue
		}
		var r strings.Builder
		for i := 1; i < len(s); i++ {
			switch c := s[i]; c {
			case '\\':
				i++
				r.WriteByte(s[i])
			case 0x80:
				r.WriteRune('€')
			default:
				r.WriteRune(rune(c))
			}
		}
		out = append(out, r.String())
	}
	return out
}

func court(empreinte string) string { return empreinte[:16] + "…" }

func ligneDE(b []byte) string {
	for _, l := range texteDuPDF(b) {
		if strings.Contains(l, "Dégât des eaux") {
			return strings.TrimPrefix(l, "- ")
		}
	}
	return "(absente)"
}

func attestationDe(t *testing.T, c *contrat.Contrat, jour, connuLe time.Time, imprimer func(document.Attestation) []byte) []byte {
	t.Helper()
	a, err := document.Etablir(c, jour, connuLe)
	if err != nil {
		t.Fatal(err)
	}
	return imprimer(a)
}

// miseEnPageDeJuin : la même attestation, après un changement du modèle.
var miseEnPageDeJuin = pdf.Modele{Titre: 16, Pied: "Retrouvez vos documents dans votre espace assuré."}.Imprimer

// Page V.13.1 : l'attestation, une vue datée du contrat.
func TestDemoAttestation(t *testing.T) {
	e := nouveauxDocuments(t)
	e.souscrireMartin(t)

	t.Log("1. Le 15/03 à 10:00, Mme Martin télécharge son attestation, pour son propriétaire")
	e.h.t = le(3, 15, 10)
	remise, err := e.docs.Attester(comme(martin), "H-1042", e.h.t)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range texteDuPDF(remise.Contenu) {
		t.Logf("   | %s", l)
	}
	t.Logf("   PDF de %d octets, sha256 %s", len(remise.Contenu), court(remise.Empreinte))
	if f := os.Getenv("ATTESTATION_PDF"); f != "" {
		if err := os.WriteFile(f, remise.Contenu, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := e.contrats.Lire(comme(martin), "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	encore := attestationDe(t, c, le(3, 15, 0), le(3, 15, 10), pdf.Attestation)
	t.Logf("   imprimée une seconde fois : sha256 %s, mêmes octets : %v", court(document.Empreinte(encore)), bytes.Equal(encore, remise.Contenu))

	t.Log("2. Le 21/03, le vol est ajouté ; le 05/04, l'avenant du courrier égaré porte le plafond dégât des eaux à 5 000 € au 01/03")
	e.avenants(t)

	t.Log("3. Le 10/09, l'expert demande : quelle attestation Mme Martin avait-elle en main le 15/03 ?")
	e.h.t = le(9, 10, 14)
	if c, err = e.contrats.Lire(comme(lefebvre), "H-1042"); err != nil {
		t.Fatal(err)
	}
	for _, essai := range []struct {
		quoi     string
		connuLe  time.Time
		imprimer func(document.Attestation) []byte
	}{
		{"refaite le 10/09, pour le 15/03", le(9, 10, 14), pdf.Attestation},
		{"refaite avec ce qu'on savait le 15/03 à 10:00", le(3, 15, 10), pdf.Attestation},
		{"la même, avec le modèle de juin", le(3, 15, 10), miseEnPageDeJuin},
	} {
		b := attestationDe(t, c, le(3, 15, 0), essai.connuLe, essai.imprimer)
		t.Logf("   %-46s %s ; sha256 %s, celle remise : %v", essai.quoi, ligneDE(b), court(document.Empreinte(b)), bytes.Equal(b, remise.Contenu))
	}
	archives, err := e.docs.DuContrat(context.Background(), "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range archives {
		t.Logf("   %-46s %s ; sha256 %s, archivée le %s", "l'archive", ligneDE(a.Contenu), court(a.Empreinte), a.ArchiveLe.Format("02/01 15:04"))
	}

	t.Log("4. Les attestations qu'on n'établit pas")
	_, err = e.docs.Attester(comme(durand), "H-1042", e.h.t)
	t.Logf("   M. Durand, un autre assuré, demande celle de H-1042 : %v", err)
	e.h.t = le(9, 15, 10)
	if _, err := e.contrats.Modifier(comme(lefebvre), "H-1042", nil, app.Suspendre(e.h.t, "cotisation impayée")); err != nil {
		t.Fatal(err)
	}
	_, err = e.docs.Attester(comme(martin), "H-1042", le(9, 20, 0))
	t.Logf("   pour le 20/09, après la suspension du 15/09 : %v", err)
	_, err = e.docs.Attester(comme(martin), "H-1042", time.Date(2025, 12, 20, 0, 0, 0, 0, time.UTC))
	t.Logf("   pour le 20/12/2025, avant la souscription : %v", err)
}

// faussaire imprime une attestation de H-1042 dont le plafond dégât des
// eaux est de 50 000 €, et la scelle avec la clé donnée, à la date donnée.
func faussaire(t *testing.T, c *contrat.Contrat, s document.Sceau, le time.Time) ([]byte, document.Signature) {
	t.Helper()
	a, err := document.Etablir(c, le, le)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Garanties {
		if a.Garanties[i].Libelle == "Dégât des eaux" {
			a.Garanties[i].Plafond = valeur.Euros(50000).String()
		}
	}
	b := pdf.Attestation(a)
	return b, s.Sceller(document.Empreinte(b), le)
}

// Page V.13.2 : le sceau de la compagnie.
func TestDemoSceau(t *testing.T) {
	e := nouveauxDocuments(t)
	e.souscrireMartin(t)
	e.h.t = le(3, 15, 10)
	remise, err := e.docs.Attester(comme(martin), "H-1042", e.h.t)
	if err != nil {
		t.Fatal(err)
	}
	_, pub := cle("sceau-2026")
	tr := document.Trousseau{"sceau-2026": {Publique: pub, Du: le(1, 1, 0)}}
	verdict := func(err error) string {
		if err != nil {
			return err.Error()
		}
		return "valide"
	}

	t.Log("1. L'attestation du 15/03 et son sceau")
	s := remise.Signature
	t.Logf("   clé %s, publique %x… (%d octets)", s.Kid, pub[:8], len(pub))
	t.Logf("   signée le %s, signature %x… (%d octets)", s.Le.Format("02/01/2006 15:04"), s.Valeur[:8], len(s.Valeur))
	t.Logf("   vérifiée : %s", verdict(tr.Verifier(remise.Contenu, s)))

	t.Log("2. Ce que le sceau refuse")
	retouchee := bytes.Replace(remise.Contenu, []byte("plafond 2 000,00"), []byte("plafond 9 000,00"), 1)
	t.Logf("   le plafond porté à 9 000 € dans le PDF (%d octets, même taille) : %s", len(retouchee), verdict(tr.Verifier(retouchee, s)))
	date := s
	date.Le = le(3, 10, 10)
	t.Logf("   la date de la signature avancée au 10/03 : %s", verdict(tr.Verifier(remise.Contenu, date)))
	_, autre := cle("une-autre-cle")
	t.Logf("   vérifiée avec une autre clé publique : %s",
		verdict(document.Trousseau{"sceau-2026": {Publique: autre, Du: le(1, 1, 0)}}.Verifier(remise.Contenu, s)))

	t.Log("3. Le 01/07, la clé change : sceau-2026b ; sceau-2026 ne signe plus, mais reste au trousseau")
	nouvelle, pub2 := cle("sceau-2026b")
	ancienne, _ := cle("sceau-2026")
	tr["sceau-2026"] = document.Cle{Publique: pub, Du: le(1, 1, 0), Au: le(7, 1, 0)}
	tr["sceau-2026b"] = document.Cle{Publique: pub2, Du: le(7, 1, 0)}
	t.Logf("   l'attestation du 15/03 : %s", verdict(tr.Verifier(remise.Contenu, s)))
	doc := []byte("une attestation de septembre")
	t.Logf("   signée le 15/09 avec sceau-2026b : %s", verdict(tr.Verifier(doc, nouvelle.Sceller(document.Empreinte(doc), le(9, 15, 10)))))
	t.Logf("   signée le 15/09 avec sceau-2026 : %s", verdict(tr.Verifier(doc, ancienne.Sceller(document.Empreinte(doc), le(9, 15, 10)))))

	t.Log("4. Le 20/10, on apprend que sceau-2026 a fuité ; elle est révoquée au 20/10")
	k := tr["sceau-2026"]
	k.Revoquee = le(10, 20, 0)
	tr["sceau-2026"] = k
	c, err := e.contrats.Lire(comme(lefebvre), "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	fausse, sig := faussaire(t, c, ancienne, le(3, 10, 10))
	t.Logf("   une attestation fabriquée avec la clé volée, plafond dégât des eaux %s,", strings.TrimPrefix(strings.Split(ligneDE(fausse), ", ")[0], "Dégât des eaux : plafond "))
	t.Logf("   datée par le faussaire du 10/03 : %s", verdict(tr.Verifier(fausse, sig)))
	fausse2, sig2 := faussaire(t, c, ancienne, le(10, 25, 10))
	t.Logf("   la même, datée du 25/10 : %s", verdict(tr.Verifier(fausse2, sig2)))
}

// Page V.13.3 : l'archive à valeur probante.
func TestDemoArchive(t *testing.T) {
	ctx := context.Background()
	e := nouveauxDocuments(t)
	e.souscrireMartin(t)
	_, pub := cle("sceau-2026")
	tr := document.Trousseau{"sceau-2026": {Publique: pub, Du: le(1, 1, 0)}}

	t.Log("1. Le 15/03, l'attestation est remise : archivée, et le geste inscrit au journal d'audit")
	e.h.t = le(3, 15, 10)
	remise, err := e.docs.Attester(comme(martin), "H-1042", e.h.t)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.docs.Attester(comme(martin), "H-1042", e.h.t); err != nil {
		t.Fatal(err)
	}
	t.Logf("   demandée deux fois dans la même seconde : %d ligne(s) dans archives", e.compter(t, `SELECT count(*) FROM archives`))
	t.Logf("   archive %s : %s, %s, conservée jusqu'au %s", court(remise.Empreinte), remise.Genre, remise.Objet, remise.ConserverJusqua.Format("02/01/2006"))
	journal, err := postgres.JournalAudit(ctx, e.pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range journal {
		if j.Geste == "attester" {
			t.Logf("   journal n° %d : %s, %s %s, %s", j.Seq, j.Acteur, j.Geste, j.Objet, strings.Replace(j.Quoi, remise.Empreinte, court(remise.Empreinte), 1))
		}
	}

	t.Log("2. Ce que la base refuse, à tout compte qui écrit dans la table")
	for _, sql := range []string{
		`UPDATE archives SET objet = 'H-9999'`,
		`DELETE FROM archives`,
		`TRUNCATE archives`,
	} {
		_, err := e.pool.Exec(ctx, sql)
		t.Logf("   %-34s → %s", sql, erreurPG(err))
	}

	t.Log("3. Le 10/09, Mme Martin demande l'effacement de ses données")
	_, err = e.pool.Exec(ctx, `DELETE FROM archives WHERE objet = 'H-1042'`)
	t.Logf("   l'attestation, qui porte son nom et son adresse : %s", erreurPG(err))

	t.Log("4. Le 25/10, une attestation fabriquée avec la clé volée, datée du 10/03, est présentée")
	c, err := e.contrats.Lire(comme(lefebvre), "H-1042")
	if err != nil {
		t.Fatal(err)
	}
	fausse, sig := faussaire(t, c, func() document.Sceau { s, _ := cle("sceau-2026"); return s }(), le(3, 10, 10))
	ef := document.Empreinte(fausse)
	t.Logf("   son sceau : %s", verdictSceau(tr.Verifier(fausse, sig)))
	_, err = e.docs.Retrouver(ctx, ef)
	t.Logf("   dans l'archive : %v", err)
	t.Logf("   au journal d'audit, une remise de sha256 %s : %d", court(ef), auJournal(t, e.pool, ef))
	tete, err := audit.Verifier(journal)
	t.Logf("   le journal : %d entrées, chaîne intacte : %v, tête %x…", len(journal), err == nil, tete[:6])

	t.Log("5. Un administrateur désactive les déclencheurs et retouche le PDF archivé")
	retouche := bytes.Replace(remise.Contenu, []byte("plafond 2 000,00"), []byte("plafond 9 000,00"), 1)
	admin := func(sql string, args ...any) {
		t.Helper()
		if _, err := e.pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	admin(`ALTER TABLE archives DISABLE TRIGGER archives_garder`)
	admin(`UPDATE archives SET contenu = $1 WHERE empreinte = $2`, retouche, remise.Empreinte)
	a, err := e.docs.Retrouver(ctx, remise.Empreinte)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   le contenu seul : %s", verdictSceau(tr.VerifierArchive(a)))
	admin(`UPDATE archives SET empreinte = $1 WHERE empreinte = $2`, document.Empreinte(retouche), remise.Empreinte)
	admin(`ALTER TABLE archives ENABLE TRIGGER archives_garder`)
	a, err = e.docs.Retrouver(ctx, document.Empreinte(retouche))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("   le contenu et son nom : %s", verdictSceau(tr.VerifierArchive(a)))
	t.Logf("   l'empreinte inscrite au journal le 15/03 dans l'archive : %d ligne(s)", e.compter(t, `SELECT count(*) FROM archives WHERE empreinte = $1`, remise.Empreinte))
}

func (e *docEnv) compter(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func auJournal(t *testing.T, pool *pgxpool.Pool, empreinte string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM audit WHERE geste = 'attester' AND quoi LIKE '%' || $1 || '%'`, empreinte).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func verdictSceau(err error) string {
	if err != nil {
		return err.Error()
	}
	return "valide"
}

// erreurPG rend le message d'une erreur PostgreSQL, sans son enveloppe.
func erreurPG(err error) string {
	if err == nil {
		return "accepté"
	}
	m := err.Error()
	m = strings.TrimPrefix(m, "ERROR: ")
	if i := strings.Index(m, " (SQLSTATE"); i > 0 {
		m = m[:i]
	}
	return m
}
