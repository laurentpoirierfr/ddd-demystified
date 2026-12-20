---
title: "VI.1 Le BFF"
bookCollapseSection: true
weight: 1
---

# Chapitre VI.1 — Le BFF

La partie V a construit deux services, Contrats et Sinistres. Chacun parle
la langue de son contexte, et offre toutes les opérations de son contexte :
souscrire, résilier, relever un plafond, chiffrer des dommages. L'espace
assuré, lui, est une interface : Mme Martin y lit son contrat, suit ses
sinistres et en déclare un nouveau. Ce chapitre place entre les deux un
**BFF** (*Backend For Frontend*), une passerelle écrite pour cette interface
et pour elle seule. Il sert l'application React, ne laisse passer que les
gestes de l'assuré, et compose en une requête ce que l'écran demande à
deux services.

## Le fil rouge : l'écran « mon contrat »

Mme Martin ouvre son espace. L'écran affiche ses garanties et ses sinistres,
avec leur état. Un formulaire permet d'en déclarer un nouveau. Il faut
pour cela Contrats et Sinistres, et rien d'autre de ce qu'ils savent faire.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le navigateur appelle Contrats et Sinistres lui-même | il voit leurs adresses, toutes leurs opérations, et tous leurs champs |
| Une passerelle relaie tout ce qui commence par `/api/sinistres` | l'assuré chiffre lui-même ses dommages, et l'indemnité part |
| L'écran fait deux appels, l'un après l'autre | il attend la somme des deux, et doit savoir composer |
| Sinistres est en panne | l'écran entier tombe, alors que le contrat pouvait s'afficher |
| Le BFF recopie une règle du métier pour aller plus vite | deux endroits décident, et ils finiront par diverger |

Résultats clés des démonstrations (Go 1.27.4, système complet des chapitres
V.4 à V.6 : PostgreSQL 18, Redpanda 25.2, NATS 2.12 ; module
`exemples/espace-assure`) :

| Mesure | Résultat |
|---|---|
| Un BFF qui relaie tout `/api/contrats` et `/api/sinistres` | le navigateur de l'assuré chiffre ses dommages (règlement de 2 000 € demandé), relève son plafond et résilie son contrat |
| Le BFF de l'espace assuré | les mêmes gestes reçoivent 404 ou 405, et n'atteignent aucun service |
| L'écran « mon contrat » | une requête au lieu de deux ; 1 024 octets au lieu de 691 + 1 523 |
| Durée de l'écran, sur une même machine | 1,84 ms par le BFF, en parallèle ; 3,96 ms pour les deux appels l'un après l'autre |
| Sinistres arrêté | 200, le contrat sans les sinistres, et un avertissement ; Contrats arrêté : 502 |
| Ce que le BFF écarte | 11 champs sur 28, dont le courriel, l'IBAN et l'escalade interne |
| Ce que le BFF décide | rien : 0 paquet de Contrats ou de Sinistres parmi ses dépendances ; les refus du métier passent tels quels |

## Plan du chapitre

1. [Une passerelle par interface](passerelle/) : le routage des appels, ce
   qu'un proxy trop large laisse passer, des routes déclarées avec leurs
   méthodes.
2. [Composer pour l'écran](composition/) : deux services en une requête, en
   parallèle, et ce que devient l'écran quand l'un tombe.
3. [Traduire sans décider](traduire/) : ce que le BFF garde, écarte et
   renomme ; les refus du métier, qui restent ceux des contextes.
