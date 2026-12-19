---
title: "II.1 Event Storming, la vue d'ensemble"
bookCollapseSection: true
weight: 1
---

# Chapitre II.1 — Event Storming, la vue d'ensemble

L'Event Storming est un atelier inventé par Alberto Brandolini. On réunit
devant un long mur ceux qui connaissent le métier et ceux qui vont écrire le
logiciel, et on raconte l'histoire du domaine avec des post-it orange : un
post-it par **événement**, un fait qui s'est produit et qui compte pour le
métier. La **vue d'ensemble** (*Big Picture*) est le premier niveau : toute
l'histoire, de bout en bout, sans entrer dans le détail.

## Le fil rouge : une demi-journée devant le mur

La compagnie réunit un souscripteur, une gestionnaire de contrats, deux
gestionnaires de sinistres, un expert, une comptable, et cinq développeurs.
Personne, dans la salle, ne connaît toute l'histoire : chacun en connaît un
morceau.

| Situation | Ce qui peut mal tourner |
|---|---|
| Chacun colle ses post-it à sa façon | Des actions (« Déclarer un sinistre »), des noms (« Calcul du tarif ») au lieu d'événements |
| Deux métiers décrivent la même chose avec deux mots | Des doublons que personne ne voit, et deux modèles plus tard |
| Les désaccords se règlent à voix haute | La question disparaît avec la réunion, sans réponse |

Dans ce livre, le mur est un fichier : chaque post-it est une ligne de
`tableau.yaml`. Le programme `exemples/tableau` en dessine le schéma, et
vérifie les règles de l'atelier.

| Tableau | Colonnes | Événements au passé | Phases | Points chauds |
|---|---|---|---|---|
| Premier jet, après vingt minutes | 8 | ❌ 4 post-it refusés | 1 | 0 |
| Vue d'ensemble, après l'atelier | 28 | ✅ | 6 | 8 |

## Plan du chapitre

1. [Préparer l'atelier](atelier/) : qui inviter, le mur, les couleurs des
   post-it, et la seule règle qui compte au début.
2. [La ligne de temps](ligne-temps/) : de l'exploration chaotique au mur
   ordonné, les événements pivots, les acteurs et les points chauds.
3. [Lire le tableau](lecture/) : ce que le mur apprend sur les contextes,
   les questions ouvertes, et le choix du processus à creuser.
