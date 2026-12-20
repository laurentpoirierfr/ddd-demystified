---
title: "V.5.1 La saga"
weight: 1
---

# V.5.1 La saga

## Pas de transaction d'un bout à l'autre

Le sinistre vit dans la base de Sinistres, le règlement dans celle
d'Indemnisation. Une seule transaction pour les deux supposerait une
validation en deux phases (*two-phase commit*) entre deux services, deux
équipes et deux bases : chaque panne de l'un bloquerait l'autre, et aucun
broker du livre ne la propose. Et même si c'était possible, l'expertise dure
des jours : aucune transaction ne reste ouverte si longtemps.

Une **saga** découpe le processus en étapes locales. Chaque étape est une
transaction dans un seul contexte, et annonce la suivante par un message.
Si une étape échoue après que d'autres ont réussi, on ne revient pas en
arrière : on exécute une **compensation**, une nouvelle étape qui corrige
l'effet des précédentes (page [V.5.2](../compensations/)).

## Orchestrer ou chorégraphier

Deux façons de relier les étapes :

| | Chorégraphie | Orchestration |
|---|---|---|
| Qui décide de l'étape suivante | chaque contexte, en réagissant aux événements des autres | un orchestrateur, qui envoie des commandes et attend les réponses |
| Où lire l'état du processus | nulle part : il faut recouper les contextes | dans l'orchestrateur |
| Où vivent les compensations | réparties : chacun doit savoir défaire sa part | à un seul endroit |
| Le couplage | faible entre deux contextes, mais le processus n'est écrit nulle part | l'orchestrateur connaît les commandes des autres |
| Convient | à peu d'étapes, sans compensation | à un processus long, avec des décisions et des échecs |

Le chapitre V.4 était de la chorégraphie : Contrats publie, Sinistres réagit,
et personne n'orchestre. Ici, le processus a un propriétaire évident, le
gestionnaire de sinistres. Il a des décisions (refuser, rectifier,
recouvrer), et une question que l'assurée pose au téléphone : « où en est
mon dossier ? ». Le livre choisit l'**orchestration**, et l'orchestrateur
est le **sinistre lui-même** : son état est l'étape de la saga.

## Le sinistre, orchestrateur

Le paquet `internal/domain/sinistre` porte l'agrégat. Chaque commande de
l'assurée, chaque réponse d'Indemnisation, chaque échéance le fait passer
d'un état à l'autre, et produit des **effets** :

| État | Ce qui le fait avancer | État suivant | Effets |
|---|---|---|---|
| (déclaration) | couverture vérifiée sur la vue locale du chapitre V.4 | `en_expertise`, ou `refuse` | deux échéances : relance de l'expert, escalade |
| `en_expertise` | rapport de l'expert | `reglement_demande`, ou `sans_indemnite` | commande `regler`, échéance de relance du règlement |
| `reglement_demande` | réponse « effectué » | `regle` | aucun |
| `reglement_demande` | réponse « rejeté » | `coordonnees_a_rectifier` | aucun |
| `coordonnees_a_rectifier` | nouvel IBAN de l'assurée | `reglement_demande` | nouvelle commande `regler` |

Le domaine ne sait ni envoyer un message, ni lire l'heure. Il note ses
effets, et le cas d'usage les emporte dans la transaction qui enregistre le
sinistre : les commandes dans l'outbox, les échéances dans leur table.

```go
func (s *Sinistre) demanderReglement(maintenant time.Time) {
	s.reglements++
	s.relances = 0
	s.etat = ReglementDemande
	s.commandes = append(s.commandes, s.reglement())
	s.planifier(RelanceReglement, maintenant.Add(DelaiReponseReglement), s.Demande())
	s.tracer(maintenant, "règlement %s demandé : %s sur %s", s.Demande(), s.indemnite, s.iban.Masque())
}
```

