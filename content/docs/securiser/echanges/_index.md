---
title: "VII.6 Les échanges entre services"
bookCollapseSection: true
weight: 6
---

# Chapitre VII.6 — Les échanges entre services

Les chapitres VII.2 et VII.3 vérifient qui est chaque **personne**. Entre
**services**, personne ne vérifie rien. Contrats publie, Sinistres
applique ; Sinistres commande, Indemnisation paie ; le sidecar transmet
une identité, l'API la croit. Quiconque atteint le réseau des services
peut parler à leur place.

C'est l'exigence E6 du chapitre VII.1 : *authentifier les services,
propager l'identité, valider chaque message reçu*. Ce chapitre donne un
compte à chaque service sur NATS, fait signer ses faits par Contrats, et
fait valider chaque événement à l'entrée de Sinistres.

## Le fil rouge : un faux contrat, un faux virement

Quelqu'un a pris pied sur le réseau des services : un poste, un conteneur
compromis. Il veut une couverture qui n'existe pas, pour y déclarer un
sinistre, et un virement vers son compte.

| Situation | Ce qui peut mal tourner |
|---|---|
| Un appel direct à l'API, avec de faux en-têtes d'identité | un plafond relevé au nom d'une autre, et inscrit comme tel dans l'audit |
| Un faux `contrat.souscrit.v1` dans le topic `contrats` | une couverture inventée, et un sinistre déclaré dessus |
| Un abonné de plus sur `indemnisation.>` | les IBAN des demandes de règlement, en clair |
| Une demande de règlement publiée à la main | un virement pour un dossier qui n'existe pas |

Résultats clés des démonstrations (le système du chapitre VII.3 :
Redpanda 25.2, NATS 2.12, Keycloak 26.8, oauth2-proxy 7.15, PostgreSQL
18, dans des conteneurs, sur une seule machine) :

| Mesure | Sans protection | Avec |
|---|---|---|
| Appel direct à l'API, en-têtes de Mme Garnier | 200, audit au nom de Mme Garnier | 200 : le réseau, au chapitre VIII.4 |
| Faux contrat H-6666 | couverture créée, sinistre déclaré (201) | couverture 404, déclaration 404, message en DLQ : non signé |
| Vrai événement copié et modifié | — | en DLQ : signature fausse |
| Écoute des commandes | IBAN lu en clair | connexion refusée |
| Virement demandé à la main | 50 000 € versés | refusé, sans compte comme avec celui d'Indemnisation |

## Plan du chapitre

1. [Qui parle à qui ?](qui/) : quatre attaques depuis le réseau des
   services, et la confiance implicite que chacune exploite.
2. [Un compte par service sur le bus](bus/) : NATS n'accepte que Sinistres
   et Indemnisation, chacun limité à ses sujets.
3. [Signer les faits, valider à l'entrée](signer/) : Contrats signe ses
   événements, Sinistres les vérifie avant de les appliquer ; l'identité
   de la personne reste dans les appels et dans l'audit.
