---
title: "VII.4 Traçabilité et audit"
bookCollapseSection: true
weight: 4
---

# Chapitre VII.4 — Traçabilité et audit

Le chapitre VII.3 fait respecter les droits : chaque geste est permis ou
refusé, selon le domaine. Il reste à pouvoir dire, plus tard, **qui a
décidé quoi, quand, et sur quelle base**, et à pouvoir le croire. C'est
l'exigence E4 du chapitre VII.1, qui vise huit menaces du registre : la
valeur d'un bien gonflée après un sinistre, une garantie retirée puis
niée, un plafond relevé au-delà d'une délégation, un expert complaisant.

Ce chapitre ajoute à Contrats et à Sinistres un **journal d'audit
métier**, écrit par le service qui décide, dans la transaction du geste,
et chaîné pour qu'on ne puisse pas le réécrire sans que cela se voie.

## Le fil rouge : qui a porté le plafond à 200 000 € ?

Trois mois après les gestes du chapitre VII.3, un audit interne relit le
contrat H-1042. M. Lefebvre affirme n'avoir jamais accordé plus de
150 000 €. Qui dit vrai, et peut-on croire la réponse ?

| Situation | Ce qui peut mal tourner |
|---|---|
| L'audit cherche l'auteur d'un changement de plafond | l'événement publié n'a pas d'auteur, le journal technique pas de contenu |
| L'audit cherche les tentatives refusées | un refus ne change rien, et ne laisse aucune trace métier |
| Un geste réussit, son inscription échoue | un plafond changé sans auteur |
| Un administrateur de la base veut effacer une décision | il modifie la ligne, ou recalcule tout le journal |

Résultats clés des démonstrations (le système du chapitre VII.3 : Keycloak
26.8, oauth2-proxy 7.15, PostgreSQL 18, dans des conteneurs, sur une seule
machine) :

| Mesure | Résultat |
|---|---|
| Les traces existantes, sur le plafond de H-1042 | le fait publié et le journal de l'API : sans auteur ; le sidecar : deux auteurs, sans contenu ni motif |
| Le journal d'audit de Contrats | 5 entrées : qui, quoi, la décision, le motif du refus de M. Lefebvre, les rôles de Mme Garnier |
| Le journal d'audit de Sinistres | 7 entrées, dont 3 tentatives : la lecture de M. Durand, l'expertise de Mme Martin, le changement d'IBAN de M. Lefebvre |
| IBAN complet ou jeton dans le journal | 0 |
| `UPDATE`, `DELETE`, `TRUNCATE` sur le journal | refusés par le déclencheur |
| Une entrée réécrite, déclencheur désarmé | « chaîne rompue : entrée 4 : contenu modifié après coup » |
| Toute la chaîne recalculée en SQL | la chaîne se vérifie de nouveau ; l'ancre publiée avant : « le journal a été réécrit » |

## Plan du chapitre

1. [Qui a décidé ?](qui/) : ce que gardent le fait publié, l'historique
   du dossier, le journal de l'API et celui du sidecar, et ce qui leur
   manque.
2. [Un journal d'audit métier](journal/) : une entrée par décision, écrite
   dans la transaction du geste ; les refus consignés à part ; ce que le
   journal ne garde pas.
3. [Un journal qu'on ne réécrit pas sans le voir](chaine/) : un
   déclencheur, une chaîne d'empreintes, une ancre publiée ailleurs ; un
   administrateur qui efface une décision.
