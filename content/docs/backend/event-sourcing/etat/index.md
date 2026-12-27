---
title: "V.11.1 Ce que l'état oublie"
weight: 1
---

# V.11.1 Ce que l'état oublie

## Le dossier de Mme Martin

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
joue le dossier de Mme Martin par le vrai service, sur un vrai PostgreSQL,
avec une horloge qu'on avance à la main. Indemnisation est simulé : ses
réponses arrivent comme des messages, par `HandleReponse`.

```text
  1. Le dossier de Mme Martin, joué par le service
     16/03 déclaré : dégât des eaux du 14/03, IBAN FR76 3000 6000 0112 3456 7890 189
     17/03 rapport de l'expert : dommages 2 000,00 € ; règlement S-000001/R1 demandé
     18/03 Indemnisation : virement S-000001/R1 rejeté, compte clos
     02/04 l'assurée donne un nouvel IBAN : FR76 3000 4000 0312 3456 7890 143 ; règlement S-000001/R2 demandé
     03/04 Indemnisation : virement S-000001/R2 effectué
```

Rien d'exceptionnel : une banque qui rejette un virement vers un compte
clos, une assurée qui met deux semaines à donner son nouveau RIB. La saga
du chapitre [V.5](../../indemnisation/) l'a prévu : l'état
`coordonnees_a_rectifier`, puis une deuxième demande, `R2`, qu'Indemnisation
ne confond pas avec la première.

## Ce que la base garde

Le dossier est rangé comme depuis le chapitre V.4 : un document JSON dans
la table `sinistres`, réécrit à chaque commande, avec une version pour le
verrou optimiste.

```text
  2. Rangé par son état : la ligne de la table sinistres
     etat regle, version 5, 2 règlements demandés, motif « compte clos »
     iban FR7630004000031234567890143 : le dernier donné, le seul gardé
     dommages 2 000,00 €, indemnité 1 700,00 €
     historique, en phrases :
       16/03 déclaration : degat-des-eaux le 14/03/2026
       17/03 expertise : dommages 2 000,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 1 700,00 €
       17/03 règlement S-000001/R1 demandé : 1 700,00 € sur FR76 **** **** 0189
       18/03 règlement S-000001/R1 rejeté : compte clos ; coordonnées à rectifier
       02/04 coordonnées rectifiées : FR76 **** **** 0143
       02/04 règlement S-000001/R2 demandé : 1 700,00 € sur FR76 **** **** 0143
       03/04 règlement S-000001/R2 effectué le 03/04/2026
```

Le médiateur pose ses questions à cette ligne :

| Question | Ce que l'état répond |
|---|---|
| Sur quel compte est parti le premier virement ? | l'état n'a qu'un IBAN, le dernier : le premier a été écrasé le 2 avril |
| De combien ? | l'indemnité d'aujourd'hui, 1 700,00 € ; que le premier virement portait la même somme, seule une phrase de l'historique le dit |
| Pourquoi a-t-il été rejeté ? | `motif « compte clos »`, resté là parce que rien ne l'a effacé ; un nouveau rejet l'aurait remplacé |
| Combien de jours bloqué ? | une soustraction entre deux lignes d'historique, si on sait lesquelles chercher |
| Où en était le dossier le 25 mars ? | l'état ne le sait pas : il n'a jamais qu'un présent |

L'historique sauve une partie des réponses. Mais il a été écrit pour
l'écran de l'assurée : des **phrases**, avec l'IBAN masqué (`FR76 **** ****
0189`), la nature en code (`degat-des-eaux`), des dates à extraire du
texte. On peut le lire ; on ne peut pas raisonner dessus. Et le jour où
quelqu'un reformule une phrase, les anciens dossiers ne la disent plus de
la même façon.

## Ce que portent les outbox

Les dossiers publient pourtant ce qui leur arrive : une commande pour
Indemnisation dans `watermill_outbox`, un événement du journal des
sinistres dans `watermill_journal` (chapitres V.5 et V.6). La
démonstration les compte avant le passage du relais :

```text
  3. Ce que portent les outbox, en attendant le relais (qui les efface, DeleteOnAck)
     watermill_outbox, les commandes pour Indemnisation : 2
     watermill_journal, les événements publiés : 7
     l'événement reglement-rejete (rang 4) : état coordonnees_a_rectifier, motif « compte clos », indemnité 1 700,00 € ; un IBAN : false
