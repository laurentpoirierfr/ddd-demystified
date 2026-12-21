---
title: "VII.1.2 Le système tel qu'il est"
weight: 2
---

# VII.1.2 Le système tel qu'il est

## Rejouer le registre sur le vrai système

Un registre de menaces reste abstrait tant qu'on ne l'a pas joué. La
démonstration de cette page lance le système complet des parties V et VI :
Contrats, Sinistres, Indemnisation, le BFF de l'espace assuré, PostgreSQL,
Redpanda et NATS. Mme Martin (H-1042) et M. Durand (H-2077) ont souscrit.
Puis elle se met à la place de deux attaquants : **quelqu'un sur
Internet**, qui ne joint que le BFF, et **quelqu'un dans le réseau de la
compagnie**, un poste compromis ou un collègue malveillant, qui joint les
services et les flux.

Le système n'a encore **aucune identité** : ni connexion, ni jeton, ni
identité de service. C'est voulu : les parties V et VI ont construit le
domaine d'abord. Ce qui suit mesure le chemin qui reste.

![La surface d'attaque : depuis Internet, le BFF ; depuis le réseau, Sinistres et le journal contrats ; le domaine refuse déjà une partie des gestes](surface.svg)

## Depuis Internet, par le BFF

Le BFF du chapitre VI.1 ne relaie que les routes déclarées : ce n'est pas
un proxy ouvert. Mais il relaie ces routes **à n'importe qui**
(`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Depuis Internet, par le BFF, sans être connecté
  lister les contrats           : 200, Claire Martin <martin@example.com>, Paul Durand <durand@example.com>
  l'espace de M. Durand         : 200, Paul Durand, 3 place du Marché, Nantes
  déclarer chez Mme Martin, avec son propre IBAN : 201, S-000001 en_expertise
```

Trois menaces du registre, trois succès :

- `contrats.lister-contrats` (divulgation) : la liste des assurés, avec
  leurs courriels, est servie à un inconnu. C'est une violation de données
  au sens du RGPD, de celles qu'on doit notifier ;
- `espace.lire-espace` (divulgation) : il suffit de changer le numéro de
  contrat dans l'adresse pour lire l'espace d'un autre ;
- `espace.declarer-sinistre` (usurpation) : la déclaration est acceptée, et
  le dossier S-000001 porte l'IBAN du fraudeur.

Le numéro de contrat n'est pas un secret : il figure sur l'attestation
d'assurance, qu'on remet à un bailleur ou à un syndic. Le connaître ne
prouve rien.

## Depuis le réseau de la compagnie

Le fraudeur qui a déclaré chez Mme Martin n'a plus qu'à faire avancer son
dossier. Dans le réseau de la compagnie, il joint Sinistres directement :

```text
== Depuis le réseau de la compagnie, en appelant les services
  expertiser soi-même le dossier, 1 000 000 € de dommages : 200
  le dossier S-000001 : regle, indemnité 2000 €, IBAN FR28 **** **** 9015
  le virement, chez Indemnisation : 2000 € vers FR283000400003123456789015, effectue
```

Sinistres a accepté l'expertise sans savoir qui la faisait. La saga du
chapitre V.5 a fait le reste, comme prévu : la demande de règlement est
partie sur NATS, Indemnisation a viré 2 000 € vers l'IBAN du fraudeur. Le
domaine a fait son travail, avec exactitude : il a appliqué le plafond du
dégât des eaux de Mme Martin, 2 000 €, à un million d'euros de dommages
inventés.

Le second geste vise les flux. Sinistres tient sa propre copie des
couvertures, alimentée par le journal `contrats` de Redpanda
(chapitre V.4). Qui peut écrire sur ce journal peut créer une couverture :

```text
  publier un faux ContratOuvert sur le journal contrats : couverture H-6666 chez Sinistres : 200
      chez Contrats, le contrat H-6666 : 404
      un vol déclaré sur H-6666 : 201 S-000002 en_expertise
```

Contrats ne connaît pas H-6666, mais Sinistres le couvre contre le vol, et
le dossier S-000002 est ouvert. Le consommateur idempotent du chapitre V.4
protège contre le doublon, pas contre le faux : il vérifie qu'un message
n'est traité qu'une fois, pas qu'il vient bien de Contrats.

## Ce que le domaine refuse déjà

Le tableau n'est pas tout noir. Les invariants posés aux parties IV et V
refusent une partie des gestes, **sans rien savoir de l'appelant** :

```text
== Ce que le domaine refuse déjà, sans savoir qui appelle
  remplacer l'IBAN d'un dossier en expertise : 409 commande impossible à cette étape : rectification des coordonnées d'un sinistre à l'état en_expertise
  expertiser une seconde fois un dossier réglé : 409 commande impossible à cette étape : expertise d'un sinistre à l'état regle
  un vol chez M. Durand, qui n'a pas la garantie : 201 refuse : contrat H-2077, vol : garantie non souscrite
```

L'IBAN d'un dossier ne se change qu'à l'étape prévue pour cela, quand le
virement a échoué ; un dossier n'est expertisé qu'une fois ; on ne déclare
que ce que le contrat couvre ; l'indemnité ne dépasse jamais le plafond.
Ces règles ont été écrites pour la **cohérence**, pas pour la sécurité ;
elles bornent pourtant ce qu'un attaquant peut obtenir. Un million d'euros
de dommages inventés n'en rapportent que 2 000.

C'est la première leçon du chapitre : **un modèle de domaine riche est déjà
une défense**. Un service CRUD qui accepterait `PUT /sinistres/S-000001`
avec un état et un montant n'aurait rien refusé du tout.

## Ce qui manque

Ce que le domaine ne peut pas savoir, c'est **qui** demande. « Une seule
expertise par dossier » est une règle du domaine ; « l'expert, et seulement
celui qu'on a missionné » en est une autre, que le domaine ne peut écrire
tant qu'il ne connaît pas l'appelant. Il manque :

- une **identité de personne**, du navigateur jusqu'au domaine ;
- des **décisions d'autorisation** qui parlent le langage du domaine : son
  contrat, ses missions, son portefeuille ;
- une **identité de service**, sur les appels comme sur les messages ;
- une **trace** de qui a fait quoi : aujourd'hui, rien ne dit qui a
  expertisé S-000001.

La page suivante transforme ces manques en exigences.
