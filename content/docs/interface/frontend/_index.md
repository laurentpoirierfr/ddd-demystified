---
title: "VI.2 Le frontend React"
bookCollapseSection: true
weight: 2
---

# Chapitre VI.2 — Le frontend React

Le BFF du chapitre VI.1 sert l'application de l'espace assuré et lui offre
deux API : l'écran « mon contrat », et la déclaration d'un sinistre. Ce
chapitre regarde l'application elle-même, en React. Elle ne décide de rien,
comme le BFF ; c'est justement ce qui la rend intéressante : un écran qui ne
décide pas doit être **organisé autour des tâches** de l'assuré, **suivre**
un dossier que d'autres font avancer, et **ne déclarer qu'une fois**, même
quand le réseau s'en mêle.

## Le fil rouge : Mme Martin déclare un dégât des eaux

Mme Martin ouvre son espace, déclare un dégât des eaux, et garde l'onglet
ouvert. Pendant ce temps, l'expert passe, Sinistres demande le règlement,
Indemnisation paie (chapitre V.5). Rien de cela ne passe par son écran.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'écran calque les tables : un formulaire par entité | l'assuré voit des gestes qui ne sont pas les siens, et l'écran doit savoir lesquels interdire |
| Le formulaire ne propose que les natures couvertes | l'écran décide de la couverture, à la place de Sinistres |
| Le dossier avance pendant que l'onglet est ouvert | l'écran affiche « en expertise » d'un dossier réglé |
| L'écran recharge chaque seconde, quoi qu'il arrive | des milliers de requêtes pour des dossiers clos |
| Un double clic, ou une réponse perdue suivie d'un nouvel essai | deux dossiers pour un seul dégât |

Résultats clés des démonstrations (React 19, Chromium 124 piloté par
Puppeteer, système complet des chapitres V.4 à VI.1 ; module
`exemples/espace-assure`) :

| Mesure | Résultat |
|---|---|
| Ce que l'application atteint | 3 opérations sur les 17 qu'offrent Contrats et Sinistres, par 2 API du BFF |
| Un vol déclaré depuis l'écran | déclaré, puis refusé par Sinistres avec son motif : l'écran ne décide pas de la couverture |
| Un dossier réglé pendant que l'onglet est ouvert | « réglé » affiché 2 s après le paiement, sans rechargement de la page |
| Requêtes de suivi | 5 pendant les 7 s où le dossier avance, 0 pendant les 60 s qui suivent sa clôture |
| La même déclaration envoyée deux fois, sans clé | deux dossiers |
| La même, sous une clé d'idempotence | un dossier, rendu deux fois (`Idempotent-Replayed: true`) ; une autre déclaration sous la même clé : 422 |
| Une réponse perdue, puis « Déclarer » de nouveau | un dossier avec la clé, deux sans |

## Plan du chapitre

1. [Des écrans pour des tâches](taches/) : consulter, suivre, déclarer ;
   ce que l'écran appelle, et ce qu'il n'offre pas.
2. [Suivre un dossier qui avance seul](suivi/) : recharger tant qu'un
   dossier bouge, de moins en moins souvent, et plus du tout ensuite.
3. [Déclarer une fois](une-fois/) : la clé d'idempotence, du formulaire à
   la base de Sinistres.

Pour voir l'application tourner : `make ihm` lance tout le système et
affiche l'adresse de l'espace assuré.
