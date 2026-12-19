---
title: "IV.5.3 Politiques et tests"
weight: 3
---

# IV.5.3 Politiques et tests

## Le barème choisi par la date

Le barème change chaque année ; la façon de calculer reste. Chaque barème
est une **politique** (*policy*, au sens d'Evans : une règle
interchangeable), et le choix du barème dépend de la **date d'effet** du
contrat, pas du jour du calcul ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Même risque, deux dates d'effet :
  effet 2026-12-31 : barème 2026, 334,80 €
  effet 2027-01-01 : barème 2027, 348,84 €
```

Un devis fait le 20 décembre pour un contrat qui prend effet le 1er janvier
suit le barème 2027. Si la règle appelait `time.Now`, elle prendrait
le barème 2026, et son test donnerait un résultat différent selon le jour
où il tourne. Le chapitre IV.6 revient sur ces dates.

## Une politique réactive

L'Event Storming a un autre sens du mot **politique** : le post-it lilas
(chapitre II.2), « quand tel événement, alors telle commande ». Écrite en
Go, c'est une fonction pure : un événement en entrée, des commandes en
sortie ([`resultats.txt`](resultats.txt)) :

```text
Politique : quand le bien change de valeur, proposer les plafonds à 80 %
  BienChange H-1042 : 300 000,00 € → 150 000,00 €
  → ProposerPlafond H-1042, incendie, 120 000,00 €
  → ProposerPlafond H-1042, catastrophe naturelle, 120 000,00 €
```

La politique ne lit pas de bus et n'envoie rien : elle décide. Un abonné
(chapitre V.4) lui donnera les événements et exécutera ses commandes. La
décision se teste sans l'un ni l'autre.

## Des règles testées seules

Puisque les règles sont des fonctions pures, leurs tests sont des tables de
cas : un risque, une prime attendue. Ni conteneur, ni simulation, ni
horloge ([`resultats.txt`](resultats.txt)) :

```text
== go test -v ./regles
--- PASS: TestPrime
--- PASS: TestBaremeSelonLaDateDEffet
--- PASS: TestSouscriptibleExpliqueSesRefus
--- PASS: TestPolitiqueQuandBienChange
PASS
```

Ces tests se lisent comme des exemples du métier, ceux de l'Example Mapping
(chapitre II.4). Un actuaire peut relire la table de `TestPrime` et dire si
les primes attendues sont justes.

| Type de règle | Où elle vit | Comment la tester |
|---|---|---|
| Invariant d'un agrégat | dans la racine (chapitre IV.2) | une commande, un refus attendu |
| Calcul (tarification) | une fonction, un barème | une table de cas |
| Éligibilité | une spécification | des risques, des raisons attendues |
| Politique réactive | une fonction d'événement en commandes | un événement, des commandes attendues |

## Ce qu'il faut retenir du chapitre

- **Une règle métier se sort des gestionnaires HTTP** : extraite, elle ne
  dépend plus que du modèle, se lit d'un trait et se réutilise.
- **Une règle peut s'expliquer** : le détail du calcul de la prime répond au
  courtier ; les raisons d'un refus répondent au prospect.
- **Les spécifications composent l'éligibilité** : une même règle valide,
  explique et sélectionne.
- **Une politique choisie par la date d'effet**, jamais par `time.Now` :
  le même risque vaut 334,80 € ou 348,84 € selon que le contrat prend effet
  le 31 décembre ou le 1er janvier.
- **Une politique réactive est une fonction d'un événement en commandes**,
  testable sans bus ; toutes ces règles se testent seules, par tables de cas.
