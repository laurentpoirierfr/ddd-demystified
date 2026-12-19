---
title: "IV.6.1 Deux dates pour un fait"
weight: 1
---

# IV.6.1 Deux dates pour un fait

## Date d'effet, date de saisie

Un fait du contrat a deux dates :

| Date | Question | Exemple |
|---|---|---|
| **Date d'effet** (*valid time*) | à partir de quand cela s'applique-t-il dans le monde ? | le plafond est de 5 000 € à partir du 1er mars |
| **Date de saisie** (*transaction time*) | depuis quand le système le sait-il ? | l'avenant a été saisi le 5 avril |

D'ordinaire, elles se confondent ou presque : on saisit un avenant le jour
où il prend effet, ou quelques jours avant. Mais un courrier égaré, une
erreur corrigée, une décision de justice produisent des faits
**rétroactifs** : saisis après leur date d'effet.

## Trois façons de garder un plafond

Le programme garde le plafond dégât des eaux de H-1042 de trois façons, et
leur pose trois questions le 15 avril, après l'avenant rétroactif
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . modeles-temps
Saisies sur le plafond dégât des eaux de H-1042 :
  saisi le 01/01 : souscription           2 000,00 € à partir du 01/01
  saisi le 05/04 : avenant rétroactif     5 000,00 € à partir du 01/03
Le 15/04, après l'avenant rétroactif. Sinistre survenu le 10/03, réglé le 20/03.
                                     écrasé         effet seul     bitemporel
  plafond qui s'appliquait le 10/03  5 000,00 €     5 000,00 €     5 000,00 €
  plafond connu le 20/03 (règlement) ?              ?              2 000,00 €
  plafond qui s'appliquait le 10/02  ?              2 000,00 €     2 000,00 €
```

- **Écrasé** : une colonne `plafond`, une colonne `modifie_le`. Le plus
  courant, et le plus pauvre : il ne connaît que la valeur d'aujourd'hui.
- **Effet seul** : un historique daté par la date d'effet, comme une
  période de garantie. Il sait que le plafond était de 2 000 € en février.
  Mais l'avenant rétroactif a **réécrit** son histoire : il ne sait plus
  qu'on croyait 2 000 € au 10 mars, jusqu'au 5 avril.
- **Bitemporel** : il garde les deux histoires, et répond aux trois
  questions.

## La question du 20 mars

Pourquoi la deuxième question compte-t-elle ? Parce que le 20 mars, un
gestionnaire a réglé un sinistre avec un plafond de 2 000 €. Vu
d'aujourd'hui, avec le modèle « effet seul », ce règlement est faux : le
plafond du 10 mars était de 5 000 €. Le gestionnaire a-t-il fait une
erreur ? Non : il a appliqué ce que le système savait. Seul le modèle
bitemporel permet de le montrer, à un auditeur ou à un juge.

> [!NOTE]
> La partie VII reviendra sur cette exigence : en assurance, **pouvoir
> expliquer une décision passée**, avec ce que l'on savait alors, est une
> obligation de traçabilité, pas un luxe.

Suite : [L'avenant rétroactif](../retroactif/).
