---
title: "II.1.1 Préparer l'atelier"
weight: 1
---

# II.1.1 Préparer l'atelier

## Qui inviter

La règle est simple : **les bonnes personnes dans la même pièce**. Celles qui
ont les questions (les développeurs) et celles qui ont les réponses (les
experts du métier), mais surtout des experts de **plusieurs** métiers : c'est
aux frontières entre métiers que les malentendus se cachent.

| Rôle | Pourquoi il est là |
|---|---|
| Experts du métier | ils connaissent l'histoire ; chacun un morceau |
| Développeurs | ils vont écrire le logiciel, et posent les questions naïves |
| Un responsable qui décide | pour trancher quand un désaccord bloque |
| Un facilitateur | il tient le temps, relance, n'écrit pas l'histoire à la place des autres |

À la compagnie : un souscripteur, une gestionnaire de contrats, deux
gestionnaires de sinistres, un expert, une comptable, cinq développeurs et une
facilitatrice. Une douzaine de personnes ; au-delà, les conversations se
fragmentent.

> [!WARNING]
> L'atelier rate quand les experts manquent. Des développeurs seuls devant le
> mur produisent leur propre idée du métier, avec assurance : c'est
> exactement les trois calculs faux du [chapitre I.1](../../../comprendre/pourquoi-ddd/).

## Le mur et le matériel

- **Un long mur** couvert de papier, plusieurs mètres : l'histoire de bout en
  bout doit tenir sans qu'on manque de place. Pas de table au milieu : on
  travaille debout.
- **Des post-it de plusieurs couleurs**, en quantité, et un feutre par
  personne.
- **Pas de chaises**, ou presque : un atelier debout reste vivant.
- À distance, un tableau blanc en ligne remplace le mur ; c'est moins fluide,
  mais cela marche.

## La légende

Chaque couleur a un sens. La vue d'ensemble n'en utilise que quatre ; les
autres arrivent aux niveaux suivants (chapitres II.2 et II.3).

![La légende de l'Event Storming sur deux moments d'un sinistre : une lecture verte « Dossier du sinistre », un acteur jaune « Gestionnaire », une commande bleue « Missionner un expert », un agrégat jaune pâle « Dossier de sinistre », un événement orange « Expert missionné », une politique violette, puis une seconde commande traitée par un système externe rose, et un point chaud rouge.](legende.svg)

| Post-it | Ce qu'il représente | Niveau |
|---|---|---|
| **Événement** (orange) | un fait du métier, au passé : « Expert missionné » | dès la vue d'ensemble |
| **Point chaud** (rouge) | une question, un désaccord, un problème connu | dès la vue d'ensemble |
| **Acteur** (petit, jaune) | la personne ou le rôle à l'origine d'un événement | dès la vue d'ensemble |
| **Système externe** (rose) | un système hors de notre périmètre : la banque, un service SMS | dès la vue d'ensemble |
| **Commande** (bleu) | une intention, une décision : « Missionner un expert » | processus |
| **Politique** (violet) | une règle réactive : « Dès qu'un expert est missionné, prévenir l'assuré » | processus |
| **Lecture** (vert) | l'information dont l'acteur a besoin pour décider | processus |
| **Agrégat** (grand, jaune pâle) | ce qui reçoit la commande et garde les règles | conception |

Cette légende est elle-même un tableau, vérifié par le programme
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
  ok      chaque événement est un fait passé
  ok      chaque commande produit un événement
  ok      chaque commande a un déclencheur (acteur ou politique)
  ok      chaque événement a une cause (commande ou système externe)
  ok      chaque politique réagit à un événement
  ok      chaque politique déclenche une commande
  ok      chaque commande est traitée par un agrégat ou un système
```

## La seule règle du début

Au début de l'atelier, une seule règle : **un événement est un fait passé,
qui compte pour le métier**. « Sinistre déclaré », pas « Déclarer un
sinistre » ni « Déclaration ». Le passé oblige à dire ce qui s'est
réellement produit, et le métier sait le reconnaître. Un fait technique
(« Ligne insérée en base ») n'a rien à faire sur le mur : aucun gestionnaire
ne le reconnaîtrait.

Le reste (ordre, doublons, vocabulaire) se règle ensuite, mur en main.

Suite : [La ligne de temps](../ligne-temps/).
