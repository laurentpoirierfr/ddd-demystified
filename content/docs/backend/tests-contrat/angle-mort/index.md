---
title: "V.10.1 Ce que les tests de chaque côté ne voient pas"
weight: 1
---

# V.10.1 Ce que les tests de chaque côté ne voient pas

## Deux suites vertes

Contrats a des tests sur ses messages
([`events_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/messaging/events_test.go)) :
il encode un événement, vérifie les en-têtes CloudEvents, relit le message
avec son propre décodeur, et fige même la forme exacte d'un message dans une
chaîne. Sinistres a les siens
([`events_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/messaging/events_test.go)) :
il construit des messages de la forme qu'il croit être celle de Contrats,
et vérifie les faits qu'il en tire.

Les deux suites sont bonnes. Elles ont le même défaut : chacune teste
**sa copie** du format. C'est voulu : Sinistres n'importe pas le code de
Contrats, il recopie la forme du langage publié (chapitre
[III.3](../../../decouper/carte/)), pour que les deux équipes avancent
chacune à son rythme. Mais deux copies peuvent diverger, et rien ne le
dit.

La démonstration, [`demo.sh`](demo.sh), fait sur une copie jetable des
exemples le changement du fil rouge. Le développeur de Contrats renomme le
champ, voit échouer le test qui fige le message, et le met à jour : le test
a fait son travail, il a signalé que le format changeait ; il ne pouvait
pas dire si ce changement gênait quelqu'un.

```text
== le changement, dans Contrats : nouveau_centimes devient plafond_centimes
    -	NouveauCentimes int64     `json:"nouveau_centimes"`
    +	NouveauCentimes int64     `json:"plafond_centimes"`
  et le test de Contrats qui fige le message, mis à jour par le développeur :
    -	if string(msg.Payload) != `{"contrat":"H-1042","nature":"degat-des-eaux","ancien_centimes":200000,"nouveau_centimes":500000,"le":"2026-11-21T12:00:00Z"}` {
    +	if string(msg.Payload) != `{"contrat":"H-1042","nature":"degat-des-eaux","ancien_centimes":200000,"plafond_centimes":500000,"le":"2026-11-21T12:00:00Z"}` {

== les tests de Contrats d'avant ce chapitre
ok  	contrats/internal/adapters/messaging

== les tests de Sinistres sur son décodeur
ok  	sinistres/internal/adapters/messaging
```

## Un zéro silencieux

Contrats publie désormais `plafond_centimes`. Sinistres cherche
`nouveau_centimes`, ne le trouve pas, et lit zéro. La démonstration fait
encoder les messages par le vrai encodeur de Contrats (le test
`TestEchantillons` les écrit dans un dossier), puis les fait lire par le
vrai décodeur de Sinistres (`TestLireLesEchantillons`) :

```text
== ce que Sinistres lit des messages que Contrats publie désormais
  le message :
    {"contrat":"H-1042","nature":"degat-des-eaux","ancien_centimes":200000,"plafond_centimes":500000,"le":"2026-04-05T10:00:00Z"}
  le fait qu'en tire Sinistres :
    contrat.plafond-modifie.v1     couverture.PlafondChange {Numero:H-1042 Nature:degat-des-eaux Plafond:0,00 €}
```

Pas d'erreur. Le message n'est pas refusé, il ne va pas dans la file de
messages morts du chapitre [V.4](../../integration/idempotence/) : il est
accepté, et le plafond de Mme Martin tombe à zéro dans la vue locale de
Sinistres. Le prochain dégât des eaux sera réglé 0 €, ou bloqué par un
gestionnaire qui ne comprendra pas pourquoi.

C'est le revers du **lecteur tolérant**. Sinistres ignore les champs qu'il
ne connaît pas et donne leur valeur zéro aux champs absents : c'est ce qui
permet à Contrats d'ajouter des champs sans prévenir, et à la v1 d'un
événement de se lire dans la structure de la v2. La même tolérance
transforme un renommage en donnée fausse.

## Ce que ne verrait pas un test de bout en bout

Le test de bout en bout de Sinistres (chapitre
[V.7](../../tests/bout-en-bout/)) ne l'aurait pas vu non plus : il publie
lui-même la souscription dans le topic `contrats`, avec la forme qu'il
connaît. Pour le voir, il faudrait lancer les deux services ensemble,
souscrire par l'API de Contrats, attendre le message, puis lire la vue de
Sinistres, et refaire tout cela pour chacun des neuf événements, à chaque
changement de l'un ou de l'autre. C'est lent, fragile, et cela demande que
les deux équipes livrent en même temps.

Ce qu'il faut, c'est plus petit : une vérification qui tourne dans la
construction de Contrats, en quelques millisecondes, avec ses vrais
messages, et qui sache **ce que Sinistres lit**. Le producteur ne peut pas
le deviner ; c'est au consommateur de le dire.
