---
title: "III.3.1 Les motifs de relation"
weight: 1
---

# III.3.1 Les motifs de relation

## Amont et aval

Entre deux contextes, la première question n'est pas « qui appelle qui ? »
mais « **quel modèle s'impose** ? ». Le contexte **amont** (*upstream*) fait
évoluer son modèle ; le contexte **aval** (*downstream*) en dépend et subit
ses changements. Le sens des données n'y change rien : la comptabilité est
en amont des contrats parce que son plan de comptes s'impose à eux, même si
ce sont les contrats qui lui envoient les primes.

Eric Evans a nommé les relations les plus fréquentes. Elles se rangent en
trois familles.

## Les relations symétriques

| Motif | Ce que c'est | Quand |
|---|---|---|
| **Partenariat** | deux équipes réussissent ou échouent ensemble ; elles planifient et livrent ensemble | deux contextes cœur très liés : les sinistres et l'indemnisation |
| **Noyau partagé** (*shared kernel*) | un petit morceau de modèle, et de code, commun aux deux, modifié seulement d'un commun accord | rarement : des types de base stables, et deux équipes très proches |

Le noyau partagé est le plus dangereux : il recrée, en petit, le modèle
unique du chapitre III.2. Il ne se justifie que s'il reste minuscule.

## Les relations amont-aval : ce que peut l'aval

| Motif | Ce que c'est | Quand |
|---|---|---|
| **Client-fournisseur** | l'aval pèse sur les priorités de l'amont ; ils négocient les changements | les deux équipes sont dans la même organisation et l'amont accepte d'écouter |
| **Conformiste** | l'aval adopte le modèle de l'amont tel quel | l'amont n'écoutera pas, et son modèle convient assez |
| **Couche anticorruption** (*anticorruption layer*, ACL) | l'aval traduit le modèle de l'amont dans le sien, à sa frontière | l'amont n'écoutera pas, et son modèle ne convient pas, ou risque de contaminer |

Quand l'aval n'a **aucune influence** (un progiciel, un système historique,
un éditeur), il n'a que deux choix : se conformer ou se protéger.

## Les relations amont-aval : ce qu'offre l'amont

| Motif | Ce que c'est |
|---|---|
| **Hôte ouvert** (*open host service*) | l'amont publie un service pensé pour plusieurs clients, au lieu d'une intégration sur mesure par client |
| **Langage publié** (*published language*) | un format d'échange documenté et versionné : un schéma d'événements, un contrat d'API |

Les deux vont souvent ensemble : une API ouverte, décrite par un schéma
publié. Il reste un dernier motif, les **chemins séparés** (*separate
ways*) : deux contextes qui renoncent à s'intégrer, parce que le coût
dépasse le gain. Il ne se dessine pas : c'est l'absence de trait.

## Une carte qui se vérifie

Ces motifs ont des règles simples, que le programme
`exemples/strategie` vérifie sur une carte décrite en YAML. Voici un premier
jet, dessiné trop vite ([`fautive.yaml`](fautive.yaml),
[`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . carte rapport fautive.yaml
Premier jet : 5 contextes, 4 relations
  ÉCHEC   Sinistres → Indemnisation : un partenariat est symétrique, sans amont ni aval
  ÉCHEC   Comptabilité → Contrats : l'aval n'a aucune influence, il doit se conformer ou se protéger
  ÉCHEC   Contrats → Encaissement : contexte inconnu "Encaissement"
  attention Souscription → Contrats : un noyau partagé soude les deux équipes
…
(code de sortie : 1)
```

Chaque erreur dit une vraie confusion :

- un partenariat où l'un est « conformiste » de l'autre n'est pas un
  partenariat : l'un des deux impose son modèle ;
- une relation où l'aval n'a aucune influence, sans dire comment il s'en
  accommode, cache une décision qui n'a pas été prise ;
- l'« encaissement » n'est pas un contexte : le chapitre III.2 l'a rangé
  dans les contrats.

L'avertissement, lui, signale un choix à justifier : souscription et
contrats voulaient partager le code du contrat. C'est exactement ce que le
chapitre III.2 a défait.

Suite : [La carte de la compagnie](../compagnie/).
