---
title: "III.4.3 Un contexte, une équipe"
weight: 3
---

# III.4.3 Un contexte, une équipe

## La règle

**Un contexte délimité appartient à une seule équipe.** Une équipe peut en
porter plusieurs ; un contexte ne se partage pas. Deux équipes sur un même
modèle le feraient évoluer à deux rythmes, avec deux compréhensions du
langage : la loi de Conway le couperait en deux, sans que personne ne l'ait
décidé.

L'autre limite est la **charge cognitive** : ce qu'une équipe peut tenir en
tête. Une équipe qui porte trop de contextes, ou un contexte cœur trop
large, n'en connaît plus aucun en profondeur. Team Topologies en fait le
critère principal pour dimensionner le périmètre d'une équipe.

## Un premier jet refusé

Le premier jet de l'organisation par contexte avait deux défauts : les
sinistres étaient coupés entre une équipe des déclarations et une équipe de
l'expertise, et une équipe « back-office » ramassait tout le reste
([`premier-jet.yaml`](premier-jet.yaml), [`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . equipes relations premier-jet.yaml "premier jet" carte.yaml
  attention Back-office porte 3 contextes : charge cognitive à surveiller
  ÉCHEC   Sinistres est partagé par Déclarations et Expertise
…
(code de sortie : 1)
```

Le partage se voit tout de suite sur un changement : le délai de 2 jours
pour le vol, qui ne touche qu'une règle du dossier, demande les deux
équipes ([`resultats.txt`](resultats.txt)) :

```text
Organisation premier jet :
  Délai de 2 jours pour le vol       Déclarations, Expertise
```

Le chapitre II.3 avait pourtant établi que la déclaration et l'expertise
vivent dans le même agrégat, le dossier de sinistre, gardien des mêmes
invariants. Les couper entre deux équipes, c'est couper l'agrégat.

## L'organisation retenue

| Équipe | Type | Contextes | Interactions principales |
|---|---|---|---|
| Souscription | alignée | Souscription | négocie avec Contrats |
| Contrats | alignée | Contrats, et la couche anticorruption vers la gestion historique | offre un service à Sinistres et à l'Espace assuré |
| Sinistres | alignée | Sinistres | collabore avec Indemnisation |
| Indemnisation | alignée | Indemnisation | collabore avec Sinistres |
| Espace assuré | alignée | Espace assuré : le BFF et l'application React | consomme les services |
| Plateforme | plateforme | Identité, puis le cluster et l'observabilité | offre un service à tous |

Si les sinistres et l'indemnisation restent en collaboration permanente
pendant des mois, la compagnie a deux options : les fusionner en une équipe
qui porte deux contextes, ou revoir la frontière entre eux. Le chapitre ne
tranche pas : c'est la mesure des prochains changements qui le dira.

## Ce qu'il faut retenir du chapitre

- **La structure du logiciel copie celle de l'organisation** : des équipes
  par couche produisent des couches et une base partagée, des équipes par
  contexte produisent des contextes.
- **Le bon découpage rend locaux les changements fréquents** : par contexte,
  quatre changements sur six restent dans une équipe, contre un sur six par
  couche ; le changement transverse, plus rare, coûte une équipe de plus.
- **Un contexte appartient à une seule équipe** ; une équipe peut en porter
  plusieurs, dans la limite de sa charge cognitive.
- **Team Topologies donne le vocabulaire des équipes** : alignées sur un
  flux, plateforme, facilitatrices, sous-système complexe ; collaboration,
  service et facilitation.
- **La carte des contextes se traduit en relations entre équipes** : le
  partenariat devient une collaboration, l'hôte ouvert un service.
