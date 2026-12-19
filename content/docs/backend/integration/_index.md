---
title: "V.4 L'intégration entre contextes"
bookCollapseSection: true
weight: 4
---

# Chapitre V.4 — L'intégration entre contextes

Le contexte Contrats sait ce qui est couvert ; le contexte Sinistres en a
besoin à chaque déclaration. Il pourrait le demander à Contrats, à chaque
fois, par un appel HTTP. Ce chapitre fait l'inverse : **Contrats publie ce
qui change, Sinistres l'écoute et garde sa propre vue**. Il crée le second
service du livre, `exemples/sinistres`, à partir du même squelette que
Contrats, et le relie à Contrats par NATS JetStream.

## Le fil rouge : le dégât des eaux du samedi soir

Samedi, 22 h. Mme Martin déclare un dégât des eaux. Le gestionnaire de
sinistres doit savoir si son contrat le couvre ce jour-là, jusqu'à combien,
et si quelque chose a changé récemment. Ce même soir, le service Contrats
est en cours de mise à jour, et le broker redémarre.

| Situation | Ce qui peut mal tourner |
|---|---|
| Sinistres appelle Contrats à chaque déclaration | Contrats arrêté, plus aucune déclaration ne s'instruit ; une panne d'un contexte devient la panne de l'autre |
| Contrats publie après avoir validé sa transaction | Le processus s'arrête entre les deux : le plafond a changé, personne ne le saura jamais |
| Le broker est arrêté quand le plafond change | Contrats refuse la commande, ou la perd |
| Sinistres reçoit deux fois « plafond modifié » | Deux changements dans l'historique, et un gestionnaire qui croit à deux avenants |
| Contrats publie un nouvel événement, ou une version 2 | Sinistres s'arrête sur un message qu'il ne sait pas lire, ou le lit de travers |
| Une relivraison double l'événement suivant | « Plafond modifié » arrive avant « garantie ajoutée » : Sinistres garde un plafond faux, sans erreur |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 18, NATS 2.12 avec
JetStream, modules `exemples/contrats` et `exemples/sinistres`, binaires
compilés et lancés sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Délai entre la souscription chez Contrats et la couverture chez Sinistres | de 150 à 700 ms selon les passages (le relais lit l'outbox toutes les 200 ms) |
| NATS arrêté, trois commandes | 3 réponses 200, 3 événements en attente dans l'outbox, la sonde de Contrats à 503 |
| NATS revenu | l'outbox se vide, Sinistres rattrape les 3 changements dans l'ordre en environ 150 ms |
| Contrats arrêté | Sinistres répond aux trois vérifications, en 1,4 ms en moyenne |
| Le même événement publié trois fois | le stream en écarte un (même `Nats-Msg-Id`), la boîte de réception un autre : 2 changements, pas 3 |
| Un type inconnu, une version 2 | le premier est ignoré, le second part en file des messages morts ; le suivant passe |
| Une relivraison avec 100 messages en vol | Sinistres retient 8 000 € au lieu de 15 000 € ; avec 1 message en vol, 15 000 € |

## Plan du chapitre

1. [Publier](publier/) : l'événement d'intégration, l'outbox et son relais,
   et ce qui se passe quand le broker s'arrête.
2. [Consommer](consommer/) : la vue locale de Sinistres, la traduction à
   l'entrée, et l'autonomie qu'elle donne.
3. [Livré au moins une fois](idempotence/) : les doublons, les messages
   inconnus, la file des messages morts, et le prix de l'ordre.
