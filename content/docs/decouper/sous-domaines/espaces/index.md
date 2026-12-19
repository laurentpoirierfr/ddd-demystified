---
title: "III.1.1 Le problème et la solution"
weight: 1
---

# III.1.1 Le problème et la solution

## Deux espaces

Le DDD distingue deux façons de regarder un système.

- L'**espace du problème** : ce que fait le métier, indépendamment de tout
  logiciel. La compagnie tarifait, instruisait des sinistres et indemnisait
  bien avant d'avoir un ordinateur. Le **domaine** est l'assurance de biens ;
  ses **sous-domaines** sont les grandes activités qui le composent.
- L'**espace de la solution** : ce qu'on construit pour servir ce métier. Les
  **contextes délimités**, les modèles, les services et les bases de données
  appartiennent à cet espace (chapitre III.2).

| Espace du problème | Espace de la solution |
|---|---|
| domaine, sous-domaines | contextes délimités, modèles |
| existe sans logiciel | n'existe que dans le logiciel |
| on le **découvre** | on le **conçoit** |
| la tarification, l'indemnisation | le service de tarification, son modèle Go |

La distinction sert surtout à ne pas confondre une activité du métier avec
le découpage du logiciel. Un sous-domaine peut être servi par plusieurs
contextes, ou un contexte servir plusieurs sous-domaines. Dans le cas idéal,
les deux coïncident ; ce n'est pas toujours possible, notamment quand un
logiciel existant impose déjà son découpage.

## Découvrir les sous-domaines

Les sous-domaines ne s'inventent pas en réunion d'architecture : ils se
découvrent dans les ateliers. Les phases de la vue d'ensemble
([chapitre II.1](../../../explorer/vue-ensemble/lecture/)) en sont la
première trace, complétée par ce que les experts ont décrit et par ce que
les murs ne montrent pas, parce que personne n'en parlait :

| Trace dans les ateliers | Sous-domaine |
|---|---|
| phase Souscription ; points chauds sur les tarifs hors grille | tarification, souscription |
| phase Vie du contrat ; avenants, échéances | gestion des contrats |
| phase Prime ; relances, impayés | encaissement des primes |
| phases Sinistre et Indemnisation | gestion des sinistres, indemnisation |
| phase Recours | recours |
| le service SMS, les courriers de refus | courriers et SMS |
| les écrans de connexion, les rôles | identité et accès |
| les écritures envoyées à la comptable | comptabilité générale |
| la recherche de l'agence la plus proche | annuaire des agences |

Onze sous-domaines. La tarification a été séparée de la souscription :
calculer un prix et décider d'accepter un risque sont deux métiers, avec
deux équipes d'experts, les actuaires et les souscripteurs.

> [!NOTE]
> La liste n'est pas définitive. Un sous-domaine qu'on croyait unique se
> révèle double (la gestion des sinistres de masse et celle des sinistres
> graves, par exemple), ou deux se confondent. La liste se revoit à chaque
> atelier de vue d'ensemble.

Suite : [Cœur, support, générique](../types/).
