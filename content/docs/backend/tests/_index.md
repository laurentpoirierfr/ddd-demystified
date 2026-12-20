---
title: "V.7 Tester le domaine et le service"
bookCollapseSection: true
weight: 7
---

# Chapitre V.7 — Tester le domaine et le service

Les six chapitres précédents ont laissé derrière eux des tests à chaque
étage du service Sinistres : le domaine, les cas d'usage, les adaptateurs,
les binaires. Ce chapitre les met en ordre. Les règles du domaine
s'écrivent en ***given-when-then***, avec les mots de l'atelier. Le service
se teste sur deux adaptateurs à la fois, la mémoire et un vrai PostgreSQL
démarré par **Testcontainers**. Un seul test de bout en bout couvre ce que
les autres ne voient pas : l'assemblage. Chaque niveau est jugé sur une
question : quelles erreurs attrape-t-il ?

## Le fil rouge : la première semaine d'une développeuse

Une développeuse arrive dans l'équipe Sinistres. Sa première tâche est de
retoucher le calcul de l'indemnité. Elle a deux questions : où sont écrites
les règles, et si elle casse quelque chose, qui le lui dira, et en combien
de temps ?

| Situation | Ce qui peut mal tourner |
|---|---|
| Les tests du domaine enchaînent les vérifications | un test rouge dit qu'une valeur a changé, pas quelle règle est cassée |
| Un test porte un nom qui promet plus qu'il ne vérifie | une erreur passe, alors que la ligne est « couverte » |
| Le service est testé contre un faux en mémoire | le faux promet plus que la base, et le test ment |
| Tous les tests passent par PostgreSQL | chaque règle du domaine coûte une base, et la suite se lance moins souvent |
| Chaque paquet est testé seul | un composant oublié à l'assemblage, et tout est vert |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 17, Redpanda
25.2 et NATS 2.12 par Testcontainers, module `exemples/sinistres`) :

| Mesure | Résultat |
|---|---|
| Les règles du dossier en *given-when-then* | 5 règles, 25 scénarios, en quelques millisecondes ; 82,1 % du paquet couvert, contre 73,1 % pour les anciens tests |
| Trois erreurs glissées dans le domaine | chacune fait échouer un scénario, qui dit la règle cassée |
| Une quatrième, le délai de relance allongé | d'abord invisible pour tous les scénarios ; trouvée après l'ajout d'un attendu sur la date |
| Le contrat des ports et les scénarios du service | 16 tests, passés en 0,3 s en mémoire et en 8,3 s sur PostgreSQL, conteneur compris |
| L'ancienne numérotation en mémoire | 2 tests échouent en mémoire : le faux rendait un numéro que PostgreSQL ne rend jamais |
| Deux workers sur les échéances | en mémoire, l'un attend l'autre ; sur PostgreSQL, ils avancent ensemble |
| Le relais du journal oublié dans le worker | 122 tests restent verts ; seul le test de bout en bout échoue |

## Plan du chapitre

1. [Le domaine en given-when-then](scenarios/) : une petite grammaire en
   Go, les règles écrites en clair, les erreurs glissées exprès.
2. [Le service, sur deux adaptateurs](service/) : le contrat des ports, les
   scénarios du service, le faux trop généreux, Testcontainers.
3. [De bout en bout, et pas plus](bout-en-bout/) : la pyramide mesurée, ce
   que seul l'assemblage montre, et ce qu'il ne faut pas tester là.
