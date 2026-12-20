---
title: "IV.4.3 Publier sans perdre ni inventer"
weight: 3
---

# IV.4.3 Publier sans perdre ni inventer

## Deux écritures, une seule transaction possible

Enregistrer le contrat et publier son événement, c'est écrire à deux
endroits : la base PostgreSQL et le bus de messages. Aucune transaction ne
couvre les deux. Il faut donc choisir un ordre, et une panne peut toujours
survenir entre les deux écritures : arrêt du processus, coupure réseau,
redéploiement.

Le programme simule 1 000 enregistrements, avec une panne au pire moment
pour un sur cinquante, toujours les mêmes ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
1 000 enregistrements, une panne sur cinquante au pire moment :
                             enregistrés publiés  perdus fantômes doublons
  enregistrer puis publier          1000     980      20        0        0
  publier puis enregistrer           980    1000       0       20        0
  boîte d'envoi (outbox)            1000    1020       0        0       20
```

- **Enregistrer puis publier** perd des événements : le contrat a changé,
  personne ne le sait. Les sinistres gardent l'ancien plafond.
- **Publier puis enregistrer** invente des faits : les abonnés apprennent un
  changement que la base a annulé. C'est pire : ils agissent sur un fait
  faux.
- **La boîte d'envoi** (*transactional outbox*) écrit l'événement dans une
  table de la même base, dans la même transaction que le contrat. Les deux
  existent ensemble, ou aucun. Un **relais** lit ensuite la table, publie,
  et marque l'événement comme envoyé.

## Le prix de la boîte d'envoi : des doublons

Si le relais tombe entre la publication et la marque, il republie au tour
suivant. Rien n'est perdu ni inventé, mais certains événements arrivent
deux fois : la livraison est **au moins une fois** (*at-least-once*).
C'est le bon compromis, à une condition : **les abonnés sont idempotents**.
Ils reconnaissent un identifiant d'événement déjà traité (le champ `id` de
l'enveloppe) et l'ignorent.

| Ordre | Perte | Fait inventé | Doublon | Condition |
|---|---|---|---|---|
| Enregistrer puis publier | oui | non | non | — |
| Publier puis enregistrer | non | oui | non | — |
| Boîte d'envoi et relais | non | non | oui | abonnés idempotents |

> [!NOTE]
> La livraison « exactement une fois » n'existe pas entre deux systèmes
> indépendants ; ce qui existe, c'est « au moins une fois » plus un
> traitement idempotent. Le chapitre V.4 construit la boîte d'envoi sur
> PostgreSQL, le relais vers le journal Redpanda, et des abonnés idempotents.

## Ce que fera le dépôt

Le partage des rôles prolonge celui du chapitre IV.3 : l'agrégat consigne
ses événements ; le dépôt les retirera et les écrira, avec le contrat, dans
la même transaction ; le relais les publiera. Le domaine ne saura rien du
bus, et le relais rien des règles. Le dépôt de ce chapitre ne le fait pas
encore : c'est l'objet du chapitre V.4, avec la vraie base et le vrai bus,
là où cette page n'a montré qu'une simulation de l'ordre des étapes.

## Ce qu'il faut retenir du chapitre

- **Un événement du domaine est un fait au passé**, nommé dans le langage du
  métier (`PlafondModifie`, pas `ContratModifie`), qui ne change plus.
- **L'agrégat consigne, il ne publie pas** : un événement n'existe que si
  la commande a réussi, invariants compris.
- **Un événement voyage dans une enveloppe** : identifiant, type, date,
  version de schéma autour du fait.
- **L'événement riche garde le temps** : l'événement maigre force à
  rappeler l'émetteur, et rend l'état d'aujourd'hui au lieu de celui du
  fait, 2 000 plafonds faux sur 5 000 dans la simulation.
- **La boîte d'envoi ne perd ni n'invente**, au prix de doublons : les
  abonnés doivent être idempotents.
