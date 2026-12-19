---
title: "II.1.3 Lire le tableau"
weight: 3
---

# II.1.3 Lire le tableau

## Ce que le mur apprend

Une fois l'histoire en place, le groupe prend du recul et lit le mur. Trois
choses en sortent : des frontières probables, des questions, et des mots.

## Les phases, des frontières probables

Le programme résume les phases délimitées par les événements pivots
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Phases (6) : Souscription → Vie du contrat → Sinistre → Indemnisation → Recours → Fin du contrat
```

Les phases ne sont pas encore des contextes délimités, mais elles en sont
de bons candidats : à chaque pivot, le vocabulaire change, les acteurs
changent, et l'objet principal change (un devis, un contrat, un dossier, un
décompte). Comparées aux quatre services annoncés au
[chapitre I.3](../../../comprendre/demarche/application/) :

| Phase du mur | Service pressenti | Remarque |
|---|---|---|
| Souscription | Souscription | concorde |
| Vie du contrat | Contrats | concorde |
| Sinistre | Sinistres | concorde |
| Indemnisation | Indemnisation | concorde |
| Recours | ? | absent de l'hypothèse : avec l'indemnisation, ou à part ? |
| Fin du contrat | Contrats | la résiliation est une phase pour l'assuré, pas forcément un contexte |

Le mur confirme l'essentiel, et pose une question que l'hypothèse avait
ignorée : où vivent les recours ? La [partie III](../../../decouper/)
tranchera.

## Les points chauds, une liste de questions

```text
Questions ouvertes (points chauds) :
  - Qui valide un tarif hors grille ?
  - Délai pour un risque aggravé ?
  - La prime change-t-elle en cours d'année ?
  - Combien de relances avant suspension ?
  - Déclaration par téléphone, qui la saisit ?
  - Contrat résilié depuis, couvert ?
  - Plafond de délégation du gestionnaire ?
  - Qui peut réviser une décision ?
```

Chaque question repart avec un nom : l'expert qui y répondra, avant la date
du prochain atelier. Certaines ont déjà une réponse : « Contrat résilié
depuis, couvert ? » est le malentendu du [chapitre I.1](../../../comprendre/pourquoi-ddd/),
et la réponse est oui, si le sinistre est survenu avant la fin. D'autres
touchent la sécurité : « Plafond de délégation du gestionnaire ? » et « Qui
peut réviser une décision ? » reviendront dans la
[partie VII](../../../securiser/).

## Les mots, un glossaire qui grandit

Chaque doublon résolu, chaque mot discuté entre dans le glossaire : « Contrat
souscrit » plutôt que « Police émise », « prise en charge décidée » pour la
décision du gestionnaire, « décompte » pour le calcul. Le
[chapitre II.5](../../) en fait le langage omniprésent.

## Choisir le processus à creuser

La vue d'ensemble ne se transforme pas en code. Elle sert à choisir où
creuser. Le groupe vote : chacun colle deux pastilles sur les points chauds
qui lui coûtent le plus. Les votes se concentrent sur la phase **Sinistre** :
la déclaration par téléphone, la vérification de la garantie, le plafond de
délégation. C'est là que la compagnie perd du temps et de l'argent, et c'est
le domaine cœur pressenti.

Le chapitre II.2 reprend cette phase au niveau **processus** :
commandes, politiques, lectures, et les règles qui apparaissent.

## Ce qu'il faut retenir du chapitre

- **L'Event Storming raconte le domaine avec des événements**, des faits
  passés qui comptent pour le métier, collés sur un mur dans l'ordre du temps.
- **L'atelier réunit des experts de plusieurs métiers et les développeurs** :
  les malentendus se cachent aux frontières entre métiers.
- **Les événements pivots découpent l'histoire en phases**, qui sont de bons
  candidats pour les contextes délimités.
- **Les points chauds sont le produit le plus précieux de l'atelier** : chaque
  question repart avec le nom de l'expert qui y répondra.
- **La vue d'ensemble sert à choisir où creuser** : ici, la phase de sinistre,
  reprise au niveau processus.
