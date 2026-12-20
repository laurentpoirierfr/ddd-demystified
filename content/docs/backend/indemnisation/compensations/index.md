---
title: "V.5.2 Les compensations"
weight: 2
---

# V.5.2 Les compensations

## Une compensation n'est pas une annulation

Une transaction qui échoue est annulée (*rollback*) : rien de ce qu'elle a
fait n'a eu lieu, et personne ne l'a vu. Une saga n'a pas ce luxe. Ses
étapes ont été validées, l'une après l'autre, et d'autres les ont vues :
l'assurée a été prévenue, Indemnisation a inscrit le règlement, la
banque a peut-être déjà viré l'argent. On ne revient pas en arrière ; on
**avance** avec une nouvelle étape, qui corrige les effets des
précédentes.

| | Annulation d'une transaction | Compensation dans une saga |
|---|---|---|
| Ce qui reste | rien | les étapes, et la compensation après elles |
| Qui l'a vu | personne | les autres contextes, l'assurée, la banque |
| Comment elle se fait | le moteur de la base défait les écritures | une commande métier : annuler un virement, engager un recours |
| Peut-elle échouer | non | oui : elle est elle-même une étape, avec sa réponse |
| Dépend de l'étape atteinte | non | oui : on n'annule pas un virement parti, on le recouvre |

La dernière ligne est le cœur de la page. La compensation d'une saga n'est
pas une opération fixe, écrite une fois pour chaque étape. C'est une
décision du domaine, qui dépend de l'état du dossier au moment où elle est
prise, et parfois de ce qu'on apprend après l'avoir prise.

## La résiliation rétroactive

Le 16 mars, Contrats publie : le contrat H-1042 est résilié au 1er mars.
Le chapitre IV.6 a montré qu'un fait rétroactif change le sens de ce qui a
été fait depuis sa date d'effet
([IV.6.2](../../../modeliser/temps/retroactif/)). Ici, tout sinistre
survenu depuis le 1er mars n'était pas couvert. Mais les cinq dossiers du
contrat n'en sont pas au même point.

La règle est une politique réactive, au sens du chapitre
[IV.5](../../../modeliser/regles/politiques/) :

> **Quand** un contrat est résilié à une date antérieure à un sinistre,
> **alors** compenser la saga de ce sinistre, selon l'étape atteinte.

Elle s'exécute dans le worker, dans la transaction qui applique la
résiliation à la couverture (le consommateur du chapitre V.4) : la
couverture, les sinistres compensés et leurs commandes sont écrits
ensemble, ou pas du tout. L'agrégat décide :

```go
func (s *Sinistre) ContratClos(fin time.Time, maintenant time.Time) bool {
	if s.survenu.Before(fin) {
		return false
	}
	motif := fmt.Sprintf("contrat résilié au %s, avant le sinistre", fin.Format("02/01/2006"))
	switch s.etat {
	case EnExpertise, CoordonneesARectifier:
		s.etat, s.motif = Refuse, motif
		s.tracer(maintenant, "refusé : %s", motif)
	case ReglementDemande:
		s.etat, s.motif = AnnulationDemandee, motif
		s.commandes = append(s.commandes, AnnulerReglement{DemandeID: s.Demande(), Sinistre: s.numero})
		s.tracer(maintenant, "%s : annulation du règlement %s demandée", motif, s.Demande())
	case Regle:
		s.etat, s.motif = ARecouvrer, motif
		s.commandes = append(s.commandes, RecouvrerIndemnite{DemandeID: s.Demande(), Sinistre: s.numero, Montant: s.indemnite, Motif: motif})
		s.tracer(maintenant, "%s : recours engagé pour %s", motif, s.indemnite)
	default:
		return false
	}
	return true
}
```

Trois compensations, de la moins coûteuse à la plus coûteuse :

| Étape atteinte | Ce qui a eu lieu | Compensation |
|---|---|---|
| expertise, ou coordonnées à rectifier | rien n'est parti | refuser le dossier : une décision locale, sans message |
| règlement demandé | la demande est chez Indemnisation ; le virement est peut-être parti | demander l'annulation, et attendre la réponse |
| réglé | l'argent est chez l'assurée | engager un recours : réclamer la somme |

