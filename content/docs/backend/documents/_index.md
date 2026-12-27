---
title: "V.13 Les documents"
bookCollapseSection: true
weight: 13
---

# Chapitre V.13 — Les documents

Jusqu'ici, tout ce que la compagnie savait vivait dans ses bases, et
changeait avec elles. Un **document** sort de la compagnie : une
attestation d'assurance, remise à l'assuré, transmise à son propriétaire,
produite des mois plus tard dans un litige. Elle ne change plus. Et
quand on la conteste, la compagnie doit pouvoir dire, preuves à l'appui :
voici exactement ce que nous avons remis, ce jour-là, et rien d'autre.

Ce chapitre construit trois choses dans le contexte Contrats : une
attestation tirée du contrat à une date, un **sceau** qui prouve qu'elle
vient de la compagnie et n'a pas changé, et une **archive** qui la garde
telle quelle, reliée au journal d'audit du chapitre
[VII.4](../../securiser/tracer/).

## Le fil rouge : l'attestation du 15 mars

Le 15 mars, Mme Martin télécharge son attestation d'assurance habitation
pour son propriétaire. Le plafond dégât des eaux est de 2 000 €. Le
5 avril, l'avenant du courrier égaré (chapitre
[V.8](../avenants/dates/)) le porte à 5 000 €, rétroactivement au 1er
mars. En septembre, après un dégât des eaux chez le voisin du dessous,
l'expert demande : quelle attestation Mme Martin avait-elle en main le
15 mars ? Et en octobre, une attestation à 50 000 €, au sceau
parfaitement valide, est présentée.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'attestation est refaite pour répondre à l'expert | elle dit 5 000 €, ce que Mme Martin n'a jamais eu en main |
| Le modèle d'impression a changé depuis | les mêmes faits, d'autres octets : impossible de dire « c'est la même » |
| Un PDF retouché circule | rien ne le distingue de l'original, sans sceau |
| La clé du sceau a fuité | le faussaire date ses faux d'avant la fuite |
| Un administrateur retouche l'archive | la preuve de la compagnie ne prouve plus rien |
| Mme Martin demande l'effacement de ses données | l'attestation disparaît, et la preuve avec elle |

## Résultats clés

Les démonstrations sont des tests de `exemples/contrats` (Go 1.27.5,
PostgreSQL 17 dans un conteneur Testcontainers, horloge avancée à la
main). Les clés du sceau sont tirées de leur nom, pour que les signatures
soient les mêmes à chaque passage.

| Mesure | Résultat |
|---|---|
| L'attestation du 15/03, imprimée deux fois | 1 630 octets, les mêmes, sha256 `2153c5cc0082a23e…` |
| Refaite le 10/09 pour le 15/03 | plafond dégât des eaux 5 000 € : pas celle remise |
| Refaite avec ce qu'on savait le 15/03 | les mêmes octets ; avec le modèle de juin, d'autres |
| Un chiffre changé dans le PDF, ou la date du sceau | sceau invalide |
| La clé changée le 01/07 | les attestations de mars restent valides |
| Une fausse attestation, clé volée, antidatée au 10/03 | sceau **valide** ; absente de l'archive et du journal |
| UPDATE, DELETE, TRUNCATE sur l'archive | refusés par la base |
| Un administrateur qui désactive les déclencheurs | la retouche est vue : empreinte, sceau, journal |

![D'un contrat à une preuve : le contrat donne une attestation datée, imprimée en octets toujours les mêmes, scellée par la compagnie ; l'archive la range sous son empreinte, le journal d'audit inscrit la remise ; chaque maillon a sa limite, que le suivant couvre](preuve.svg)

## Plan du chapitre

1. [L'attestation, une vue datée](attestation/) : le document tiré du
   contrat à une date, ce qu'on peut refaire et ce qu'on ne peut pas, un
   PDF dont les octets ne dépendent que de son contenu.
2. [Le sceau de la compagnie](sceau/) : une signature sur l'empreinte,
   ce qu'elle refuse, la clé qui change, la clé volée ; ce qu'est, et
   n'est pas, une signature électronique qualifiée.
3. [L'archive à valeur probante](archive/) : garder tel quel, prouver la
   date, l'effacement qui ne s'applique pas, l'administrateur qui contourne.
