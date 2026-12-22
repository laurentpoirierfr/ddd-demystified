---
title: "VIII.5 L'observabilité"
bookCollapseSection: true
weight: 5
---

# Chapitre VIII.5 — L'observabilité

Un sinistre traverse le BFF, l'API Sinistres, Redpanda, le worker, NATS
et Indemnisation, puis revient. Quand Mme Martin attend son
règlement plus longtemps que prévu, la question « où est-il passé ? » n'a
pas de réponse dans un seul journal. Chaque service sait ce qu'il a fait ;
aucun ne sait ce que les autres en ont fait.

Une trace répond à cette question. Elle suit une requête de service en
service, y compris à travers les bus, et montre ce que chacun a fait et
combien de temps cela a pris. Les services du livre sont instrumentés avec
OpenTelemetry depuis le chapitre V.1. Ce chapitre les relie dans le
cluster : un collecteur, Jaeger, et un parcours complet. Il ajoute aussi
deux règles : une trace ne dit pas qui est Mme Martin, et l'entrée publique
ne laisse pas l'appelant choisir la trace.

## Le fil rouge : le règlement de Mme Martin

Mme Martin déclare un incendie depuis l'espace assuré. Un gestionnaire
missionne un expert, qui chiffre les dommages. Sinistres demande le
règlement à Indemnisation, qui paie et répond.

| Question | Sans traces |
|---|---|
| Où la demande de règlement a-t-elle attendu ? | un journal par service, à recouper à la main par l'heure |
| Indemnisation a-t-il reçu la commande ? | son journal, s'il en a écrit un |
| Que contient la trace d'un assuré ? | ce que chaque bibliothèque y met d'office : son adresse IP, son navigateur |
| Qui choisit l'identifiant d'une trace ? | celui qui envoie l'en-tête `traceparent`, y compris depuis Internet |

## Résultats clés

Les démonstrations tournent sur minikube 1.39, avec Kubernetes 1.37, le
collecteur OpenTelemetry 0.167 et Jaeger 2.23, sur une seule machine. Les
durées varient d'un passage à l'autre ; la forme des traces, non.

| Mesure | Résultat |
|---|---|
| La déclaration depuis l'écran | une trace : BFF, API, Redpanda, worker |
| L'expertise jusqu'au règlement | une trace de 64 spans, sur 3 services, Indemnisation compris |
| Un `traceparent` inventé, envoyé au BFF | non repris : nouvelle trace, et un lien vers le contexte reçu |
| Un span piégé (IP, navigateur, courriel, IBAN) | IP et navigateur retirés, courriel et IBAN masqués |
| Les traces réelles des dix dernières minutes | aucun courriel, IBAN, nom ou code d'autorisation |
| Taux d'échantillonnage à zéro chez Sinistres | ni sa trace, ni celle d'Indemnisation : la décision voyage |
| Ce que pèse la trace de la saga | 65 spans, dont 51 requêtes SQL, 50 Kio |

![Le chemin d'une trace, du navigateur à Indemnisation, et des spans jusqu'à Jaeger](chemin.svg)

## Plan du chapitre

1. [Une trace, de l'écran au règlement](trace/) : le collecteur et Jaeger,
   le contexte à travers HTTP, Redpanda et NATS, deux défauts trouvés en
   regardant les vraies traces.
2. [Ce que la trace ne doit pas dire](personnes/) : les attributs posés
   d'office, le collecteur qui retire et masque, la fouille des traces.
3. [Échantillonner et garder](exploiter/) : la décision prise à la racine,
   les journaux reliés à la trace, ce que coûte une trace.