## La démonstration : cinq dossiers, cinq étapes

Le test démarre PostgreSQL (Testcontainers), y joue la saga avec une
horloge fixe, et remplace NATS par une lecture de l'outbox et un
Indemnisation simulé : une demande reçue est virée au lot du soir, une
annulation arrivée avant le lot l'arrête
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt),
[`saga_demo_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/postgres/saga_demo_test.go)).
Le contrat de démonstration couvre le dégât des eaux, avec une franchise de
300 € et un plafond de 2 000 €. Avant la résiliation, deux virements sont
partis au lot de la veille : la réponse de l'un est arrivée, celle de
l'autre attend encore dans la file.

```text
  Contrats publie : contrat H-1042 résilié au 01/03/2026
    survenu le 20/02                   regle              → regle
    en expertise                       en_expertise       → refuse
    règlement en attente du lot        reglement_demande  → annulation_demandee
    virement parti, réponse en route   reglement_demande  → annulation_demandee
    réglé                              regle              → a_recouvrer
  commandes envoyées à Indemnisation : annuler S-000003/R1, annuler S-000004/R1, recouvrer S-000005/R1
```

Le dossier du 20 février reste réglé : il est survenu avant la fin du
contrat. Les quatre autres sont compensés, chacun selon son étape. Deux
dossiers sont au même état, `reglement_demande`, et reçoivent la même
compensation : Sinistres ne sait pas que le virement de l'un est déjà
parti. Il ne peut pas le savoir. Sa vue d'Indemnisation est faite des
réponses reçues, et l'une est encore en route.

## Quand la compensation arrive trop tard

```text
  Indemnisation reçoit les annulations ; la réponse retardée arrive enfin
    survenu le 20/02                   regle
    en expertise                       refuse
    règlement en attente du lot        refuse
    virement parti, réponse en route   a_recouvrer
    réglé                              a_recouvrer
  commandes envoyées ensuite : recouvrer S-000004/R1
  recours engagés par Indemnisation : S-000005/R1, S-000004/R1
```

L'annulation du dossier en attente arrive avant le lot du soir :
Indemnisation l'arrête et répond « annulé », et le dossier est refusé sans
que rien n'ait été payé. Pour le virement parti, l'annulation arrive trop
tard. Indemnisation répond « effectué » à l'annulation, comme à une demande
de règlement renvoyée, et la réponse retardée arrive aussi. Le dossier
attendait une annulation et apprend que l'argent est parti : la
compensation **change de nature**, et devient un recours. La deuxième
réponse « effectué » ne change plus rien : un seul recours part.

```text
  historique du sinistre au virement parti :
    déclaration : degat-des-eaux le 07/03/2026
    expertise : dommages 1 500,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 1 200,00 €
    règlement S-000004/R1 demandé : 1 200,00 € sur FR76 **** **** 0189
    contrat résilié au 01/03/2026, avant le sinistre : annulation du règlement S-000004/R1 demandée
    règlement S-000004/R1 effectué avant l'annulation : recours engagé pour 1 200,00 €
```

Rien n'est effacé. Le règlement a été demandé, puis payé ; le dossier dit
pourquoi l'annulation a été demandée, et pourquoi elle est devenue un
recours. C'est ce que lira le gestionnaire qui appellera l'assurée, et
l'auditeur qui vérifiera la décision.

## Ce que la page a dû décider

> [!NOTE]
> **Une réponse inattendue n'est pas une erreur.** Une saga reçoit des
> réponses à des commandes qu'elle croit encore en cours, ou qu'elle a
> compensées depuis. Chaque état dit ce qu'il fait de chaque réponse :
> l'état `annulation_demandee` en accepte trois (`annule`, `rejete`, qui
> mènent au refus, et `effectue`, qui mène au recours). Les autres
> réponses sont écartées, sans échec ni relivraison.

> [!WARNING]
> **Le recours est une décision juridique**, que le modèle ne tranche pas.
> Peut-on réclamer une indemnité versée de bonne foi ? Le chapitre IV.6
> posait la même question pour un plafond baissé. La saga la rend visible
> (un dossier `a_recouvrer`, son motif, le montant) et la confie à
> Indemnisation, qui gère les recours. Elle ne la cache pas derrière un
> virement inverse automatique.
