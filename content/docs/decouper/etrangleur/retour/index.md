---
title: "III.6.3 Revenir en arrière"
weight: 3
---

# III.6.3 Revenir en arrière

## Pourquoi revenir

Une reprise peut se révéler fausse après coup : un défaut du contexte
Contrats sur une sorte de contrat, un calcul d'échéance qui diffère, une
édition de l'ancien système qui ne reconnaît plus un contrat repris. Le
figuier étrangleur a ici son meilleur argument face au grand soir : on ne
revient pas en arrière sur neuf cent mille contrats, mais sur un contrat, ou
sur le lot qui pose problème.

Revenir en arrière, c'est **rendre** le contrat à l'ancien système : il
redevient propriétaire, et l'aiguillage lui renvoie les demandes. Le geste
tient en une ligne ; sa condition est ailleurs : l'ancien système doit avoir
la dernière version du contrat, avec chaque avenant fait depuis la reprise.

## Les tests

La démonstration, [`demo.sh`](demo.sh), passe d'abord les tests de
l'aiguillage
([`etrangleur_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/anticorruption/etrangleur/etrangleur_test.go)) :

```text
=== RUN   TestUnContratReprisEstServiParLeNouveauContexte
--- PASS: TestUnContratReprisEstServiParLeNouveauContexte
=== RUN   TestUnAvenantReprisEstReecritDansLAncienSysteme
--- PASS: TestUnAvenantReprisEstReecritDansLAncienSysteme
=== RUN   TestLeRetourArriereGardeLAvenant
--- PASS: TestLeRetourArriereGardeLAvenant
=== RUN   TestPasDeRetourArriereAvantLaSynchronisation
--- PASS: TestPasDeRetourArriereAvantLaSynchronisation
=== RUN   TestUnAllerRetourInexactEmpecheLaReprise
--- PASS: TestUnAllerRetourInexactEmpecheLaReprise
=== RUN   TestLeProprietaireUniqueNeDivergeJamais
--- PASS: TestLeProprietaireUniqueNeDivergeJamais
=== RUN   TestAllerRetour
--- PASS: TestAllerRetour
PASS
ok  	github.com/laurentpoirierfr/ddd-demystified/exemples/anticorruption/etrangleur
```

Le dernier vérifie, sur l'export de la nuit, que chaque contrat qui se
traduit se retraduit à l'identique.

## Avec et sans la synchronisation retour

Puis elle reprend les contrats de l'export, et rend trois d'entre eux à
l'ancien système, dans trois situations :

```text
Propriétaires : 4 dans l'ancien système, 5 dans le contexte Contrats

== Un retour arrière, avec la synchronisation retour
Avenant H-1042 à 430,00 € : accepté par nouveau
  dans l'ancien système : H-1042 MT_PRIME=000043000
Rendre H-1042 : fait
Lire H-1042 : servi par ancien, H-1042 habitation, en vigueur, 430,00 € par an

== Un retour arrière, sans la synchronisation retour
Avenant A-5520 à 650,00 € : accepté par nouveau
  dans l'ancien système : A-5520 MT_PRIME=000062000
Rendre A-5520 : fait
Lire A-5520 : servi par ancien, A-5520 automobile, en vigueur, 620,00 € par an
```

Avec la synchronisation retour, l'ancien système a reçu l'avenant de
Mme Martin : rendu, le contrat garde sa prime de 430 €. Sans elle, l'ancien
système a gardé 620 € pour le contrat automobile : l'avenant à 650 € est
perdu, et rien ne l'a signalé. Repris plus tard, le contrat repartira de
620 € : la perte se propage.

La synchronisation retour n'est donc pas un confort pour les éditions de
l'ancien système : c'est la condition du retour arrière. Un projet qui la
juge trop chère renonce, sans toujours le savoir, à pouvoir revenir.

## Pendant une panne de l'ancien système

```text
== Un retour arrière pendant une panne de l'ancien système
Avenant H-2087 à 400,00 € : accepté par nouveau
En attente de l'ancien système : 1
Rendre H-2087 : refus, synchronisation vers l'ancien système en attente
L'ancien système revient ; en attente après synchronisation : 0
Rendre H-2087 : fait
Lire H-2087 : servi par ancien, H-2087 habitation, en vigueur, 400,00 € par an
```

L'avenant est confirmé à l'assuré : le contexte Contrats, propriétaire,
l'a écrit. L'ancien système, en panne, ne l'a pas encore. L'aiguillage
refuse de rendre le contrat tant que la file en contient un avenant : il
le rendrait sinon dans son état d'avant. L'ancien système revenu, la file
se vide, et le retour arrière passe.

## Corriger dans l'ancien système

Les contrats qui ne se traduisent pas (page [III.6.1](../aiguillage/)) se
corrigent là où ils sont, dans l'ancien système, puis se reprennent :

```text
== Corriger dans l'ancien système, puis reprendre
H-0999 : DT_EFF=20240230 DT_ECH=0230, reprise : refus, traduction : date d'effet "20240230" invalide
H-0999 : DT_EFF=20240229 DT_ECH=0230, reprise : refus, aller-retour inexact : DT_ECH "0230" relu "0229"
H-0999 : DT_EFF=20240229 DT_ECH=0229, reprise : fait
```

La première correction ne suffit pas. La date d'effet du 30 février devient
le 29 ; la traduction passe, mais l'échéance de l'ancien système, `0230`,
n'est pas celle que la traduction déduit, `0229`. Réécrit par la
synchronisation retour, le contrat aurait changé d'échéance dans l'ancien
système sans que personne ne l'ait décidé. La vérification de l'aller-retour
le refuse ; la seconde correction le rend cohérent.

## La fin de l'ancien système

```text
== Ce qui reste dans l'ancien système
Reprise des contrats de l'ancien système :
  repris   A-5520
  reste    H-0312 : invariant : résilié sans date de résiliation
  repris   H-1042
  reste    H-1200 : invariant : prime annuelle nulle
  reste    H-1300 : traduction : garantie inconnue "XXX"
  repris   H-2087
Propriétaires : 3 dans l'ancien système, 6 dans le contexte Contrats
```

Les contrats rendus se reprennent dès que leur défaut est réglé. Trois
restent : un contrat résilié sans date, une prime nulle, une garantie
inconnue. Ce ne sont pas des défauts de la reprise, mais des questions pour
le métier : quelle date de résiliation, quelle prime, quelle garantie ?

Tant qu'il en reste un, l'ancien système vit, et avec lui la couche
anticorruption, la synchronisation retour et l'aiguillage. Le jour où le
dernier contrat passe, on supprime d'un bloc les paquets `historique`,
`acl`, `ancien` et `etrangleur` : rien d'autre ne les importe. Le figuier
étrangleur se termine par une suppression de code, pas par une bascule.

La sortie complète est dans [`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le grand soir joue tout en une fois** : la reprise, la bascule et le
  retour arrière portent sur tous les contrats d'un coup. Le figuier
  étrangleur les fait passer un à un, et chaque pas est en production.
- **Un contrat, un propriétaire** : un aiguillage envoie chaque demande au
  système qui fait foi pour le contrat ; la reprise change le propriétaire
  en dernier, après la traduction, la vérification et l'écriture.
- **La double écriture diverge sans bruit** : sur dix mille avenants à 1 %
  d'échecs, 14 contrats différents d'un système à l'autre. Un seul
  propriétaire et une file vers l'ancien système : aucun écart, un retard
  mesurable.
- **Le retour arrière demande la synchronisation retour** : sans elle,
  l'avenant fait depuis la reprise est perdu en rendant le contrat. Et on ne
  rend pas un contrat dont un avenant attend encore dans la file.
- **La traduction doit faire l'aller-retour** : un contrat qui ne se
  retraduit pas à l'identique abîmerait l'ancien système ; la reprise le
  refuse, et la couche disparaît avec le dernier contrat repris.
