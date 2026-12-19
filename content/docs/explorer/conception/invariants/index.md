---
title: "II.3.2 Les invariants"
weight: 2
---

# II.3.2 Les invariants

## Ce qui doit être vrai à tout instant

Un **invariant** est une règle qui doit être vraie à chaque instant, pas
seulement à la fin d'un traitement. « Un dossier n'a qu'une décision de prise
en charge » est un invariant : il n'existe aucun moment, même d'une
milliseconde, où un dossier pourrait en avoir deux. Garantir les invariants
est la raison d'être d'un agrégat : un agrégat sans invariant n'est qu'un
conteneur de données, et le programme le refuse.

Sur le mur, on écrit les invariants au dos du post-it de l'agrégat, ou sur
une feuille à côté. Dans ce livre, ils sont dans `tableau.yaml`
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Agrégats, leurs commandes et leurs invariants :
  Dossier de sinistre
    commande   Déclarer le sinistre
    commande   Vérifier la garantie
    commande   Enregistrer le rapport
    commande   Décider la prise en charge
    commande   Clore le dossier
    invariant  la garantie est vérifiée sur le contrat à la date de survenance
    invariant  une seule décision de prise en charge par dossier
    invariant  pas de décision avant la garantie confirmée
    invariant  pas de décision au-delà du plafond de délégation du gestionnaire
    invariant  un dossier clos ne change plus
  Décompte
    commande   Établir le décompte
    invariant  l'indemnité n'est jamais négative
    invariant  l'indemnité ne dépasse pas le plafond de la garantie
    invariant  chaque étape du calcul est conservée
```

## La double décision, rendue impossible

Revenons aux deux gestionnaires du fil rouge. L'invariant « une seule
décision de prise en charge par dossier » dit ce qui doit se passer : la
seconde commande « Décider la prise en charge » est **refusée**, parce que le
dossier a déjà une décision. Pour que ce refus soit fiable, il faut deux
choses :

1. **Toutes les décisions passent par l'agrégat.** Aucun programme ne doit
   pouvoir écrire une décision dans la base sans passer par le Dossier de
   sinistre. C'est ce que le modèle du
   [chapitre I.1](../../../comprendre/pourquoi-ddd/apports/) faisait déjà
   avec ses champs privés.
2. **Deux commandes simultanées ne passent pas toutes les deux.** Si les deux
   gestionnaires lisent le dossier au même instant, toutes deux voient
   « aucune décision » ; il faut que la base refuse l'une des deux
   écritures. C'est le verrou optimiste du
   [chapitre IV.3](../../../modeliser/).

## Un invariant par question

Chaque invariant de la liste est né d'une question devant le mur :

| Invariant | Question qui l'a fait naître |
|---|---|
| la garantie est vérifiée à la date de survenance | « Contrat résilié depuis, couvert ? » (vue d'ensemble) |
| une seule décision par dossier | « Et si deux gestionnaires décident en même temps ? » |
| pas de décision avant la garantie confirmée | « Peut-on décider avant que la garantie soit vérifiée ? » — « Jamais. » |
| pas de décision au-delà du plafond de délégation | le point chaud « Plafond de délégation du gestionnaire ? » |
| un dossier clos ne change plus | « Et si l'assuré envoie une facture après la clôture ? » — « On rouvre, on ne modifie pas. » |
| l'indemnité n'est jamais négative | le décompte du [chapitre I.2](../../../comprendre/assurance/sinistre/) |
| l'indemnité ne dépasse pas le plafond | la règle oubliée par l'export comptable du chapitre I.1 |
| chaque étape du calcul est conservée | « Une indemnité qui ne s'explique pas est une réclamation assurée. » |

> [!NOTE]
> Le plafond de délégation est un cas limite intéressant. C'est une règle du
> métier (un gestionnaire junior ne décide pas au-delà de 5 000 €), mais
> elle dépend de **qui** lance la commande. L'agrégat ne connaît pas les
> utilisateurs : il reçoit, avec la commande, la délégation de celui qui la
> lance, et la compare au montant. Qui fournit cette délégation, et comment
> on s'assure qu'elle n'est pas falsifiée, est une question de sécurité :
> le [chapitre VII.3](../../../securiser/) y répond.

## Ce qui n'est pas un invariant

Toutes les règles ne sont pas des invariants. « Si les dommages dépassent
1 500 €, missionner un expert » est une **politique** : elle dit ce qui doit
se passer ensuite, pas ce qui doit être vrai à tout instant. Un dossier sans
expert, avec 3 000 € de dommages estimés, est un état normal pendant
quelques minutes : celles qui séparent l'événement de la commande suivante.

| | Invariant | Politique |
|---|---|---|
| Forme | « toujours », « jamais », « au plus un » | « dès que », « si… alors » |
| Quand | à chaque modification, dans la même transaction | après un événement, plus tard |
| Si on la viole | la commande est refusée | rien ne se passe, ou trop tard |
| Où elle vit | dans l'agrégat | dans un consommateur d'événement |

Suite : [Les frontières de cohérence](../frontieres/).
