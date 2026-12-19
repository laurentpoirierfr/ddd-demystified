---
title: "III.3.3 Lire la carte"
weight: 3
---

# III.3.3 Lire la carte

## Suivre un changement

Une carte sert surtout à répondre à une question : **si ce modèle change,
qui est touché ?** Les motifs donnent la réponse :

- un **conformiste** change son modèle avec l'amont, et transmet le
  changement à ceux qui le suivent à leur tour ;
- une **couche anticorruption** absorbe le changement : seule la traduction
  bouge, le modèle de l'aval reste ;
- un **client** négocie, et le changement se planifie ;
- un **partenaire** se coordonne.

Le programme suit ces règles de proche en proche
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . impact "Contrats" carte.yaml
Le modèle de Contrats change :
  Espace assuré  change son modèle : conformiste de Contrats
  Sinistres      adapte sa couche anticorruption, son modèle ne bouge pas
== go run . impact "Comptabilité" carte.yaml
Le modèle de Comptabilité change :
  Contrats       change son modèle : conformiste de Comptabilité
  Espace assuré  change son modèle : conformiste de Contrats
  Indemnisation  change son modèle : conformiste de Comptabilité
  Sinistres      se coordonne : partenaire d'Indemnisation
== go run . impact "Gestion historique" carte.yaml
Le modèle de Gestion historique change :
  Contrats       adapte sa couche anticorruption, son modèle ne bouge pas
== go run . impact "Souscription" carte.yaml
Le modèle de Souscription change :
  Contrats       négocie avec Souscription (client-fournisseur)
```

## Ce que la carte révèle

**Le changement comptable est le plus coûteux.** C'est le fil rouge du
chapitre : un progiciel sur lequel la compagnie n'a aucune influence touche
quatre contextes, dont trois changent leur modèle. Le conformisme se
propage : l'espace assuré n'a aucune relation avec la comptabilité, et
pourtant il change, parce qu'il suit les contrats, qui suivent la
comptabilité.

**La couche anticorruption arrête la propagation.** Quand les contrats
changent, les sinistres n'adaptent que leur traduction ; le dossier de
sinistre, le cœur du métier, ne bouge pas. Quand la gestion historique
change, seule la couche des contrats est touchée.

Deux décisions en découlent pour la compagnie :

| Décision | Effet attendu |
|---|---|
| Les **contrats** passent de conformistes à une couche anticorruption face à la comptabilité | le prochain plan de comptes s'arrête à la frontière des contrats ; l'espace assuré n'est plus touché |
| L'**indemnisation** reste conformiste, sous surveillance | le coût est accepté tant que les règles viennent de la réglementation |

> [!NOTE]
> La carte n'est qu'un modèle des relations. Elle ne remplace pas la
> conversation entre équipes : elle dit seulement à qui parler, et de quoi.
> Le chapitre III.4 relie ces relations aux équipes qui les portent.

## Ce qu'il faut retenir du chapitre

- **La carte des contextes dessine des rapports de force entre modèles** :
  l'amont impose son modèle, l'aval s'en accommode, quel que soit le sens
  des données.
- **L'aval a trois attitudes** : négocier (client-fournisseur), adopter
  (conformiste), ou traduire (couche anticorruption) ; sans influence, il
  ne lui reste que les deux dernières.
- **L'amont peut faciliter la vie de tous** avec un hôte ouvert et un
  langage publié, plutôt qu'une intégration sur mesure par client.
- **Le conformisme se propage, la couche anticorruption l'arrête** : un
  changement comptable touche quatre contextes, un changement de la gestion
  historique une seule traduction.
- **Une carte décrite dans le dépôt se vérifie** : un test refuse les
  relations incohérentes et garde la carte à jour.
