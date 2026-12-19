---
title: "II.4.1 Raconter un cas"
weight: 1
---

# II.4.1 Raconter un cas

## Le principe

Le **Domain Storytelling**, décrit par Stefan Hofer et Henning Schwentner,
fait raconter **un cas concret**, pas une procédure générale, par quelqu'un
qui le vit. Pendant qu'il raconte, un modérateur dessine le récit, phrase
par phrase, avec trois sortes de symboles :

- des **acteurs** : une personne, un rôle, ou un système ;
- des **objets de travail** : ce que les acteurs se passent, créent ou
  consultent (un contrat, une déclaration, des photos) ;
- des **activités** : des flèches numérotées, une par phrase, qui donnent
  l'ordre du récit.

Chaque phrase a la même forme : *un acteur* **fait quelque chose** avec
*un objet*, éventuellement *pour un autre acteur*. Le conteur voit le dessin
se construire et corrige au fur et à mesure : « Non, je ne lis pas le numéro
de contrat, l'assuré ne l'a jamais. »

## La déclaration par téléphone

La compagnie invite une téléconseillère, que personne n'avait conviée à
l'Event Storming. On lui demande de raconter le dernier appel qu'elle a
traité. Le récit est noté dans `recit.yaml` ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

![Le récit en huit phrases : l'assuré raconte le sinistre à la téléconseillère, qui cherche le contrat dans la gestion des contrats, saisit la déclaration dans l'outil sinistres, qui ouvre le dossier ; elle lit le numéro de dossier à l'assuré ; l'assuré lui envoie ses photos par courriel, elle les transfère au gestionnaire, qui les rattache dans l'outil.](recit.svg)

```text
Récit : Déclarer un sinistre par téléphone (8 phrases)
 1. Assuré raconte le sinistre → Téléconseillère
 2. Téléconseillère cherche le contrat → Gestion des contrats
      (par nom et adresse, l'assuré n'a jamais son numéro de contrat)
 3. Téléconseillère saisit la déclaration → Outil sinistres
 4. Outil sinistres ouvre le dossier de sinistre
 5. Téléconseillère lit le numéro de dossier → Assuré
 6. Assuré envoie par courriel les photos → Téléconseillère
      (à son adresse personnelle, faute de mieux)
 7. Téléconseillère transfère les photos → Gestionnaire
 8. Gestionnaire rattache les photos → Outil sinistres
Objets de travail (6) : le sinistre, le contrat, la déclaration, le dossier de sinistre, le numéro de dossier, les photos
```

Le programme vérifie que chaque acteur du récit est déclaré, et que chaque
acteur déclaré apparaît ; il liste les objets de travail, qui sont autant de
mots pour le glossaire.

## Ce que le récit révèle

Trois choses apparaissent, que le mur d'Event Storming ne montrait pas.

1. **Un acteur oublié.** La téléconseillère n'était sur aucun post-it : elle
   n'est ni assurée, ni gestionnaire. C'est pourtant elle qui saisit une
   bonne partie des déclarations. La réponse au point chaud est là : la
   téléconseillère saisit, et l'outil doit être fait pour elle aussi.
2. **Une recherche qui n'était pas prévue.** L'assuré ne connaît pas son
   numéro de contrat ; on le retrouve par son nom et son adresse. C'est une
   lecture à ajouter au processus, et une question pour la
   [partie III](../../../decouper/) : le contexte des sinistres peut-il
   chercher dans les contrats ?
3. **Un contournement.** Les photos arrivent par courriel, sur la boîte
   personnelle de la téléconseillère, puis sont transférées à la main. Le
   travail réel s'écarte de la procédure, et transporte des données
   personnelles dans une boîte qui n'est pas faite pour cela. La
   [partie VII](../../../securiser/) s'en souviendra.

> [!TIP]
> Faites raconter un cas réel et récent (« le dernier appel ») plutôt que la
> procédure (« comment on traite un appel »). La procédure décrit ce qui
> devrait se passer ; le cas réel, ce qui se passe, contournements compris.

## Quand l'utiliser

| | Event Storming | Domain Storytelling |
|---|---|---|
| Portée | tout un domaine, ou tout un processus | un cas, un parcours |
| Participants | une douzaine, plusieurs métiers | un conteur, un modérateur, quelques auditeurs |
| Durée | une demi-journée ou plus | une heure |
| Ce qu'il apporte | les événements, les phases, les règles | les acteurs, les objets, le travail réel |
| Point faible | le détail d'un cas se perd dans la foule | ne voit qu'un cas à la fois |

Les deux se complètent : l'Event Storming montre où sont les points chauds,
le Domain Storytelling va voir de près.

Suite : [Préciser une règle par des exemples](../carte/).
