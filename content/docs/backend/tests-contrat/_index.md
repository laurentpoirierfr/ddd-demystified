---
title: "V.10 Les tests de contrat entre contextes"
bookCollapseSection: true
weight: 10
---

# Chapitre V.10 — Les tests de contrat entre contextes

Contrats publie ses événements, Sinistres les lit. Chacun a ses tests, et
chacun les passe. Mais chacun teste **sa propre idée** du format : Contrats
relit ses messages avec son décodeur, Sinistres lit des messages qu'il a
écrits lui-même. Rien ne vérifie que l'un comprend l'autre. Ce chapitre
ajoute ce test qui manque : le consommateur dit ce qu'il lit, le producteur
le vérifie à chaque construction.

## Le fil rouge : un plafond à zéro

Un développeur de Contrats trouve que `nouveau_centimes` dit mal ce qu'il
porte, et le renomme `plafond_centimes`. Il met à jour le test qui fige le
message. Tous les tests passent, des deux côtés. En production, Sinistres
lit le plafond dégât des eaux de H-1042 : 0,00 €. Pas d'erreur, pas de file
de messages morts : un champ absent se lit comme zéro.

| Situation | Ce qui peut mal tourner |
|---|---|
| Chaque côté teste son idée du format | les deux suites passent, l'intégration casse |
| Le lecteur tolérant ignore les champs absents | un champ renommé devient un zéro silencieux |
| Le producteur ne sait pas ce que lit le consommateur | il n'ose rien retirer, ou il retire ce qui sert |
| Le consommateur se met à lire un champ jamais publié | il attend en vain, et lit du vide |
| Une nouvelle version d'un événement connu | le consommateur la refuse et l'envoie dans sa file de messages morts |

## Résultats clés

Les démonstrations sont des tests de `exemples/contrats` et de
`exemples/sinistres` (Go 1.27.5), lancés sur une copie jetable des
exemples où l'on change le code comme le ferait un développeur. Aucun
conteneur.

| Mesure | Résultat |
|---|---|
| Le renommage, tests d'avant ce chapitre | Contrats `ok`, Sinistres `ok` |
| Ce que Sinistres lit alors du plafond | `Plafond:0,00 €` |
| Attentes de Sinistres, déduites de son décodeur | 6 événements, de 3 à 13 champs chacun |
| Champs publiés que Sinistres ne lit pas | `ancien_centimes`, `assure.nom`, `bien.valeur_centimes` |
| Le renommage, avec le test de contrat | `FAIL` : `sinistres lit nouveau_centimes (number), absent du message` |
| Retirer deux champs que personne ne lit | `ok` |
| Publier `contrat.souscrit.v3` | `FAIL` : un v3 irait dans sa file de messages morts |
| Sinistres veut lire `assure.telephone` | `FAIL` dans la construction de Contrats |

![Le consommateur déduit ses attentes de son décodeur et les dépose ; le producteur encode un échantillon de chaque événement et les confronte aux attentes ; un écart fait échouer sa construction](contrat.svg)

## Plan du chapitre

1. [Ce que les tests de chaque côté ne voient pas](angle-mort/) : deux
   suites vertes et un plafond à zéro, l'angle mort du lecteur tolérant,
   ce qu'un test de bout en bout ne verrait pas non plus.
2. [Le consommateur écrit ses attentes](attentes/) : les déduire du
   décodeur, les champs facultatifs, ce que le producteur est libre de
   changer, un fichier qui se relit en revue.
3. [Le producteur vérifie, la construction casse](verification/) : les
   vrais messages confrontés aux attentes, cinq changements et leur
   verdict, Pact et les registres de schémas.
