---
title: "III.5 La couche anticorruption"
bookCollapseSection: true
weight: 5
---

# Chapitre III.5 — La couche anticorruption

La carte du chapitre III.3 place une **couche anticorruption** entre la
gestion historique et le contexte Contrats. Ce chapitre la construit. Elle
répond à une question que toute refonte rencontre : comment travailler avec
un système qu'on ne peut ni changer ni éteindre tout de suite, sans que son
modèle n'envahisse le nouveau ?

## Le fil rouge : neuf cent mille contrats dans l'ancien système

Les contrats souscrits avant la refonte vivent encore dans l'ancien système
de gestion. Il les exporte chaque nuit dans un fichier à codes : `CD_ETAT=09`,
`LST_GAR=INC,DDE`, `MT_PRIME=000041200`. Le contexte Contrats doit les
connaître : un sinistre peut être déclaré sur l'un d'eux demain matin.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le nouveau code lit les codes historiques là où il en a besoin | `CD_ETAT == "09"` se retrouve dans dix fichiers ; le modèle devient celui de l'ancien système |
| L'export contient une valeur inattendue | Le programme la devine, ou la laisse passer, et un contrat faux entre dans le modèle |
| L'ancien système ajoute un code | Il faut retrouver tous les endroits qui lisaient les codes |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/anticorruption`) :

| Mesure | Résultat |
|---|---|
| Export de la nuit | 9 enregistrements, 5 colonnes codées |
| Traduits en contrats | 5 |
| Refusés par la traduction | 2 : une date impossible, une garantie inconnue |
| Refusés par les invariants du contrat | 2 : résilié sans date, prime nulle |
| Export après une évolution de l'ancien système | 2 refus nets, nommant le code nouveau ; aucun contrat faux |

## Plan du chapitre

1. [Le système historique](historique/) : son export, ses codes, et le
   risque d'adopter son modèle.
2. [Traduire à la frontière](traduction/) : la couche, ses tables, et ce
   qu'elle refuse.
3. [Faire vivre la couche](evolution/) : les tests, un export qui change,
   et l'extinction progressive de l'ancien système.
