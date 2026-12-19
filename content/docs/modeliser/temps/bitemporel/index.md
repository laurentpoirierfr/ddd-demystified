---
title: "IV.6.3 La bitemporalité"
weight: 3
---

# IV.6.3 La bitemporalité

## Ne jamais effacer

Un historique **bitemporel** n'efface ni ne modifie une ligne : il la
**remplace**. Chaque ligne a une période d'effet (du, au) et une période
de connaissance (saisie le, remplacée le). Après les trois saisies du fil
rouge, dont un avenant à effet futur saisi le 1er juin
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Lignes de l'historique (on n'efface jamais) :
  valeur       effet  au     saisi le  remplacé le
  2 000,00 €   01/01  —      01/01     05/04
  2 000,00 €   01/01  01/03  05/04     —
  5 000,00 €   01/03  —      05/04     01/06
  5 000,00 €   01/03  01/07  01/06     —
  3 000,00 €   01/07  —      01/06     —
```

Le 5 avril, la première ligne (« 2 000 € pour toujours ») n'est pas
modifiée : elle est marquée remplacée, et deux lignes la prolongent
(« 2 000 € jusqu'au 1er mars », « 5 000 € ensuite »). Le 1er juin, même
chose pour la ligne des 5 000 €.

## Lire selon deux dates

Une lecture prend deux dates : la date d'effet (à quel jour ?) et la date
de connaissance (selon ce qu'on savait quand ?). Le programme remplit la
grille ([`resultats.txt`](resultats.txt)) :

```text
Plafond, selon la date d'effet (lignes) et la date de connaissance (colonnes) :
  effet    connu le 20/03 connu le 01/05 connu le 15/07
  10/02    2 000,00 €     2 000,00 €     2 000,00 €
  10/03    2 000,00 €     5 000,00 €     5 000,00 €
  01/08    2 000,00 €     5 000,00 €     3 000,00 €
```

Chaque case est une question du métier. « Le 10 mars, connu le 20 mars » :
ce qu'a utilisé le règlement. « Le 10 mars, connu le 1er mai » : ce qui
s'appliquait vraiment. « Le 1er août, connu le 1er mai » : ce qu'on aurait
annoncé à l'assurée en mai, avant l'avenant de juillet.

Les tests disent ces questions, et la règle de l'historique : aucune ligne
sans date de saisie, rien n'est effacé ([`resultats.txt`](resultats.txt)) :

```text
== go test -v ./temps
--- PASS: TestLesQuatreQuestions
--- PASS: TestOnNEffaceJamais
PASS
```

## Quand la payer

La bitemporalité a un coût : plus de lignes, des lectures à deux dates, des
requêtes moins évidentes. Elle ne se met pas partout :

| Donnée | Bitemporelle ? | Pourquoi |
|---|---|---|
| Garanties, plafonds, franchises du contrat | oui | les avenants rétroactifs existent, et les règlements doivent s'expliquer |
| Adresse de l'assuré | effet seul suffit | on n'a pas à justifier ce qu'on croyait de son adresse |
| Montants réglés d'un dossier | non : des faits, jamais modifiés | un complément est un nouveau règlement, pas une correction |
| Libellés, paramètres d'écran | non | sans valeur métier dans le temps |

Les événements du chapitre IV.4 sont l'autre moitié de la réponse : une
suite d'événements datés, jamais modifiée, est déjà une histoire de ce
qu'on a su, et quand. Dans PostgreSQL, les périodes s'écrivent avec des
types intervalle (`daterange`, `tstzrange`) et une contrainte d'exclusion
interdit deux lignes valides en même temps pour la même période ; la partie
V s'en servira si le besoin se confirme.

## Ce qu'il faut retenir du chapitre

- **Un fait a deux dates** : sa date d'effet, dans le monde, et sa date de
  saisie, dans le système ; un avenant rétroactif les sépare.
- **Écraser une valeur perd l'histoire**, et ne garder que la date d'effet
  perd ce qu'on savait : le règlement du 20 mars paraît faux.
- **Un avenant rétroactif déclenche une révision** : 500 € de complément sur
  le dossier S-0310 ; l'événement doit porter les deux dates.
- **La bitemporalité ne supprime ni ne modifie** : elle remplace, et lit
  selon une date d'effet et une date de connaissance.
- **Elle se réserve aux données qui doivent s'expliquer** : les garanties et
  les plafonds, pas l'adresse ni les libellés.
