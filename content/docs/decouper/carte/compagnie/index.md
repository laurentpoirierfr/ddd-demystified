---
title: "III.3.2 La carte de la compagnie"
weight: 2
---

# III.3.2 La carte de la compagnie

## Les relations retenues

Les contextes du [chapitre III.2](../../contextes/frontieres/), plus deux
voisins qui ne sont pas à nous : la **comptabilité**, un progiciel du
marché, et la **gestion historique**, l'ancien système où vivent encore les
contrats souscrits avant la refonte (`exemples/strategie/carte.yaml`
dans le dépôt, [`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Compagnie d'assurance, carte des contextes : 8 contextes, 9 relations
  attention Comptabilité → Indemnisation : un contexte cœur adopte le modèle d'un autre
  ok      relations cohérentes
  Souscription       → Contrats       client-fournisseur ; amont : langage publié
  Gestion historique → Contrats       aucune ; aval : anticorruption
  Contrats           → Sinistres      client-fournisseur ; amont : hôte ouvert, langage publié ; aval : anticorruption
  Sinistres          ⇄ Indemnisation  partenariat
  Comptabilité       → Indemnisation  aucune ; aval : conformiste
  Comptabilité       → Contrats       aucune ; aval : conformiste
  Contrats           → Espace assuré  client-fournisseur ; amont : hôte ouvert ; aval : conformiste
  Sinistres          → Espace assuré  client-fournisseur ; amont : hôte ouvert ; aval : conformiste
  Identité           → Espace assuré  aucune ; amont : langage publié ; aval : conformiste
```

Le même fichier donne le dessin :

![La carte des contextes de la compagnie : huit contextes, une flèche de l'amont vers l'aval pour chaque relation, avec les motifs à chaque bout](carte.svg)

## Pourquoi ces choix

| Relation | Motif | La raison |
|---|---|---|
| Souscription → Contrats | client-fournisseur, langage publié | l'événement « contrat souscrit » a un schéma publié ; les contrats peuvent demander d'y ajouter un champ |
| Contrats → Sinistres | hôte ouvert, couche anticorruption | les contrats servent plusieurs clients par une API ; les sinistres traduisent le contrat en `ContratCouvrant`, la copie datée du chapitre III.2 |
| Sinistres ⇄ Indemnisation | partenariat | deux contextes cœur, mêmes gestionnaires, livrés ensemble |
| Gestion historique → Contrats | couche anticorruption | l'ancien système ne changera pas, et son modèle ne doit pas entrer : c'est l'objet du chapitre III.5 |
| Contrats, Sinistres → Espace assuré | conformiste | l'espace assuré n'a pas de modèle propre : il montre celui des autres |
| Identité → Espace assuré | conformiste, langage publié | Keycloak parle OpenID Connect, et personne ne le traduira |

## Le choix discutable

Le programme signale un point : l'**indemnisation**, contexte cœur, est
conformiste de la comptabilité. Elle adopte ses codes de compte et ses
règles d'écriture tels quels. C'est accepté ici, pour une raison : ces
règles viennent de la réglementation comptable, pas d'un caprice du
progiciel, et l'indemnisation n'a rien à y gagner à les traduire.

Mais l'avertissement mérite d'être écrit sur la carte. Si le progiciel
impose un jour une notion qui heurte le modèle de l'indemnisation (un
règlement découpé autrement, par exemple), la relation devra devenir une
couche anticorruption. La page suivante montre ce que ce conformisme coûte
déjà.

> [!TIP]
> La carte est un document vivant : elle se relit à chaque changement
> d'équipe, de fournisseur ou de modèle. La garder en YAML dans le dépôt,
> vérifiée par un test, l'empêche de vieillir en silence.

Suite : [Lire la carte](../impact/).
