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
Contrats, et le relie à Contrats par un journal des événements, dans
Redpanda. En chemin, il distingue la messagerie du streaming, et dit
lequel choisir selon le cas d'usage.

## Le fil rouge : le dégât des eaux du samedi soir

Samedi, 22 h. Mme Martin déclare un dégât des eaux. Le gestionnaire de
sinistres doit savoir si son contrat le couvre ce jour-là, jusqu'à combien,
et si quelque chose a changé récemment. Ce même soir, le service Contrats
est en cours de mise à jour, et le broker redémarre. Le lundi suivant, on
découvre un bogue dans la vue de Sinistres : il faudra la refaire.

| Situation | Ce qui peut mal tourner |
|---|---|
| Sinistres appelle Contrats à chaque déclaration | Contrats arrêté, plus aucune déclaration ne s'instruit ; une panne d'un contexte devient la panne de l'autre |
| Contrats publie après avoir validé sa transaction | Le processus s'arrête entre les deux : le plafond a changé, personne ne le saura jamais |
| Le broker est arrêté quand le plafond change | Contrats refuse la commande, ou la perd |
| Sinistres reçoit deux fois « plafond modifié » | Deux changements dans l'historique, et un gestionnaire qui croit à deux avenants |
| Contrats publie un nouvel événement, ou une version 2 | Sinistres s'arrête sur un message qu'il ne sait pas lire, ou le lit de travers |
| Un événement en attente de relivraison, un autre passe devant | « Plafond modifié » arrive avant « garantie ajoutée » : Sinistres garde un plafond faux, sans erreur |
| La vue de Sinistres est fausse, ou perdue | Les messages acquittés ont disparu : il n'y a plus rien à relire pour la refaire |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 18, Redpanda
25.2 en un nœud, modules `exemples/contrats` et `exemples/sinistres`,
binaires compilés et lancés sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Délai entre une souscription chez Contrats et la couverture chez Sinistres | de 140 à 210 ms, système chaud (le relais lit l'outbox toutes les 200 ms) ; environ 2 s pour le premier événement après le démarrage |
| Redpanda arrêté, trois commandes | 3 réponses 200, 3 événements en attente dans l'outbox, la sonde de Contrats à 503 |
| Redpanda revenu | l'outbox se vide, Sinistres rattrape les 3 changements dans l'ordre en environ 2 s, reconnexions comprises |
| Contrats arrêté | Sinistres répond aux trois vérifications, en 1,4 ms en moyenne |
| La vue vidée, le journal relu depuis le début | la couverture reconstruite en 350 ms, identique à l'avant |
| Le même événement publié deux fois | deux copies dans le journal, une seule appliquée grâce à la boîte de réception |
| Un type inconnu, une version 2 | le premier est ignoré, le second part en file des messages morts ; le suivant passe |
| Une relivraison de 2 s, un topic par type | Sinistres retient 8 000 € au lieu de 15 000 € ; avec un journal dont la clé est le numéro du contrat, 15 000 € |

## Plan du chapitre

1. [Publier](publier/) : l'événement d'intégration, messaging ou
   streaming selon le cas d'usage, l'enveloppe CloudEvents, l'outbox et son
   relais, et ce qui se passe quand le broker s'arrête.
2. [Consommer](consommer/) : la vue locale de Sinistres, la traduction à
   l'entrée, l'autonomie qu'elle donne, et la vue reconstruite en relisant
   le journal.
3. [Livré au moins une fois](idempotence/) : les doublons, les messages
   inconnus, la file des messages morts, et l'ordre, qui se choisit par la
   clé du journal.
