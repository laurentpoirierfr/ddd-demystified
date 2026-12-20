package sinistre_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/domain/sinistre"
)

// Les règles du dossier de sinistre, chacune avec ses exemples.
var regles = []regle{
	{"la couverture du contrat décide à la déclaration", []scenario{
		{nom: "un sinistre couvert part en expertise",
			when: declaration("degat-des-eaux"),
			then: []attendu{etat(sinistre.EnExpertise), evenements(sinistre.EvtDeclare),
				echeances(sinistre.RelanceExpert, sinistre.EscaladeExpertise),
				echeanceLe(sinistre.RelanceExpert, 26, 3), echeanceLe(sinistre.EscaladeExpertise, 5, 4)}},
		{nom: "un sinistre non couvert est refusé tout de suite",
			when: declaration("vol"),
			then: []attendu{etat(sinistre.Refuse), evenements(sinistre.EvtDeclare, sinistre.EvtRefuse), echeances()}},
		{nom: "un sinistre ne peut pas être survenu dans le futur",
			when: declarationLe("degat-des-eaux", t0.Add(48*time.Hour)),
			then: []attendu{refus(sinistre.ErrDeclaration)}},
	}},
	{"l'indemnité est le dommage moins la franchise, dans la limite du plafond", []scenario{
		{nom: "au-delà du plafond, on règle le plafond",
			given: []pas{declaration("degat-des-eaux")},
			when:  expertise(3450),
			then: []attendu{reglementDemande(1, 2000), etat(sinistre.ReglementDemande),
				evenements(sinistre.EvtExpertise, sinistre.EvtReglementDemande), echeances(sinistre.RelanceReglement),
				echeanceLe(sinistre.RelanceReglement, 19, 3)}},
		{nom: "en deçà du plafond, on retire la franchise",
			given: []pas{declaration("degat-des-eaux")},
			when:  expertise(1000),
			then:  []attendu{reglementDemande(1, 700)}},
		{nom: "sous la franchise, le dossier se clôt sans indemnité",
			given: []pas{declaration("degat-des-eaux")},
			when:  expertise(200),
			then:  []attendu{etat(sinistre.SansIndemnite), evenements(sinistre.EvtExpertise), aucunOrdre()}},
		{nom: "un dossier n'est expertisé qu'une fois",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  expertise(1200),
			then:  []attendu{refus(sinistre.ErrEtat), rienNeChange()}},
	}},
	{"une réponse d'Indemnisation n'est appliquée qu'une fois, et seulement à la demande en cours", []scenario{
		{nom: "le virement confirmé règle le dossier",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  virement(1),
			then:  []attendu{etat(sinistre.Regle), evenements(sinistre.EvtRegle), rang(4)}},
		{nom: "une confirmation reçue deux fois ne compte qu'une fois",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), virement(1)},
			when:  virement(1),
			then:  []attendu{rienNeChange(), etat(sinistre.Regle)}},
		{nom: "le rejet de la banque fait demander un nouvel IBAN",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  rejet(1),
			then:  []attendu{etat(sinistre.CoordonneesARectifier), evenements(sinistre.EvtReglementRejete), aucunOrdre()}},
		{nom: "le nouvel IBAN ouvre une nouvelle demande",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), rejet(1)},
			when:  rectification(),
			then: []attendu{reglementDemande(2, 700),
				evenements(sinistre.EvtCoordonneesRectifiees, sinistre.EvtReglementDemande)}},
		{nom: "une réponse à une demande remplacée est ignorée",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), rejet(1), rectification()},
			when:  virement(1),
			then:  []attendu{rienNeChange(), etat(sinistre.ReglementDemande)}},
		{nom: "on ne rectifie pas un IBAN que la banque n'a pas rejeté",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  rectification(),
			then:  []attendu{refus(sinistre.ErrEtat), rienNeChange()}},
	}},
	{"un contrat résilié avant le sinistre ne le couvrait pas : on compense selon l'étape", []scenario{
		{nom: "une résiliation postérieure au sinistre ne change rien",
			given: []pas{declaration("degat-des-eaux")},
			when:  resiliation(1, 4),
			then:  []attendu{rienNeChange(), etat(sinistre.EnExpertise)}},
		{nom: "en expertise, le dossier est refusé",
			given: []pas{declaration("degat-des-eaux")},
			when:  resiliation(1, 3),
			then:  []attendu{etat(sinistre.Refuse), evenements(sinistre.EvtRefuse), aucunOrdre()}},
		{nom: "règlement demandé, on demande son annulation",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  resiliation(1, 3),
			then:  []attendu{ordre("annuler"), etat(sinistre.AnnulationDemandee)}},
		{nom: "annulé avant le virement, le dossier est refusé",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), resiliation(1, 3)},
			when:  annulation(1),
			then:  []attendu{etat(sinistre.Refuse), aucunOrdre()}},
		{nom: "le virement était parti : on recouvre",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), resiliation(1, 3)},
			when:  virement(1),
			then:  []attendu{ordre("recouvrer"), etat(sinistre.ARecouvrer), evenements(sinistre.EvtRecoursEngage)}},
		{nom: "déjà réglé, on recouvre",
			given: []pas{declaration("degat-des-eaux"), expertise(1000), virement(1)},
			when:  resiliation(1, 3),
			then:  []attendu{ordre("recouvrer"), etat(sinistre.ARecouvrer)}},
	}},
	{"les délais sont surveillés : on relance, puis on escalade", []scenario{
		{nom: "sans rapport après 10 jours, l'expert est relancé",
			given: []pas{declaration("degat-des-eaux")},
			when:  echeance(sinistre.RelanceExpert),
			then:  []attendu{evenements(sinistre.EvtExpertRelance), etat(sinistre.EnExpertise)}},
		{nom: "sans rapport après 20 jours, le dossier est escaladé",
			given: []pas{declaration("degat-des-eaux"), echeance(sinistre.RelanceExpert)},
			when:  echeance(sinistre.EscaladeExpertise),
			then:  []attendu{escalade(), evenements(sinistre.EvtDossierEscalade)}},
		{nom: "une échéance livrée deux fois ne compte qu'une fois",
			given: []pas{declaration("degat-des-eaux"), echeance(sinistre.RelanceExpert), echeance(sinistre.EscaladeExpertise)},
			when:  redelivrance(),
			then:  []attendu{rienNeChange()}},
		{nom: "une échéance devenue sans objet ne fait rien",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  echeance(sinistre.RelanceExpert),
			then:  []attendu{rienNeChange()}},
		{nom: "un règlement sans réponse est redemandé tel quel",
			given: []pas{declaration("degat-des-eaux"), expertise(1000)},
			when:  echeance(sinistre.RelanceReglement),
			then: []attendu{reglementDemande(1, 700), echeances(sinistre.RelanceReglement),
				evenements(sinistre.EvtReglementRelance)}},
		{nom: "après 3 relances sans réponse, le dossier est escaladé",
			given: []pas{declaration("degat-des-eaux"), expertise(1000),
				echeance(sinistre.RelanceReglement), echeance(sinistre.RelanceReglement), echeance(sinistre.RelanceReglement)},
			when: echeance(sinistre.RelanceReglement),
			then: []attendu{escalade(), aucunOrdre(), evenements(sinistre.EvtDossierEscalade)}},
	}},
}

func TestRegles(t *testing.T) {
	for _, r := range regles {
		if *spec {
			fmt.Println("règle : " + r.nom)
		}
		for _, sc := range r.scenarios {
			t.Run(sc.nom, func(t *testing.T) { jouer(t, r.nom, sc) })
		}
	}
}
