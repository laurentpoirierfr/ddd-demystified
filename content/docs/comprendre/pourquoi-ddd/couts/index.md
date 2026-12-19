---
title: "I.1.3 Ce qu'il coûte, et quand s'en passer"
weight: 3
---

# I.1.3 Ce qu'il coûte, et quand s'en passer

## Deux fois plus de code

Le modèle du domaine n'est pas gratuit. Compté sur la démonstration du
chapitre, lignes non vides et hors commentaires ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Fichiers                     Lignes
anemique/*.go                    47
domaine/*.go (hors tests)        96
domaine/*_test.go                55
```

Le modèle anémique tient en 47 lignes pour trois calculs ; le modèle du
domaine en demande 96 pour un seul, plus 55 lignes de tests. La différence
tient dans les types `Montant` et `Periode`, les constructeurs qui refusent
les valeurs invalides et les erreurs nommées. Sur un exemple de cette taille,
le rapport est défavorable. Il s'inverse quand les règles se multiplient : un
quatrième programme coûte une ligne d'appel au modèle du domaine, et un
quatrième calcul, avec ses propres malentendus, au modèle anémique.

## Le vrai coût : le temps avec le métier

Les lignes de code sont le coût le plus petit. Le DDD demande surtout :

- **du temps d'experts du métier**, qui ont autre chose à faire : ateliers
  d'Event Storming, relecture du langage commun, réponses aux questions des
  développeurs ;
- **des développeurs qui s'intéressent au métier**, et acceptent de passer
  une journée sur un mur de post-it plutôt que dans leur éditeur ;
- **de la patience** : le premier modèle est faux. On le corrige à chaque
  fois qu'une conversation révèle un malentendu, et ce travail ne s'arrête
  pas ;
- **de la discipline** : un modèle riche se dégrade en modèle anémique dès
  qu'on contourne ses méthodes « pour aller vite ».

## Quand s'en passer

Le DDD vaut son coût là où la complexité essentielle est forte et durable. Ce
n'est pas le cas partout, même dans une compagnie d'assurance.

| Signe | Plutôt DDD | Plutôt un CRUD simple |
|---|---|---|
| Les règles | nombreuses, avec des exceptions, débattues par le métier | peu nombreuses : saisir, lire, modifier |
| Le vocabulaire | piégeux, un mot change de sens selon le service | évident |
| La durée de vie | des années, avec des évolutions réglementaires | un outil ponctuel |
| L'avantage | différencie la compagnie (tarification, indemnisation) | le même partout (annuaire des agences, paie) |
| Les experts | disponibles pour en parler | absents, ou le métier est déjà dans un progiciel |

Le [chapitre III.1](../../../decouper/) en fait une méthode : on distingue le
domaine **cœur**, où la compagnie se distingue et où le DDD s'applique
pleinement, des domaines **de support** et **génériques**, où un CRUD, un
progiciel ou un service externe suffisent. Dans ce livre, la tarification et
l'indemnisation sont du cœur ; la gestion des agences ou l'envoi des courriers
ne le sont pas.

> [!TIP]
> Le DDD stratégique sert partout, même sur un CRUD : un langage commun et des
> frontières claires ne coûtent presque rien. Le DDD tactique (agrégats,
> événements, objets-valeurs partout) se réserve au domaine cœur.

## Les malentendus courants

| On entend | En réalité |
|---|---|
| « Le DDD, c'est des agrégats et des dépôts » | C'est d'abord le langage et les frontières ; les motifs tactiques viennent après |
| « Le DDD impose les microservices » | Un contexte délimité peut être un module dans un monolithe ; la partie VIII déploie plusieurs services, mais ce n'est pas une obligation |
| « Le DDD impose CQRS et l'*event sourcing* » | Ce sont des options pour certains contextes (chapitre V.6), pas des prérequis |
| « On fait le modèle une fois, au début » | Le modèle se corrige en continu, à chaque malentendu découvert |

## Ce qu'il faut retenir du chapitre

- **La difficulté d'un logiciel de gestion est dans le métier, pas dans la
  technique** : la fuite du 20 février a reçu trois réponses fausses de trois
  programmes qui compilaient et passaient leurs tests.
- **Ces erreurs sont des malentendus**, et aucun outil ne les détecte : il
  faut un langage commun entre le métier et les développeurs.
- **Une règle doit avoir un seul endroit et un seul propriétaire** : dans le
  code, une méthode du modèle ; dans le système, un contexte délimité.
- **Un modèle du domaine refuse les données absurdes** : des objets-valeurs
  validés à la construction rendent un contrat incohérent impossible.
- **Le DDD coûte du code et surtout du temps avec le métier** : il se
  réserve, pour sa partie tactique, au domaine cœur, là où la complexité
  essentielle est forte et durable.