C'est l'outbox du chapitre V.4, pour des commandes cette fois : si le
processus s'arrête après la transaction, la commande part au redémarrage ;
s'il s'arrête avant, ni le sinistre ni la commande n'existent. Jamais l'un
sans l'autre.

## Des commandes, par la messagerie

Une commande n'est pas un fait. Elle a un destinataire, elle attend une
réponse, et une fois traitée elle n'a plus de raison d'exister : c'est le
cas de la messagerie du chapitre V.4.1. Les commandes de la saga passent donc
par **NATS JetStream**, dans deux streams en rétention « file de travail »
(*WorkQueuePolicy*), d'où un message disparaît dès qu'il est acquitté :

| Stream | Sujets | Écrit par | Lu par |
|---|---|---|---|
| `INDEMNISATION` | `indemnisation.regler`, `indemnisation.annuler`, `indemnisation.recouvrer` | le relais de l'outbox de Sinistres | Indemnisation |
| `SINISTRES` | `sinistres.reglement-effectue`, `-rejete`, `-annule` | Indemnisation | le worker de Sinistres |

L'enveloppe reste CloudEvents en mode binaire, mais avec la règle de nommage
du binding NATS : `ce-type`, `ce-id`, et `ce-datacontenttype` pour le type
de `data`, là où le binding Kafka écrivait `ce_type` et `content-type`. Ce
binding NATS est encore en brouillon dans la spécification (version
1.0.3-wip).

Chaque commande porte un **identifiant de demande** : `S-000001/R1` pour le
premier règlement du sinistre S-000001, `S-000001/R2` pour le suivant.
C'est la clé d'idempotence d'Indemnisation : une demande reçue deux fois
n'est payée qu'une fois, et reçoit deux fois la même réponse. Ce n'est pas
l'identifiant du message (`ce-id`) : une demande renvoyée est un nouveau
message, mais la même demande (page [V.5.3](../delais/)).

## La démonstration : la saga sur le système complet

Le script lance le système du chapitre V.4, avec NATS et un simulateur
d'Indemnisation (`exemples/indemnisation`, un seul fichier, qui « vire »
l'argent dans une table et rejette les comptes d'une liste)
([`demo.sh`](demo.sh), [`../../integration/systeme.sh`](../../integration/systeme.sh),
[`resultats.txt`](resultats.txt)). Mme Martin déclare son sinistre :

```text
== 1. Mme Martin déclare un dégât des eaux
POST /v1/sinistres → 201 {"numero":"S-000001","etat":"en_expertise","iban":"FR76 **** **** 0189"}
échéances posées :
  relance_expert le 30/12/2026
  escalade_expertise le 09/01/2027
```

Sinistres a vérifié la couverture dans sa propre base, sans appeler
Contrats, et posé deux échéances, à 10 et 20 jours. L'IBAN n'est jamais
rendu en entier par l'API. L'expert passe :

```text
== 2. L'expert chiffre les dommages à 3 450 € ; Sinistres demande le règlement à Indemnisation
POST expertise → 200 {"etat":"reglement_demande","indemnite_centimes":200000}
réglé 110 ms après la réponse de l'API
  déclaration : degat-des-eaux le 18/12/2026
  expertise : dommages 3 450,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 2 000,00 €
  règlement S-000001/R1 demandé : 2 000,00 € sur FR76 **** **** 0189
  règlement S-000001/R1 effectué le 20/12/2026
```

L'indemnité suit la règle des conditions générales, écrite au chapitre
IV.1 avec les objets-valeurs : 3 450 € moins 300 € de franchise, plafonnés
à 2 000 €. L'API répond aussitôt `reglement_demande` : elle n'a fait
qu'écrire le sinistre et la commande dans sa base. Le reste se fait en
arrière-plan : le relais publie la commande, Indemnisation paie et répond,
et le worker applique la réponse. Le tout prend 110 ms ici, sur une
machine. L'assurée, elle, le voit en temps réel : le dossier est réglé.

