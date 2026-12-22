---
title: "VII.6.1 Qui parle à qui ?"
weight: 1
---

# VII.6.1 Qui parle à qui ?

## La confiance entre services

Les chapitres VII.2 et VII.3 ont protégé les **personnes** : chaque appel
porte un jeton, un sidecar le vérifie, et le domaine décide selon
l'identité qu'il en tire. Mais un service ne reçoit pas que des appels de
personnes. Contrats publie des faits que Sinistres applique. Sinistres
envoie des commandes qu'Indemnisation exécute. Et l'API Contrats croit les
en-têtes que pose son sidecar. Entre services, **qui a parlé** ? Personne
ne le vérifie : chacun croit ce qui arrive par le réseau.

C'est l'exigence E6 du chapitre VII.1 : *authentifier les services,
propager l'identité, valider chaque message reçu*. Le registre des menaces
l'attache à trois flux (`redpanda.contrats`, `nats.indemnisation`,
`redpanda.sinistres`) : une couverture qui n'existe pas, une demande de
virement injectée, les IBAN lus au passage.

## Quatre attaques depuis le réseau des services

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système du chapitre VII.3.
Elle prend ensuite la place de quelqu'un qui atteint le réseau des
services : un poste dans le même réseau, un conteneur compromis, un
service qui en fait plus que prévu. Les attaques
([`attaques.sh`](../attaques.sh)) n'utilisent que des outils ordinaires :
`curl`, `rpk` pour Redpanda, `nats` pour NATS.

![Les échanges entre services et les quatre attaques : l'appel direct à l'API sans son sidecar, un faux événement dans le topic contrats, l'écoute des commandes pour Indemnisation, une fausse demande de virement](echanges.svg)

**1. Appeler l'API sans son sidecar.** L'API Contrats fait confiance aux
en-têtes `X-Forwarded-*` : c'est ainsi que son sidecar lui transmet
l'identité. Qui l'appelle directement peut les poser lui-même :

```text
== 1. Appeler l'API Contrats sans son sidecar
  PUT direct sur contrats-api, en-têtes de Mme Garnier : 200
  audit :   3  10:53:55  garnier   modifier-plafond      H-1042   permis       incendie : 250 000,00 €  (v2)
```

Le plafond est relevé au nom de Mme Garnier, et le journal d'audit du
chapitre VII.4 l'inscrit fidèlement : il dit ce que l'API a cru. Un
journal intègre n'est pas pour autant un journal vrai.

**2. Publier un contrat dans le journal.** Sinistres applique tout
`contrat.souscrit.v1` qui arrive dans le topic `contrats`. Un contrat
H-6666, au nom de M. Durand, avec un plafond de 900 000 € et sans
franchise, devient une couverture. M. Durand y déclare un incendie, par le
chemin le plus régulier (son jeton, le sidecar) :

```text
== 2. Publier un contrat dans le journal contrats
  publié dans contrats : contrat.souscrit.v1 de H-6666, au nom de M. Durand
  couverture H-6666 dans Sinistres : 200, incendie plafonné à 900000 €
  M. Durand déclare un incendie sur H-6666 : 201, dossier S-000001
```

**3. Écouter les commandes pour Indemnisation.** Un abonné de plus sur
`indemnisation.>`, pendant qu'un dossier de Mme Martin va jusqu'au
règlement. NATS livre à chaque abonné une copie de ce qui passe :

```text
== 3. Écouter les commandes pour Indemnisation
  dossier S-000002 de Mme Martin : réglé
  lu : S-000002/R1, 2000 € sur FR7630006000011234567890189
```

L'IBAN complet, que le chapitre VII.5 a scellé partout ailleurs, passe en
clair : la commande doit le porter, pour que le virement parte.

**4. Demander soi-même un virement.** Une demande de règlement est un
message sur `indemnisation.regler`. Indemnisation exécute celles qu'elle
reçoit :

```text
== 4. Demander soi-même un virement
  règlements de S-999999 dans Indemnisation : effectue 50000 € sur FR86 1111 2222 3333 4444 5555 666
```

Le dossier S-999999 n'existe pas. Le virement, lui, est parti.

## Ce qu'il manque

Aucune de ces attaques ne contourne un contrôle : il n'y en avait pas.
Chacune exploite une confiance implicite, et chacune appelle une réponse
différente :

| Attaque | La confiance exploitée | La réponse | Où |
|---|---|---|---|
| 1. L'API sans son sidecar | « seul mon sidecar peut m'appeler » | le rendre vrai : l'API n'écoute que son sidecar | le déploiement (VIII.4) |
| 2. Un faux contrat | « ce qui est dans le topic vient de Contrats » | une signature, vérifiée par Sinistres | page 3 |
| 3. Écouter les commandes | « seuls les services se connectent » | un compte par service, des droits par sujet | page 2 |
| 4. Un faux virement | idem | idem | page 2 |

La première relève du réseau. Dans Kubernetes, le sidecar et l'API
partagent un pod. L'API n'y écoute que la boucle locale, et une politique
réseau ferme le reste : c'est l'objet du chapitre VIII.4. Sur une seule
machine de démonstration, on ne peut pas le montrer. Les deux pages
suivantes traitent le bus : **qui a le droit de parler**, puis **qui a
vraiment parlé**.
