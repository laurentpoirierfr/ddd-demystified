---
title: "I.1 Pourquoi le DDD"
bookCollapseSection: true
weight: 1
---

# Chapitre I.1 — Pourquoi le DDD

Le Domain-Driven Design (DDD), la conception pilotée par le domaine, part
d'une observation simple. Dans la plupart des logiciels de gestion, la
difficulté n'est pas la technique : c'est le métier. La base de données, le
framework web et le cluster sont des problèmes résolus. Ce qui reste
difficile, c'est de savoir quand un sinistre est couvert. Ce chapitre montre
le problème sur un cas de la compagnie, puis ce que le DDD y répond, et ce
qu'il coûte.

## Le fil rouge : la fuite du 20 février

Le contrat habitation H-1042 a pris effet le 1er janvier 2026. L'assuré
déménage et le résilie au 28 février. Le 20 février, une fuite sous l'évier
abîme le parquet : 2 800 € de dommages, déclarés le 3 mars. Le contrat prévoit
une franchise de 300 € et un plafond de 2 000 € pour les dégâts des eaux.

Trois programmes de la compagnie calculent l'indemnité, chacun pour son
usage. Ils lisent la même table des contrats.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le contrat est résilié au moment du calcul | L'espace assuré refuse un sinistre pourtant couvert |
| Chaque équipe a codé la franchise et le plafond à sa façon | Le lot de règlement et l'export comptable donnent deux montants faux, et différents |
| Rien n'empêche une donnée absurde | Un contrat qui finit avant d'avoir commencé, une franchise négative, sont acceptés |

Résultats clés de la démonstration (Go 1.27.4) :

| Calcul | Modèle anémique | Modèle du domaine |
|---|---|---|
| Espace assuré | ❌ refusé : `contrat non actif` | ✅ 2 000,00 € |
| Lot de règlement | ❌ 1 700,00 € | ✅ 2 000,00 € |
| Export comptable | ❌ 2 500,00 € | ✅ 2 000,00 € |
| Contrat incohérent | ❌ accepté : provision de 2 950,00 € | ✅ refusé à la construction |
| Code de production | 47 lignes | 96 lignes, plus 55 lignes de tests |

## Plan du chapitre

1. [La complexité est dans le métier](complexite/) : trois programmes, une
   même table, trois montants faux, et pourquoi ce n'est pas un problème de
   technique.
2. [Ce que le DDD apporte](apports/) : un langage commun, des contextes, et
   un modèle qui porte les règles ; la même fuite calculée une seule fois.
3. [Ce qu'il coûte, et quand s'en passer](couts/) : deux fois plus de code,
   du temps avec le métier, et les domaines où un simple CRUD suffit.