```

Ces tables sont des **files d'attente**, pas des archives : le relais
efface chaque message une fois envoyé (`DeleteOnAck: true` dans
[`outbox.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/commandes/outbox.go)
et
[`journal.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/messaging/journal.go)).
Les commandes, qui portaient l'IBAN, partent chez Indemnisation et
disparaissent. Le journal, lui, est gardé sans limite dans le topic
`sinistres` ; mais un événement publié porte ce que Sinistres a choisi de
montrer aux autres contextes : le résumé du dossier, **sans l'IBAN**. C'est
le langage publié du chapitre [III.3](../../../decouper/carte/), fait pour
les lecteurs d'à côté, pas pour l'audit du dossier lui-même.

## Les mêmes questions, posées aux faits

Le test rejoue le même dossier, rangé cette fois par ses faits (la
page suivante dit comment). Chaque commande ajoute une ou plusieurs lignes
à la table `faits_sinistres` ; aucune ligne n'est jamais réécrite.

```text
  4. Le même dossier, rangé par ses faits : la table faits_sinistres
     1  16/03  declare                v1  {"iban": "FR7630006000011234567890189", "nature": "degat-des-eaux", "numero": "S-000001", "contrat": "H-1042", "survenu": "2026-03-14", "garantie": {…}}
     2  17/03  expertise              v2  {"retenus_centimes": 200000, "dommages_centimes": 200000, "indemnite_centimes": 170000}
     3  17/03  reglement-demande      v1  {"iban": "FR7630006000011234567890189", "demande": "S-000001/R1", "montant_centimes": 170000}
     4  18/03  reglement-rejete       v1  {"motif": "compte clos", "demande": "S-000001/R1"}
     5  02/04  coordonnees-rectifiees v1  {"iban": "FR7630004000031234567890143"}
     6  02/04  reglement-demande      v1  {"iban": "FR7630004000031234567890143", "demande": "S-000001/R2", "montant_centimes": 170000}
     7  03/04  regle                  v1  {"demande": "S-000001/R2", "effectue_le": "2026-04-03T09:00:00Z"}
```

Chaque ligne est un **fait** : ce qui est arrivé, sa date, son rang dans
la vie du dossier, et les données qui le décrivent, pas une phrase. La
colonne `v1`, `v2` est la forme du document ; la page
[V.11.3](../prix/) dira à quoi elle sert. L'IBAN y est ici en clair parce
que la démonstration tourne sans le coffre du chapitre
[VII.5](../../../securiser/donnees/) ; avec lui, il est scellé, comme dans
le document du dossier.

Les questions du médiateur deviennent des requêtes :

```text
  5. Les questions du médiateur, posées aux faits
     17/03 : règlement S-000001/R1, 1 700,00 € sur FR76 3000 6000 0112 3456 7890 189
     18/03 : virement S-000001/R1 rejeté (compte clos)
     02/04 : nouvel IBAN, 15 jours après le rejet
     02/04 : règlement S-000001/R2, 1 700,00 € sur FR76 3000 4000 0312 3456 7890 143
     03/04 : virement S-000001/R2 effectué
     le dossier au 25/03, rejoué : 4 faits, état coordonnees_a_rectifier, IBAN FR76 3000 6000 0112 3456 7890 189
     le dossier au 03/04, rejoué : 7 faits, état regle, IBAN FR76 3000 4000 0312 3456 7890 143
```

Les deux dernières lignes répondent à la question que l'état ne pouvait
pas traiter. Le dossier au 25 mars n'a été stocké nulle part : il est
**refait**, en rejouant les quatre faits datés d'avant, avec le même code
que celui qui lit le dossier chaque jour. Il était en attente d'un nouvel
IBAN, et c'est le premier compte qu'il connaissait.

## Ce qui a changé, et ce qui n'a pas changé

Le service n'a pas bougé : la même déclaration, les mêmes commandes, les
mêmes réponses d'Indemnisation, les mêmes outbox. L'agrégat non plus, vu
de dehors : il décide de la même façon, et la page suivante le prouve sur
six mois de dossiers. Ce qui change est ce que le dépôt garde :

| | Rangé par son état | Rangé par ses faits |
|---|---|---|
| Ce qui est écrit à chaque commande | le dossier entier, à la place de l'ancien | les faits nouveaux, à la suite des anciens |
| Le passé | des phrases d'historique | des faits datés et typés |
| La question « où en était-il le 25 mars ? » | sans réponse | rejouer les faits jusqu'au 25 mars |
| Lire le dossier | lire une ligne | lire ses faits et les rejouer |

C'est la définition de l'***event sourcing*** : les faits sont la vérité,
l'état en est une conséquence. La page suivante l'écrit dans l'agrégat et
dans PostgreSQL.
