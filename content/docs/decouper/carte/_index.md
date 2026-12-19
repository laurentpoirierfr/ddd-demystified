---
title: "III.3 La carte des contextes"
bookCollapseSection: true
weight: 3
---

# Chapitre III.3 — La carte des contextes

Le chapitre III.2 a découpé la compagnie en contextes délimités. Reste à dire
comment ils se parlent : qui impose son modèle à qui, qui traduit, qui suit.
La **carte des contextes** (*context map*) dessine ces relations. Elle ne
décrit pas des appels réseau : elle décrit des rapports de force entre
modèles, et donc entre équipes.

## Le fil rouge : le plan comptable qui change

La comptabilité adopte un nouveau plan de comptes. Elle prévient l'équipe
d'indemnisation, qui s'y attendait. Mais l'équipe des contrats, qui avait
recopié les codes comptables dans son modèle, l'apprend le jour de la mise
en production ; et l'espace assuré, qui affichait les libellés des contrats
tels quels, aussi.

| Situation | Ce qui peut mal tourner |
|---|---|
| Une équipe change son modèle | Elle ne sait pas qui en dépend, ni comment |
| Une équipe adopte le modèle d'une autre sans le dire | Elle subit chaque changement, et le transmet à ceux qui la suivent |
| Deux équipes partagent du code « pour aller plus vite » | Aucune des deux ne peut plus le faire évoluer seule |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/strategie`) :

| Mesure | Résultat |
|---|---|
| Carte de la compagnie | 8 contextes, 9 relations, cohérente, 1 avertissement |
| Premier jet de carte | 3 erreurs, 1 avertissement, refusé (code de sortie 1) |
| Changement du modèle des contrats | 2 contextes touchés ; un seul change son modèle |
| Changement du modèle comptable | 4 contextes touchés ; 3 changent leur modèle, par conformisme en chaîne |
| Changement de la gestion historique | 1 contexte touché, sa couche anticorruption seulement |

## Plan du chapitre

1. [Les motifs de relation](motifs/) : partenariat, noyau partagé,
   client-fournisseur, conformiste, couche anticorruption, hôte ouvert,
   langage publié, et une carte fautive.
2. [La carte de la compagnie](compagnie/) : les huit contextes, leurs
   relations, et un choix discutable.
3. [Lire la carte](impact/) : ce que touche un changement de modèle, et où
   le changement s'arrête.
