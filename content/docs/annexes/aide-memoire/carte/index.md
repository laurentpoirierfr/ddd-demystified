---
title: "C.3 La carte des contextes"
weight: 3
---

# C.3 La carte des contextes

## Les relations

Une flèche va de l'**amont**, qui fournit un modèle, vers l'**aval**, qui
en dépend. Un changement en amont se propage en aval ; l'inverse ne se
produit que si l'amont l'accepte ([III.3.1](../../../decouper/carte/motifs/)).

| Motif | Abréviation | Qui | Ce que c'est |
|---|---|---|---|
| **Partenariat** | — | les deux | deux équipes qui réussissent ou échouent ensemble, et planifient ensemble |
| **Noyau partagé** | — | les deux | un petit morceau de modèle et de code commun, modifié d'un commun accord |
| **Client-fournisseur** | — | la relation | l'aval pèse sur les priorités de l'amont ; les changements se négocient |
| **Conformiste** | CF | l'aval | il adopte le modèle de l'amont tel quel |
| **Couche anticorruption** | ACL | l'aval | il traduit le modèle de l'amont dans le sien, à sa frontière |
| **Hôte ouvert** | HO | l'amont | il publie un service pensé pour plusieurs clients |
| **Langage publié** | LP | l'amont | il documente et versionne son format d'échange |
| **Chemins séparés** | — | aucun | les deux renoncent à s'intégrer ; il n'y a pas de trait |

Les trois attitudes de l'aval se lisent ensemble : **négocier**
(client-fournisseur), **adopter** (conformiste), **traduire** (couche
anticorruption). Ce que fait l'amont, hôte ouvert et langage publié, se
combine avec chacune.

## Choisir une relation

![Choisir une relation entre deux contextes : faut-il les intégrer ? sinon, chemins séparés ; les équipes réussissent-elles ensemble ? alors partenariat, ou noyau partagé ; l'amont écoute-t-il l'aval ? alors client-fournisseur ; son modèle convient-il ? alors conformiste, sinon couche anticorruption. Côté amont, pour plusieurs clients : hôte ouvert et langage publié.](choisir.svg)

Deux remarques sur cet arbre :

- **Le conformisme se propage.** Un contexte qui suit le modèle d'un autre
  transmet ses changements à ceux qui le suivent à leur tour. Une couche
  anticorruption arrête la propagation ([III.3.3](../../../decouper/carte/impact/)).
- **Un contexte cœur ne devrait pas être conformiste.** Son modèle est ce qui
  distingue l'entreprise ; l'adopter d'un autre, c'est y renoncer. Le
  programme de la carte le signale.

## La carte de la compagnie

![La carte des contextes de la compagnie : huit contextes, une flèche de l'amont vers l'aval pour chaque relation, avec les motifs à chaque bout](../../../decouper/carte/compagnie/carte.svg)

La carte est décrite dans le dépôt
([`carte.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/strategie/carte.yaml)),
et un programme la vérifie ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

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

L'avertissement est accepté en connaissance de cause : l'indemnisation suit
la comptabilité parce que ses règles viennent de la réglementation
([III.3.3](../../../decouper/carte/impact/)).

## Les contextes et les équipes

| Question | Réponse | Où |
|---|---|---|
| Combien d'équipes par contexte ? | une, propriétaire ; une équipe peut en tenir plusieurs, petits | [III.4.3](../../../decouper/equipes/proprietaire/) |
| Quel type d'équipe pour un contexte métier ? | alignée sur un flux | [III.4.2](../../../decouper/equipes/topologies/) |
| Que devient un partenariat entre équipes ? | une collaboration, temporaire ou réservée aux partenaires | [III.4.2](../../../decouper/equipes/topologies/) |
| Que devient un hôte ouvert ? | un service, consommé sans coordination | [III.4.2](../../../decouper/equipes/topologies/) |
| Qui tient le système historique pendant qu'on le remplace ? | un seul propriétaire par contrat à la fois, et un aiguillage | [III.6](../../../decouper/etrangleur/) |
