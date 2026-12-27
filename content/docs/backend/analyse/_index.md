---
title: "V.14 Les données pour l'analyse"
bookCollapseSection: true
weight: 14
---

# Chapitre V.14 — Les données pour l'analyse

Les actuaires de la compagnie ne gèrent ni contrats ni dossiers : ils
mesurent. Combien de dégâts des eaux pour mille contrats, combien coûte
un incendie en moyenne, et l'année prochaine, quelle prime pour couvrir
tout cela. Ils ont besoin de tout le portefeuille, sur des années, et de
rien sur personne.

Ce chapitre construit leur **entrepôt** dans un module à part,
[`exemples/entrepot`](https://github.com/laurentpoirierfr/ddd-demystified/tree/main/exemples/entrepot) :
un consommateur des journaux de Contrats et de Sinistres, qui range ce
qu'ils disent dans des tables faites pour compter, sans données
personnelles. Ce qui demande plus de soin qu'il n'y paraît : un numéro
haché se retrouve en quelques secondes, et une valeur de bien exacte
désigne une maison aussi sûrement qu'une adresse.

## Le fil rouge : la sinistralité de 2026

Fin 2026, les actuaires préparent les tarifs de l'année suivante. Ils
demandent la fréquence et le coût moyen de chaque garantie, par tranche
de valeur du bien. Le portefeuille compte 5 001 contrats, dont celui de
Mme Martin, qui a eu un dégât des eaux en septembre et qui, en décembre,
demande l'effacement de ses données. Et parmi les biens assurés, un
château de 2,4 millions d'euros a brûlé en février : la presse locale en
a parlé.

| Situation | Ce qui peut mal tourner |
|---|---|
| Les actuaires interrogent les bases des services | la charge, des schémas qui changent sans eux, et toutes les données personnelles |
| Le numéro de contrat est haché pour « anonymiser » | les 11 millions de numéros possibles s'essaient en quelques secondes |
| L'entrepôt recopie la valeur exacte du bien | 98,8 % des biens sont seuls à avoir la leur : la valeur désigne le bien |
| Une case du tableau ne compte que 7 contrats | le seul sinistre, c'est l'incendie du château, dont on connaît le propriétaire |
| Mme Martin demande l'effacement | l'entrepôt la garde, ou ses statistiques changent si on la retire |

## Résultats clés

Les démonstrations sont des tests de `exemples/entrepot` (Go 1.27.5,
PostgreSQL 17 dans un conteneur Testcontainers). Le portefeuille est tiré
avec une graine fixe : deux ans de journaux, 7 021 messages.

| Mesure | Résultat |
|---|---|
| Le chargement des deux ans de journaux | 5 001 contrats, 18 786 garanties, 650 sinistres, en 6,8 s |
| Colonnes de l'entrepôt | aucun nom, courriel, adresse, IBAN, ni numéro |
| Dégât des eaux en 2026 | 281 sinistres pour 4 295,7 contrats-années : 6,54 %, coût moyen 1 521,93 € |
| Les journaux livrés une seconde fois | 0 message rangé, le tableau identique |
| SHA-256 des numéros de 4 à 7 chiffres | 11 110 000 empreintes en 3,9 s : les 5 001 numéros retrouvés |
| Valeur exacte du bien | 4 942 biens sur 5 001 sans pareil ; l'entrepôt ne garde que la tranche |
| La case incendie des biens de plus d'un million | 7 contrats : masquée ; sans le masque, 1 sinistre à 180 000 € |
| La clé de H-1042 oubliée, puis l'entrepôt reconstruit | ses lignes rattachées à personne, les statistiques inchangées |

![L'entrepôt des actuaires : les topics contrats et sinistres, aux données personnelles déjà scellées, sont lus une fois chacun ; les numéros deviennent des pseudonymes dérivés par le coffre de la clé de chaque contrat, la valeur du bien une tranche ; les actuaires reçoivent des tableaux aux petites cases masquées](flux.svg)

## Plan du chapitre

1. [Un entrepôt nourri par les événements](entrepot/) : pourquoi pas les
   bases des services, pourquoi les événements plutôt que la capture des
   changements, des tables faites pour compter, l'exposition et la
   fréquence.
2. [Pseudonymiser, et ce qui identifie encore](pseudonymes/) : l'empreinte
   qui se renverse, le pseudonyme dérivé du coffre, la valeur exacte,
   les petites cases.
3. [L'oubli jusque dans l'entrepôt](oubli/) : la clé oubliée qui détache
   les lignes, l'entrepôt reconstruit, et ce que l'effacement laisse aux
   statistiques.
