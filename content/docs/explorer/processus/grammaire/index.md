---
title: "II.2.1 La grammaire du processus"
weight: 1
---

# II.2.1 La grammaire du processus

## Une phrase par colonne

Au niveau processus, chaque moment de l'histoire se lit comme une phrase :

> **Un acteur**, au vu d'**une lecture**, lance **une commande** ; il en
> résulte **un événement** ; et une **politique** dit ce qui doit suivre, en
> lançant la commande suivante.

| Post-it | Question qu'il répond | Exemple |
|---|---|---|
| Acteur (jaune) | qui décide ? | Assuré |
| Lecture (vert) | avec quelle information ? | Mes contrats en cours |
| Commande (bleu) | que décide-t-il de faire ? | Déclarer le sinistre |
| Système externe (rose) | qui l'exécute, hors de chez nous ? | Cabinet d'expertise |
| Événement (orange) | que s'est-il passé ? | Sinistre déclaré |
| Politique (violet) | que doit-il se passer ensuite ? | Dès qu'un sinistre est déclaré, ouvrir le dossier |

Une politique se formule « Dès que… » ou « Si… » : elle n'a pas d'acteur
humain. Elle peut être un automatisme, ou une habitude de travail que
personne n'a jamais écrite (« Chaque matin, je regarde les dossiers ouverts
la veille »). Dans les deux cas, c'est une règle du métier.

## Six règles de grammaire

Cette phrase donne des règles que le programme vérifie. Chacune correspond à
une question que la facilitatrice pose devant le mur :

| Règle | Question devant le mur |
|---|---|
| chaque événement est un fait passé | « Qu'est-ce qui s'est passé, exactement ? » |
| chaque commande produit un événement | « Et alors ? Comment sait-on que c'est fait ? » |
| chaque commande a un déclencheur | « Qui fait ça ? Ou qu'est-ce qui le déclenche ? » |
| chaque événement a une cause | « D'où vient ce fait ? » |
| chaque politique réagit à un événement | « Dès que quoi ? » |
| chaque politique déclenche une commande | « Et que fait-on, concrètement ? » |

## Un premier passage mal formé

Voici le début de la déclaration, tel que le groupe l'a collé au premier
passage :

![Le premier passage : quatre colonnes ; « Ouvrir le dossier » n'a pas de déclencheur, « Expert missionné » n'a pas de cause, « Chiffrer les dommages » n'a pas d'événement, et la politique « Dès qu'un dossier est ouvert » ne mène à rien.](fautif.svg)

```text
  ok      chaque événement est un fait passé
  ÉCHEC   chaque commande produit un événement
            colonne 4 : « Chiffrer les dommages »
  ÉCHEC   chaque commande a un déclencheur (acteur ou politique)
            colonne 2 : « Ouvrir le dossier »
  ÉCHEC   chaque événement a une cause (commande ou système externe)
            colonne 3 : « Expert missionné »
  ok      chaque politique réagit à un événement
  ÉCHEC   chaque politique déclenche une commande
            colonne 2 : « Dès qu'un dossier est ouvert »
```

([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))

Chaque échec est une conversation :

- « Qui ouvre le dossier ? » Personne : c'est automatique dès la
  déclaration. Il manquait une politique, « Dès qu'un sinistre est
  déclaré ».
- « D'où vient “Expert missionné” ? » La gestionnaire précise qu'elle ne
  missionne pas l'expert elle-même : une règle le fait, et le cabinet
  d'expertise, un système externe, reçoit la mission. La commande
  « Missionner un expert » manquait.
- « Comment sait-on que les dommages sont chiffrés ? » Le rapport de
  l'expert arrive : c'est l'événement « Dommages chiffrés ».

## Le même morceau, corrigé

![Le morceau corrigé : quatre colonnes où chaque commande a un déclencheur et un événement, et chaque politique mène à la commande suivante.](corrige.svg)

```text
  ok      chaque événement est un fait passé
  ok      chaque commande produit un événement
  ok      chaque commande a un déclencheur (acteur ou politique)
  ok      chaque événement a une cause (commande ou système externe)
  ok      chaque politique réagit à un événement
  ok      chaque politique déclenche une commande
```

> [!TIP]
> Un programme ne remplace pas la conversation : il dit où la poser. Sur un
> vrai mur, les mêmes contrôles se font à l'œil, en relisant chaque colonne
> à voix haute comme une phrase.

Suite : [La déclaration de sinistre](../declaration/).