## Ce que la saga refuse, et ce qu'elle reprend

Un vol, que le contrat ne couvre pas, ne lance aucune saga :

```text
== 3. Un vol, que le contrat ne couvre pas
POST /v1/sinistres → 201 {"numero":"S-000002","etat":"refuse","motif":"contrat H-1042, vol : garantie non souscrite"}
```

Le dossier existe, refusé, avec son motif : un refus est une décision, qui
se trace et se conteste, pas une erreur 422.

La banque, elle, peut refuser un virement que Sinistres ne pouvait pas
prévoir : l'IBAN est valide (sa clé de contrôle est juste), mais le compte
est clos.

```text
== 4. Le compte de l'assuré est clos : la banque rejette le virement
après le rejet : {"etat":"coordonnees_a_rectifier","motif":"la banque refuse le virement : compte clos"}
PUT coordonnees → 200 {"etat":"reglement_demande"}
  déclaration : degat-des-eaux le 18/12/2026
  expertise : dommages 1 200,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 900,00 €
  règlement S-000003/R1 demandé : 900,00 € sur FR76 **** **** 0143
  règlement S-000003/R1 rejeté : la banque refuse le virement : compte clos ; coordonnées à rectifier
  coordonnées rectifiées : FR76 **** **** 0189
  règlement S-000003/R2 demandé : 900,00 € sur FR76 **** **** 0189
  règlement S-000003/R2 effectué le 20/12/2026
```

Le rejet n'est pas une panne à réessayer : réessayer le même virement
donnerait le même rejet. C'est une réponse métier, qui fait passer le
dossier dans un état où il attend quelque chose de l'assurée. Son nouvel
IBAN ouvre une **nouvelle demande**, `R2` : la première reste close, avec
son rejet, dans les livres d'Indemnisation comme dans l'historique du
sinistre.

## Indemnisation arrêtée

```text
== 5. Indemnisation s'arrête ; la commande attend dans sa file
2 s plus tard : {"numero":"S-000004","etat":"reglement_demande"} ; messages dans le stream INDEMNISATION : 1
Indemnisation redémarrée : réglé 270 ms après le redémarrage ; messages dans le stream INDEMNISATION : 0
```

Sans Indemnisation, Sinistres continue : le rapport est enregistré, la
commande attend dans le stream `INDEMNISATION`. Au redémarrage,
Indemnisation la lit, paie et répond ; le message disparaît du stream dès
qu'il est acquitté. Avec un appel HTTP, Sinistres aurait dû choisir entre
échouer et réessayer lui-même, sans savoir si le premier appel avait payé.

```text
== 6. Ce qu'Indemnisation a payé
  S-000001/R1  effectue   2000 €  (reçue 1 fois)
  S-000003/R1  rejete     900 €  (reçue 1 fois)
  S-000003/R2  effectue   900 €  (reçue 1 fois)
  S-000004/R1  effectue   500 €  (reçue 1 fois)

== 7. Messagerie et journal, après coup
commandes restées dans le stream INDEMNISATION : 0
réponses restées dans le stream SINISTRES      : 0
événements gardés dans le journal contrats     : 1
```

Les deux familles du chapitre V.4.1, côte à côte. Les commandes et les
réponses ont disparu une fois traitées : elles ne servent plus à rien, et
l'historique du dossier est dans le sinistre. Le journal de Contrats garde
sa souscription, pour le prochain consommateur qui voudra la relire.

| | Les commandes de la saga | Les réponses |
|---|---|---|
| Si le traitement échoue | rendue à JetStream, relivrée seule après un délai | idem ; les autres réponses passent |
| L'ordre | une à la fois chez Indemnisation | sans importance : chaque réponse nomme sa demande, et le sinistre écarte celle qui ne porte pas sur la demande en cours |
| Un doublon | même demande : même réponse, aucun second virement | même `ce-id` : écarté par la boîte de réception ; sinon, sans effet sur un sinistre déjà avancé |
