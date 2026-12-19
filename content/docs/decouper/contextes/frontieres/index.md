---
title: "III.2.3 Trouver les frontières"
weight: 3
---

# III.2.3 Trouver les frontières

## Les indices d'une frontière

Une frontière de contexte ne se décrète pas ; elle se repère. Les ateliers
de la partie II en ont laissé plusieurs indices :

| Indice | Où il est apparu | Ce qu'il suggère |
|---|---|---|
| **Le langage change** : un mot change de sens | « contrat » en souscription et en gestion ([II.5](../../../explorer/langage/sens/)) | deux contextes |
| **Un événement pivot** | « Contrat souscrit », « Sinistre déclaré » ([II.1](../../../explorer/vue-ensemble/lecture/)) | la fin d'un contexte, le début d'un autre |
| **Les experts changent** | actuaires, souscripteurs, gestionnaires de sinistres, comptables | un contexte par métier |
| **Le rythme change** | un devis vit quelques jours, un contrat des années, un dossier quelques semaines | des cycles de vie différents |
| **Les invariants ne se croisent pas** | dossier et décompte ([II.3](../../../explorer/conception/frontieres/)) | deux agrégats, souvent deux contextes |
| **Les données se recouvrent peu** | le contrat unique ([page III.2.1](../unique/)) | des modèles qui ne partagent qu'un identifiant |

Aucun indice ne suffit seul ; plusieurs indices qui concordent dessinent une
frontière probable.

## Mesurer le recouvrement

Le dernier indice se mesure. Pour chaque paire de métiers, le programme
calcule la part de champs communs : les champs utilisés par les deux,
divisés par les champs utilisés par l'un ou l'autre (l'indice de Jaccard).
Un indice proche de 1 signifie que les deux métiers regardent la même chose ;
proche de 0, qu'ils ne partagent presque rien ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Part des champs communs entre deux métiers (Jaccard : communs / réunis)
  souscription  gestion        4/18 = 0.22
      Numero, Assure, Adresse, Garanties
  souscription  sinistres      4/14 = 0.29
      Numero, Assure, Bien, Garanties
  souscription  comptabilite   2/14 = 0.14
      Numero, Intermediaire
  gestion       sinistres      5/15 = 0.33
      Numero, Assure, Garanties, DateEffet, DateResiliation
  gestion       comptabilite   2/16 = 0.12
      Numero, PrimeAnnuelle
  sinistres     comptabilite   1/13 = 0.08
      Numero
```

Toutes les paires restent sous un tiers. La plus forte, gestion et
sinistres, partage les dates et les garanties : exactement ce que le
dossier de sinistre copie du contrat à la déclaration. La plus faible,
sinistres et comptabilité, ne partage que le numéro.

> [!WARNING]
> Cette mesure dit seulement que des métiers utilisent peu les mêmes
> données ; elle ne dessine pas les frontières à elle seule. Deux métiers
> peuvent partager beaucoup de données et rester deux contextes, si leurs
> règles diffèrent. C'est un indice de plus, à confronter aux autres.

## Les contextes retenus

En croisant les indices, la compagnie retient les contextes suivants :

| Contexte | Sous-domaines servis | Modèle principal | Type |
|---|---|---|---|
| Souscription | tarification, souscription | devis, risque, contrat signé | cœur |
| Contrats | gestion des contrats, encaissement des primes | contrat en vigueur, avenant, échéance | support |
| Sinistres | gestion des sinistres | dossier de sinistre, expertise, prise en charge | cœur |
| Indemnisation | indemnisation, recours | décompte, règlement, recours | cœur |
| Espace assuré | aucun : c'est une interface | ce que l'assuré voit de ses contrats et dossiers | — |
| Identité | identité et accès | Keycloak | générique |

Deux décisions méritent d'être notées. Les **recours**, laissés en suspens
au [chapitre II.1](../../../explorer/vue-ensemble/lecture/), rejoignent
l'indemnisation : mêmes gestionnaires, même argent, et un sous-domaine de
support trop petit pour un contexte à lui seul. L'**encaissement des
primes** rejoint les contrats, pour la même raison. L'hypothèse du
[chapitre I.3](../../../comprendre/demarche/application/) tient donc, avec
ces deux précisions.

L'espace assuré n'est pas un contexte du domaine : il n'a pas de règles
propres, il montre celles des autres. Il sera le BFF de la
[partie VI](../../../interface/).

## Ce qu'il faut retenir du chapitre

- **Un contexte délimité est la frontière d'un modèle et de son langage** : à
  l'intérieur, chaque mot a un seul sens et chaque règle s'applique sans
  exception.
- **Le modèle unique ne sert bien personne** : le contrat à vingt-trois
  champs n'en a qu'un seul utilisé par tous les métiers, le numéro.
- **Chaque contexte a son propre modèle**, petit et précis, et les contextes
  ne partagent qu'un identifiant ; le reste circule par événements, API ou
  copies datées.
- **Les frontières se repèrent par des indices qui concordent** : le langage,
  les événements pivots, les experts, les rythmes, les invariants, le
  recouvrement des données.
- **Un contexte n'est pas forcément un service** : des paquets Go bien séparés
  dans un seul binaire respectent la même frontière.
