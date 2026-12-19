---
title: "III.4.2 Team Topologies"
weight: 2
---

# III.4.2 Team Topologies

## Quatre types d'équipes

Matthew Skelton et Manuel Pais, dans *Team Topologies* (2019), proposent un
vocabulaire pour organiser les équipes autour du flux de changement. Il
s'accorde bien avec le DDD :

| Type d'équipe | Ce qu'elle fait | À la compagnie |
|---|---|---|
| **Alignée sur un flux** (*stream-aligned*) | livre de bout en bout la valeur d'un domaine métier | une équipe par contexte : souscription, contrats, sinistres, indemnisation, espace assuré |
| **Plateforme** | offre des services internes qui allègent les équipes alignées | identité (Keycloak), cluster Kubernetes, observabilité |
| **Facilitatrice** (*enabling*) | aide temporairement les autres équipes à acquérir une compétence | une équipe qui accompagne les ateliers d'Event Storming |
| **Sous-système complexe** (*complicated-subsystem*) | porte une partie qui demande une expertise rare | le moteur de tarification, s'il devient affaire d'actuaires |

La plupart des équipes doivent être alignées sur un flux ; les trois autres
types existent pour les décharger.

## Trois modes d'interaction

| Mode | Ce que c'est | Durée |
|---|---|---|
| **Collaboration** | deux équipes travaillent ensemble, de près | temporaire, ou réservée aux partenaires |
| **Service** (*X-as-a-Service*) | une équipe consomme ce qu'une autre offre, sans coordination | durable |
| **Facilitation** | une équipe en aide une autre à progresser | temporaire |

## De la carte des contextes aux équipes

Les motifs du chapitre III.3 se traduisent presque directement en modes
d'interaction : le partenariat devient une collaboration, l'hôte ouvert un
service, le client-fournisseur une négociation de priorités. Le programme
place chaque contexte de la carte dans son équipe, et en déduit les
relations entre équipes ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go run . equipes relations equipes.yaml "par contexte" carte.yaml
  ok      un contexte, une équipe
Relations entre équipes, d'après la carte :
  Souscription           → Contrats       client-fournisseur : négociation
  (Gestion historique)   → Contrats       aucune influence : anticorruption
  Contrats               → Sinistres      service (X-as-a-Service)
  Sinistres              → Indemnisation  collaboration
  (Comptabilité)         → Indemnisation  aucune influence : conformiste
  (Comptabilité)         → Contrats       aucune influence : conformiste
  Contrats               → Espace assuré  service (X-as-a-Service)
  Sinistres              → Espace assuré  service (X-as-a-Service)
  Plateforme             → Espace assuré  service (X-as-a-Service) : plateforme
```

Les contextes entre parenthèses n'ont pas d'équipe dans la compagnie : un
progiciel et l'ancien système. Ce qui se lit :

- **une seule collaboration** durable, entre sinistres et indemnisation :
  c'est le partenariat ; deux équipes qui livrent ensemble, et qui devront
  le rester ou fusionner ;
- **les services dominent** : les contrats, les sinistres et la plateforme
  offrent des API que les autres consomment sans réunion ;
- **une négociation** : la souscription et les contrats planifient ensemble
  l'évolution de l'événement « contrat souscrit ».

> [!NOTE]
> L'identité est un contexte générique, mais Keycloak a quand même besoin
> d'une équipe qui l'exploite : c'est l'équipe plateforme. Le contexte reste
> générique pour le métier ; il ne l'est pas pour l'exploitation.

Suite : [Un contexte, une équipe](../proprietaire/).
