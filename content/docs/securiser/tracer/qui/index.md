---
title: "VII.4.1 Qui a décidé ?"
weight: 1
---

# VII.4.1 Qui a décidé ?

## Une question, trois mois plus tard

Le chapitre VII.3 a fait respecter les droits : M. Lefebvre ne relève pas
un plafond au-delà de sa délégation, et seule Mme Martin change l'IBAN de
son indemnité. Trois mois plus tard, un audit interne relit le contrat
H-1042, dont le plafond incendie est passé de 140 000 € à 200 000 €, puis
à 180 000 €. Il pose trois questions :

- **qui** a porté le plafond à 200 000 €, et avec quel pouvoir ?
- **qui** a tenté, sans succès, de faire autre chose ?
- et peut-on **croire** la réponse ?

M. Lefebvre affirme ne jamais avoir accordé plus de 150 000 €. C'est
l'exigence E4 du chapitre VII.1 : *tracer qui a décidé quoi, quand, sur
quelle base, sans pouvoir le réécrire*. Elle vise huit menaces du
registre. Avant d'y répondre, il faut regarder ce que le système garde
déjà.

## Ce que gardent les traces qui existent

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système du chapitre VII.3.
Elle rejoue ses gestes, avec le scénario commun du chapitre
([`scenario.sh`](../scenario.sh)) :

- sur le plafond de H-1042, M. Lefebvre tente 200 000 € (refusé),
  Mme Garnier l'accorde, puis M. Lefebvre le ramène à 180 000 € ;
- sur le dossier S-000001, Mme Martin déclare, M. Durand le cherche,
  M. Lefebvre missionne M. Roussel et Mme Martin tente d'expertiser. Puis
  M. Roussel expertise, et le nouvel IBAN est donné, d'abord par M. Lefebvre
  (refusé), ensuite par Mme Martin.

Elle lit ensuite chaque trace qui existait avant ce chapitre.

**Le fait publié** par Contrats (chapitre V.4) dit ce qui a changé, pas
qui l'a voulu :

```text
== Le fait publié : contrat.plafond-modifie.v1, dans le journal contrats
  metadata : ce_source=assurance/contrats ce_subject=H-1042 ce_type=contrat.plafond-modifie.v1
  data     : {"contrat":"H-1042","nature":"incendie","ancien_centimes":14000000,"nouveau_centimes":20000000}
```

C'est voulu : un événement est un fait du domaine, publié à d'autres
contextes. Sinistres a besoin du nouveau plafond, pas du nom du
gestionnaire. Y mettre l'auteur, ce serait publier une donnée personnelle
à tous les abonnés du journal (chapitre VII.5).

**L'historique du dossier**, que l'agrégat tient depuis la partie V, dit
quoi et quand, pas qui :

```text
== L'historique du dossier S-000001
  déclaration : degat-des-eaux le 02/04/2026
  expert missionné : roussel
  expertise : dommages 3 450,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 2 000,00 €
```

« Expert missionné : roussel », mais missionné par qui ? Et les tentatives
refusées n'y sont pas : un refus ne change pas le dossier.

**Le journal de l'API** dit qu'une requête est passée, avec son statut,
pas qui l'a faite :

```text
== Le journal de l'API Contrats : les requêtes sur le plafond
  PUT /v1/contrats/H-1042/garanties/incendie/plafond 403
  PUT /v1/contrats/H-1042/garanties/incendie/plafond 200
  PUT /v1/contrats/H-1042/garanties/incendie/plafond 200
  champs d'une ligne : bytes, duration, level, method, msg, path, request_id, service, status, time, version
```

**Le journal du sidecar** est le plus proche d'une réponse. oauth2-proxy
note, pour chaque appel, le courriel de la personne :

```text
== Le journal du sidecar de Contrats
  1 × PUT  /v1/contrats/H-1042/garanties/incendie/plafond 200  garnier@example.com
  1 × PUT  /v1/contrats/H-1042/garanties/incendie/plafond 200  lefebvre@example.com
  1 × PUT  /v1/contrats/H-1042/garanties/incendie/plafond 403  lefebvre@example.com
```

M. Lefebvre et Mme Garnier ont tous deux changé le plafond avec succès.
Lequel a demandé 200 000 € ? Le corps de la requête n'est pas journalisé,
et ne doit pas l'être : il peut contenir un IBAN. Le 403 de M. Lefebvre
n'a pas de motif. Rien ne dit non plus sur quelle base Mme Garnier a
décidé : qu'elle était gestionnaire senior *à ce moment-là*.

## Ce qui manque

Aucune de ces traces ne répond à l'audit, et chacune pour une raison qui
tient à son rôle :

| Trace | Son rôle | Ce qu'il lui manque |
|---|---|---|
| Fait publié | informer les autres contextes | l'auteur (et il ne doit pas l'avoir) |
| Historique du dossier | raconter le dossier à l'assuré | l'auteur, les tentatives refusées |
| Journal de l'API | exploiter le service | l'identité, le contenu |
| Journal du sidecar | exploiter l'authentification | le contenu, la décision, le motif, la base |

Les journaux techniques ont un autre défaut : ils sont faits pour être
**jetés**. Ils sont rotés au bout de quelques jours, ou filtrés par un
collecteur. Quiconque administre la machine peut aussi les modifier sans
que personne ne le voie. L'audit, lui, se garde des années, aussi longtemps
qu'une décision peut être contestée, et doit être cru.

Il faut donc une trace de plus, faite pour cette question : un **journal
d'audit métier**. Il dit qui (identité et rôles au moment du geste), quel
geste, sur quoi, quelle décision et pourquoi. Il est écrit par le service
qui décide, au moment où il décide, et on ne peut pas le réécrire sans
que cela se voie. C'est l'objet des deux pages suivantes.
