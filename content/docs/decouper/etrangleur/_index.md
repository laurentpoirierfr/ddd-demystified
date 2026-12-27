---
title: "III.6 Remplacer l'existant pas à pas"
bookCollapseSection: true
weight: 6
---

# Chapitre III.6 — Remplacer l'existant pas à pas

La couche anticorruption du chapitre III.5 fait cohabiter l'ancien système
de gestion et le contexte Contrats. Elle annonçait la suite : reprendre les
contrats un à un, puis éteindre l'ancien système. Ce chapitre fait ce
chemin, et regarde ce qui le rend sûr : à qui appartient un contrat pendant
la cohabitation, comment écrire un avenant quand deux systèmes le gardent,
et comment revenir en arrière.

## Le fil rouge : les contrats de l'export, repris un par un

| Situation | Ce qui peut mal tourner |
|---|---|
| Tout reprendre en un week-end | un défaut touche tous les contrats le lundi, et le retour arrière est un second week-end |
| Écrire chaque avenant dans les deux systèmes | une écriture échoue, l'autre est faite : les deux systèmes divergent sans bruit |
| Rendre un contrat à l'ancien système | l'ancien n'a pas les avenants faits depuis la reprise : ils sont perdus |
| Corriger un contrat dans l'ancien système | la correction se traduit, mais ne se retraduit pas à l'identique |

## Résultats clés

Les démonstrations prolongent le programme du chapitre III.5
(`exemples/anticorruption`, Go 1.27.5), sans conteneur. La simulation a une
graine fixe : ses chiffres sont les mêmes à chaque exécution.

| Mesure | Résultat |
|---|---|
| Les 9 contrats de l'export, repris un par un | 5 repris ; 4 restent dans l'ancien système, chacun avec sa raison |
| Le contrat de Mme Martin, après la reprise | le même contrat, servi par le contexte Contrats ; son avenant réécrit dans l'ancien système |
| 10 000 avenants, 1 % d'échecs, double écriture | 187 refus, 100 écritures partielles, 14 contrats divergents |
| Les mêmes, un seul propriétaire et une file | 95 refus, aucune écriture partielle, aucun écart |
| Un retour arrière avec la synchronisation retour | l'avenant gardé : 430 € |
| Le même, sans elle | l'avenant perdu : 620 € au lieu de 650 € |
| Une date corrigée dans l'ancien système | refusée : l'échéance ne fait pas l'aller-retour ; reprise après la seconde correction |

![Le figuier étrangleur : un aiguillage envoie chaque demande au propriétaire du contrat ; la reprise passe par la couche anticorruption ; une file réécrit dans l'ancien système les avenants des contrats repris](etrangleur.svg)

## Plan du chapitre

1. [Un contrat à la fois](aiguillage/) : le grand soir et le figuier
   étrangleur, l'aiguillage, la reprise d'un contrat.
2. [Un seul propriétaire](ecriture/) : la double écriture, une file vers
   l'ancien système, et ce qu'en dit la simulation.
3. [Revenir en arrière](retour/) : rendre un contrat, avec et sans la
   synchronisation retour, pendant une panne ; corriger, et la fin de
   l'ancien système.
