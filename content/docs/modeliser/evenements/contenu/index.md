---
title: "IV.4.2 Ce que porte un événement"
weight: 2
---

# IV.4.2 Ce que porte un événement

## L'enveloppe et le contenu

Un événement qui quitte son contexte voyage dans une **enveloppe** : ce qui
sert au transport (un identifiant pour dédoublonner, le type pour router,
la date, la version du schéma) entoure ce que dit l'événement
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Un événement riche, dans son enveloppe :
{
  "id": "0193f2a4-7c1e-7b55-9a40-2f1d5e8c6b01",
  "type": "PlafondModifie",
  "version_schema": 1,
  "survenu_le": "2026-03-12T10:42:00Z",
  "contrat": "H-1042",
  "donnees": {
    "contrat": "H-1042",
    "nature": "incendie",
    "ancien": 14000000,
    "nouveau": 20000000
  }
}
```

| Champ | À quoi il sert |
|---|---|
| `id` | dédoublonner : un abonné qui reçoit deux fois le même identifiant ne traite qu'une fois |
| `type` | router vers le bon traitement |
| `version_schema` | faire évoluer le format sans casser les abonnés : c'est le **langage publié** du chapitre III.3 |
| `survenu_le` | dater le fait : quand il a eu lieu, pas quand il a été reçu |
| `donnees` | le fait lui-même, avec les montants en centimes, entiers et sans ambiguïté |

## Maigre ou riche

Un événement **maigre** dit seulement « le contrat H-1042 a changé » ;
l'abonné rappelle l'API pour savoir quoi. Un événement **riche** porte ce
qui a changé. Le programme fait suivre le plafond incendie de 1 000 contrats
par le contexte Sinistres, qui traite ses événements avec retard, comme
tout abonné après une coupure ([`resultats.txt`](resultats.txt)) :

```text
1 000 contrats, 5 événements chacun, traités avec retard par Sinistres :
                                        maigres     riches
  octets transportés                     220000    1258000
  appels à l'API Contrats                  5000          0
  plafonds faux dans la copie datée        2000          0
```

L'événement maigre est plus léger, mais il coûte un appel par événement, et
surtout il **perd le temps** : rappelée après coup, l'API rend l'état
d'aujourd'hui. Les deux premiers événements de chaque contrat (souscription,
ajout du vol) voient alors le plafond final au lieu du plafond du moment :
2 000 erreurs dans une copie qui devait justement être datée.

| | Événement maigre | Événement riche |
|---|---|---|
| Taille | petite | plus grande : 5,7 fois ici |
| Couplage | l'abonné dépend de l'API de l'émetteur | l'abonné dépend du schéma de l'événement |
| Temps | l'état au moment de l'appel | l'état au moment du fait |
| Disponibilité | l'émetteur doit répondre | l'abonné se suffit à lui-même |

> [!TIP]
> Un événement riche ne porte pas tout l'agrégat : il porte **le fait**,
> avec l'avant et l'après quand l'abonné en a besoin (`ancien`, `nouveau`).
> Publier l'état complet à chaque changement ressemble à un événement, mais
> c'est une réplication de table, qui fige le modèle interne.

Suite : [Publier sans perdre ni inventer](../publication/).
