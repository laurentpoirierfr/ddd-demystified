---
title: "V.6 CQRS et projections"
bookCollapseSection: true
weight: 6
---

# Chapitre V.6 — CQRS et projections

Le sinistre du chapitre V.5 est fait pour décider. Il protège ses règles,
un dossier à la fois, dans une transaction. Le tableau de bord du service
sinistres pose d'autres questions : combien de dossiers à chaque étape,
combien d'argent en attente, quels dossiers traînent. Il les pose sur tous
les dossiers à la fois, chaque matin et à chaque rafraîchissement. Ce
chapitre sépare les deux usages : **CQRS** (*Command Query Responsibility
Segregation*), un modèle pour écrire et un autre pour lire. Le modèle de
lecture est tenu à jour par une **projection**, qui lit le journal des
sinistres.

## Le fil rouge : le tableau de bord du lundi matin

La responsable du service sinistres ouvre son tableau de bord. Il compte les
dossiers par nature et par étape, avec leurs indemnités, et liste les
dossiers confiés à un gestionnaire senior et toujours ouverts. En juillet,
elle pose une question nouvelle : combien de jours entre la déclaration et
le rapport de l'expert, mois par mois, depuis janvier ?

| Situation | Ce qui peut mal tourner |
|---|---|
| Le tableau est calculé à partir des dossiers, à chaque affichage | chaque rafraîchissement relit tous les documents JSON des dossiers |
| Un compteur est mis à jour dans la transaction du dossier | chaque déclaration attend son tour sur la même ligne de compteur |
| Le tableau est tenu à part, par un consommateur | il est en retard, et l'écran doit le dire |
| Le consommateur reçoit deux fois le même événement | un dossier compte deux fois |
| La question de juillet porte sur des faits de janvier | le tableau ne les a pas gardés |
| Un bogue a faussé les compteurs | il faut savoir les refaire |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 17 pour les tests
et 18 pour le système complet, Redpanda 25.2, module `exemples/sinistres`) :

| Mesure | Résultat |
|---|---|
| Six mois de sinistres, joués par le vrai service | 8 801 dossiers, 40 587 transactions, 36 668 événements |
| Les compteurs du tableau, lus dans les dossiers puis dans le modèle de lecture | 1 401 pages et 6,29 ms, contre 15 pages et 0,25 ms ; les mêmes réponses |
| Retard du tableau sur l'API | de 10 ms à quelques centaines de millisecondes, selon le moment où passe le relais |
| Worker arrêté | l'API écrit toujours ; le tableau répond, à jour au dernier événement appliqué, et rattrape en 230 ms au redémarrage |
| Le journal relu depuis le début | 8 événements relus, 0 appliqué une seconde fois |
| La question de juillet | une projection nouvelle retrouve 1 239 rapports d'expertise depuis janvier, en 3,5 s |
| Le tableau vidé puis reconstruit | 7 418 événements en 6,4 s ; les mêmes compteurs |

## Plan du chapitre

1. [Lire autrement qu'on écrit](lecture/) : ce que le modèle d'écriture fait
   mal pour le tableau, et le modèle fait pour la lecture.
2. [La projection](projection/) : le journal des sinistres, le retard
   assumé, les doublons écartés par le rang.
3. [Reconstruire](reconstruire/) : une question nouvelle sur le passé, le
   tableau refait, et l'*event sourcing*, qui n'est pas obligatoire.
