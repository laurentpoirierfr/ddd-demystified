---
title: "II.1.2 La ligne de temps"
weight: 2
---

# II.1.2 La ligne de temps

## L'exploration chaotique

La facilitatrice lance l'atelier par une consigne : « Écrivez les événements
de votre métier, un par post-it, et collez-les sur le mur, à peu près dans
l'ordre du temps. » Pendant vingt minutes, chacun écrit en silence et colle.
C'est voulu : personne n'attend l'avis des autres, et l'on obtient en peu de
temps beaucoup de matière, désordonnée.

Voici un extrait du mur à ce moment-là, recopié dans `brouillon.yaml` :

![Le premier jet : huit post-it orange alignés, dont « Calcul du tarif », « Paiement de la prime », « Déclarer un sinistre » et « Envoi de l'attestation ».](brouillon.svg)

Le programme le refuse ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
  ÉCHEC   chaque événement est un fait passé
            colonne 2 : « Calcul du tarif »
            colonne 4 : « Paiement de la prime »
            colonne 5 : « Déclarer un sinistre »
            colonne 7 : « Envoi de l'attestation »
```

Quatre post-it sur huit ne sont pas des événements. « Déclarer un sinistre »
est une action ; « Calcul du tarif » et « Paiement de la prime » sont des
noms, qui ne disent pas si la chose a eu lieu. La facilitatrice demande pour
chacun : « Qu'est-ce qui s'est passé, exactement ? » Les réponses sont plus
riches que les post-it : le paiement de la prime devient deux événements,
« Prime encaissée » et « Prime impayée », et le second ouvre toute une
histoire de relances.

> [!NOTE]
> Le programme reconnaît un participe passé à sa terminaison (« déclaré »,
> « souscrit », « reçu », « ouvert »). C'est une heuristique, pas une
> analyse grammaticale : elle se trompe parfois, dans les deux sens. Sur un
> vrai mur, c'est la facilitatrice qui pose la question.

## Remettre de l'ordre

Une fois le mur rempli, le groupe fait passer l'histoire de gauche à droite,
et discute :

- **l'ordre** : « Le risque est-il accepté avant ou après l'envoi du
  devis ? » Le souscripteur et la gestionnaire ne sont pas d'accord ; on
  colle les deux versions, et un point chaud ;
- **les doublons** : « Contrat souscrit » et « Police émise » désignent le
  même fait, vu par deux métiers. On garde un seul post-it, et le mot
  retenu entre dans le glossaire ;
- **les trous** : entre « Dommages chiffrés » et « Indemnité versée », il
  manque la décision de prise en charge, et le décompte. Ce sont les
  événements les plus importants du métier des sinistres, et personne ne les
  avait écrits, parce qu'ils allaient de soi.

## Événements pivots, acteurs, systèmes

Trois enrichissements rendent le mur lisible.

1. **Les événements pivots** marquent un changement de phase : après
   « Contrat souscrit », on ne parle plus de devis mais de contrat ; après
   « Sinistre déclaré », d'un dossier. On trace une barre verticale devant
   chacun, et on nomme la phase.
2. **Les acteurs** : qui est à l'origine de l'événement ? Le prospect,
   l'assuré, le gestionnaire, l'expert.
3. **Les systèmes externes** : ce qui n'est pas à nous. La banque encaisse
   les primes et verse les indemnités ; l'assureur adverse rembourse lors
   d'un recours.

## Les points chauds

Chaque fois qu'une discussion s'enlise, la facilitatrice colle un post-it
rouge, avec la question, et l'on passe à la suite. Un point chaud n'est pas
un échec de l'atelier : c'est son produit le plus précieux. Il dit où le
métier lui-même n'est pas clair, ou pas d'accord.

## Le mur à la fin de l'atelier

![Le mur de la compagnie en quatre rangées de post-it : six phases (souscription, vie du contrat, sinistre, indemnisation, recours, fin du contrat), 28 événements orange, des acteurs jaunes, des systèmes externes roses comme la banque, et huit points chauds rouges.](tableau.svg)

```text
Tableau : Compagnie d'assurance, vue d'ensemble (niveau vue-ensemble, 28 colonnes)
  ok      chaque événement est un fait passé
Post-it : 28 événements, 12 acteurs, 6 systèmes, 8 points chauds
Phases (6) : Souscription → Vie du contrat → Sinistre → Indemnisation → Recours → Fin du contrat
```

Ce mur est simplifié pour tenir dans une page. Un vrai mur de vue d'ensemble
compte souvent bien plus d'événements ; ce qui compte est la méthode, pas le
nombre.

Suite : [Lire le tableau](../lecture/).
