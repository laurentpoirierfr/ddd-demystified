---
title: "V.9.3 Le devis sans compte"
weight: 3
---

# V.9.3 Le devis sans compte

## Cinq routes, deux publics

Le prospect qui compare trois assureurs n'a pas de compte, et n'en créera
pas pour connaître un prix. Le devis est donc **ouvert à l'anonyme** ;
les grilles, elles, sont une information commerciale, réservée aux
gestionnaires. L'adaptateur HTTP
([`devis.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/httpapi/devis.go))
enregistre ses routes à côté de celles des contrats, sous l'étiquette
`tarif` du contrat OpenAPI :

| Route | Opération | Qui |
|---|---|---|
| `POST /v1/devis` | `etablir-devis` | tout le monde, 201 |
| `GET /v1/devis/{id}` | `lire-devis` | qui connaît l'identifiant |
| `GET /v1/devis/{id}/explication` | `expliquer-devis` | qui connaît l'identifiant |
| `GET /v1/grilles` | `lister-grilles` | gestionnaires |
| `POST /v1/grilles/corrections` | `corriger-grille` | gestionnaires, 201 |

La correction est une commande, pas un `PUT` sur une grille : elle publie
la version suivante, comme l'a montré la page précédente. Le contrôle
d'accès est dans le cas d'usage (`acces.Gerer`), comme pour les contrats
au chapitre [VII.3](../../../securiser/autoriser/), et non dans l'adaptateur.

La démonstration, [`demo.sh`](demo.sh), joue le fil rouge par l'API, sur
l'adaptateur en mémoire, avec une horloge fixée :

```text
== le devis par l'API
  le 20/12/2026, sans compte :
    POST /v1/devis, appartement 92 m² en zone 3 → 201 — habitation 2027, version 1, prime 28681 centimes, 4 lignes, expire le 2027-01-19T10:00:00Z
    POST /v1/devis, secondaire inondable    → 409 Règle du contrat — risque non souscriptible : vol demandé sans serrure trois points ; résidence secondaire en zone inondable
                 type : urn:contrats:regle:non-souscriptible
    POST /v1/devis, zone 4                  → 422 Unprocessable Entity — demande invalide
                 body.risque.zone : zone inconnue de la grille habitation 2027, version 1
  le 05/01/2027, la correction de la grille 2027 :
    sans compte                → 403 Forbidden — réservé aux gestionnaires
    par un gestionnaire        → 201 — habitation 2027, version 2 publiée le 2027-01-05T14:00:00Z
  le 10/01/2027 :
    GET /v1/devis/{id}/explication → 200 — habitation 2027, version 1 : refaite 28681 centimes, à l'identique true ; aujourd'hui habitation 2027, version 2, 27917 centimes
    GET /v1/devis/{autre id}       → 404 Not Found — devis introuvable
    GET /v1/grilles, sans compte    → 403 Forbidden — réservé aux gestionnaires
    GET /v1/grilles, gestionnaire : habitation 2026, version 1, depuis le 2026-01-01, « grille de l'année »
    GET /v1/grilles, gestionnaire : habitation 2027, version 1, depuis le 2027-01-01, « grille de l'année »
    GET /v1/grilles, gestionnaire : habitation 2027, version 2, depuis le 2027-01-01, « zone 3 : 135 % et non 140 % »
--- PASS: TestLeDevisParLAPI
PASS
```

Les trois refus prennent trois formes : la règle du métier en 409 avec ses
raisons et son type `urn:contrats:regle:non-souscriptible`, la forme de la
demande en 422 avec le champ fautif (`body.risque.zone`), l'accès en 403.
Un devis inconnu est un 404 qui dit « devis introuvable », pas « contrat
introuvable » : chaque ressource a ses mots.

## Ce que le devis garde, et ce qu'il ne garde pas

Le corps de `POST /v1/devis` ne contient **rien qui désigne une
personne** : ni nom, ni adresse, ni courriel. La zone tarifaire suffit au
calcul, la commune n'est pas demandée. C'est l'exigence E5 du registre
(« ne garder que les données personnelles nécessaires ») appliquée dès le
modèle : la table `devis` ne peut pas fuiter ce qu'elle n'a jamais reçu.
Le jour où le prospect souscrit, le contrat reprendra le risque du devis et
y ajoutera l'assuré, sous les règles du chapitre [VII.5](../../../securiser/donnees/).

L'identifiant du devis est un UUID version 7 : ordonné dans le temps, il
garde 74 bits aléatoires, ce qui rend vaine l'idée de deviner celui d'un
autre. Ce n'est pas un secret pour autant ; c'est la raison pour laquelle
le devis ne contient rien qui vaille d'être volé.

## Le registre des menaces suit les routes

Le test du registre (chapitre [VII.1](../../../securiser/menaces/)) refuse une opération du contrat
OpenAPI qui n'a pas ses menaces. Les cinq nouvelles y entrent, avec leurs
acteurs :

| Opération | Menace | Exigence |
|---|---|---|
| `etablir-devis` | des devis en masse, sans compte, pour charger le service | E1 |
| `etablir-devis` | sonder les règles d'acceptation et la grille, devis après devis | E1 |
| `lire-devis`, `expliquer-devis` | lire le devis d'un autre en devinant son identifiant | E5 |
| `lister-grilles` | lire les grilles, une information commerciale | E1, E3 |
| `corriger-grille` | publier une grille corrigée en faveur d'un complice | E3, E4 |

La première menace est la plus réelle. Une route anonyme n'a pas de session
sur laquelle compter : la limite par session du chapitre
[VIII.9](../../../deployer/charge/) prend l'en-tête `Cookie` pour clé, et
le prospect n'en a pas. Il lui faut une limite par adresse, à l'entrée.
La deuxième ne se supprime pas : une grille qu'on applique à qui le
demande se laisse reconstituer par qui pose assez de questions. Le
plafond par adresse la rend lente ; c'est tout ce qu'on peut faire, et
c'est le prix d'un tarif public.

> [!NOTE]
> Ce chapitre s'arrête au service. Exposer le devis à l'anonyme dans le
> cluster (une route du BFF que le sidecar oauth2-proxy laisse passer
> sans session, une limite par adresse dans Traefik) et l'écran de devis
> de l'espace assuré restent à faire ; `TODO.md` les garde.

## Ce qu'il faut retenir du chapitre

- **Le tarif est un paquet du domaine à part** : un devis existe avant le
  contrat, et peut ne jamais en devenir un. Les règles du chapitre IV.5 y
  entrent telles quelles, et le même test redonne la même prime.
- **Une grille se choisit à deux dates** : la date d'effet du contrat
  choisit la grille, l'instant du calcul choisit sa version. C'est la
  question de l'historique des garanties (V.8), appliquée au tarif.
- **On ne corrige pas une grille, on publie la version suivante** : la base
  refuse l'`UPDATE` et le `DELETE`, et chaque version garde son motif et
  son instant. La table des grilles est l'historique du tarif.
- **Un devis garde sa grille et son calcul** : il se refait à l'identique,
  ligne à ligne, et dit ce que donnerait la grille d'aujourd'hui. Ce que la
  compagnie fait de l'écart est une décision du métier, pas du code.
- **Un devis anonyme ne contient rien qui désigne une personne** : c'est la
  meilleure protection de ses données, et ses menaces (charge, sondage du
  tarif) se traitent à l'entrée, par adresse.
