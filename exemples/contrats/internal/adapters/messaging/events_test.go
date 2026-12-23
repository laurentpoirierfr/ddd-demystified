package messaging

import (
	"slices"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

var t0 = time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)

func TestTopic(t *testing.T) {
	if got := Topic("contrat.plafond-modifie.v1"); got != "contrats" {
		t.Errorf("%q", got)
	}
	if len(Topics) != 1 || Topics[0] != "contrats" {
		t.Errorf("%v", Topics)
	}
}

func TestEncodeDecode(t *testing.T) {
	p, _ := valeur.FranchiseProportionnelle(10, valeur.Euros(380), valeur.Euros(1500))
	souscrit := contrat.ContratSouscrit{Contrat: "H-1042", Assure: contrat.Assure{Nom: "Mme Martin", Courriel: "martin@example.com"},
		Bien: contrat.Bien{Adresse: "Lyon", Valeur: valeur.Euros(300000)}, Effet: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Garanties: []contrat.Garantie{{Nature: contrat.CatastropheNaturelle, Franchise: p, Plafond: valeur.Euros(140000)}}, Le: t0}
	topic, msg, err := Encode(souscrit, "msg-1", t0)
	if err != nil || topic != "contrats" || msg.UUID != "msg-1" {
		t.Fatalf("%s %v %v", topic, msg, err)
	}
	for k, v := range map[string]string{
		HeaderSpecVersion: "1.0", HeaderID: "msg-1", HeaderType: "contrat.souscrit.v2", HeaderSource: Source,
		HeaderSubject: "H-1042", HeaderTime: "2026-11-21T12:00:00Z", HeaderContentType: "application/json",
	} {
		if got := msg.Metadata.Get(k); got != v {
			t.Errorf("%s = %q, attendu %q", k, got, v)
		}
	}
	back, err := Decode(msg)
	got, ok := back.(contrat.ContratSouscrit)
	if err != nil || !ok || got.Contrat != "H-1042" || got.Assure != souscrit.Assure || got.Bien != souscrit.Bien ||
		!got.Effet.Equal(souscrit.Effet) || !slices.Equal(got.Garanties, souscrit.Garanties) || !got.Le.Equal(t0) {
		t.Errorf("%+v %v", back, err)
	}

	plafond := contrat.PlafondModifie{Contrat: "H-1042", Nature: contrat.DegatDesEaux, Ancien: valeur.Euros(2000), Nouveau: valeur.Euros(5000), Le: t0}
	topic, msg, _ = Encode(plafond, "msg-2", t0)
	back, err = Decode(msg)
	if topic != "contrats" || err != nil || back != contrat.Evenement(plafond) {
		t.Errorf("%s %+v %v", topic, back, err)
	}
	if string(msg.Payload) != `{"contrat":"H-1042","nature":"degat-des-eaux","ancien_centimes":200000,"nouveau_centimes":500000,"le":"2026-11-21T12:00:00Z"}` {
		t.Errorf("données publiques : %s", msg.Payload)
	}
}

// TestV1EtV2 : la v2 porte la vétusté ; une v1 du journal se lit encore,
// sans vétusté (chapitre VIII.7).
func TestV1EtV2(t *testing.T) {
	g := contrat.Garantie{Nature: contrat.DommagesElectriques, Franchise: valeur.FranchiseFixe(valeur.Euros(150)),
		Plafond: valeur.Euros(5000), Vetuste: 30}
	_, msg, err := Encode(contrat.GarantieAjoutee{Contrat: "H-1042", Garantie: g, Le: t0}, "msg-3", t0)
	if err != nil || msg.Metadata.Get(HeaderType) != "contrat.garantie-ajoutee.v2" {
		t.Fatalf("%v %v", msg, err)
	}
	if want := `{"contrat":"H-1042","garantie":{"nature":"dommages-electriques","franchise":{"fixe_centimes":15000},"plafond_centimes":500000,"vetuste_pourcent":30},"le":"2026-11-21T12:00:00Z"}`; string(msg.Payload) != want {
		t.Errorf("données v2 : %s", msg.Payload)
	}
	if back, err := Decode(msg); err != nil || back.(contrat.GarantieAjoutee).Garantie != g {
		t.Errorf("v2 relue : %+v %v", back, err)
	}
	v1 := message.NewMessage("msg-4", []byte(`{"contrat":"H-1042","garantie":{"nature":"vol","franchise":{"fixe_centimes":30000},"plafond_centimes":800000},"le":"2026-11-21T12:00:00Z"}`))
	v1.Metadata.Set(HeaderType, "contrat.garantie-ajoutee.v1")
	back, err := Decode(v1)
	if err != nil || back.(contrat.GarantieAjoutee).Garantie.Vetuste != 0 || back.(contrat.GarantieAjoutee).Garantie.Nature != contrat.Vol {
		t.Errorf("v1 relue : %+v %v", back, err)
	}
}

func TestDecodeInconnu(t *testing.T) {
	msg := message.NewMessage("x", []byte(`{}`))
	msg.Metadata.Set(HeaderType, "contrat.suspendu.v9")
	if _, err := Decode(msg); err == nil {
		t.Error("un type inconnu doit être une erreur")
	}
	msg.Metadata.Set(HeaderType, "contrat.souscrit.v1")
	msg.Payload = []byte(`pas du json`)
	if _, err := Decode(msg); err == nil {
		t.Error("des données invalides doivent être une erreur")
	}
	msg.Payload = []byte(`{"contrat":"pas un numéro","effet":"2026-01-01"}`)
	if _, err := Decode(msg); err == nil {
		t.Error("un numéro invalide doit être une erreur")
	}
}
