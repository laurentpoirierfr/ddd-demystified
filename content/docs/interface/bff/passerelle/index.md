---
title: "VI.1.1 Une passerelle par interface"
weight: 1
---

# VI.1.1 Une passerelle par interface

## Pourquoi pas le navigateur en direct ?

Contrats et Sinistres ont chacun une API HTTP (chapitre V.3). L'application
React de l'espace assuré pourrait les appeler directement. Trois raisons s'y
opposent :

- **le navigateur verrait tout** : les adresses des services, toutes leurs
  opérations, et tous les champs de leurs réponses, y compris ceux qui ne
  regardent pas l'assuré ;
- **les services seraient exposés** : chacun devrait gérer le CORS, les
  sessions du navigateur, et se défendre seul ;
- **l'écran ferait le travail d'assemblage** : deux appels, deux formats
  d'erreur, et la logique pour les combiner, en JavaScript.

On place donc une passerelle devant les services. La question est : une
passerelle pour qui ?

## Une par interface

Une **passerelle d'API** (*API gateway*) unique, partagée par toutes les
interfaces, finit par tout relayer : il lui faut ce que demande l'espace
assuré, mais aussi le poste du gestionnaire, l'outil de l'expert et le
back-office commercial. Le **BFF** (*Backend For Frontend*), décrit par Sam
Newman, prend le parti inverse : **une passerelle par interface**, écrite
par l'équipe de cette interface, avec exactement ce dont elle a besoin.

Le BFF de l'espace assuré (`exemples/espace-assure`) part du squelette
`go-bff-skeleton`. C'est un binaire Go qui fait trois choses, selon le
chemin demandé :

- **il sert l'application** : la page et ses fichiers, embarqués dans le
  binaire par `go:embed` ;
- **il relaie** (*proxy*) les routes déclarées dans sa table de routage,
  vers le service correspondant ;
- **il compose** : quelques API qui lui sont propres, et qui appellent
  plusieurs services pour un écran (page suivante).

Le navigateur ne connaît qu'une adresse, celle du BFF :

![Le routage des appels HTTP : à gauche, six requêtes du navigateur ; au centre, ce qu'en fait le BFF (servir l'application, relayer une route déclarée, refuser une méthode non déclarée en 405, refuser une route sans méthode en 404, composer deux appels en parallèle, relayer la seule déclaration) ; à droite, les appels qui atteignent Contrats et Sinistres, aucun pour les requêtes refusées.](routage.svg)

## Le proxy trop large

Le squelette relaie tout ce qui commence par un préfixe : `/api/contrats/…`
vers `/v1/contrats/…`. C'est commode, et c'est trop. La démonstration lance
deux BFF devant le même système (celui des chapitres V.4 à V.6). Le premier
relaie tout `/api/contrats` et tout `/api/sinistres`. Le navigateur de
l'assuré y tente six gestes ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== BFF naïf : tout ce qui commence par /api/contrats ou /api/sinistres est relayé
  lire son contrat                           GET    /api/contrats/H-1042                                   200  en-cours
  lire son sinistre                          GET    /api/sinistres/S-000001                                200  en_expertise 0
  chiffrer soi-même ses dommages (l'expert)  POST   /api/sinistres/S-000001/expertise                      200  reglement_demande 200000
  lire les contrats des autres               GET    /api/contrats                                          200  H-1042 Claire Martin, H-2077 Paul Durand
  relever son plafond (le gestionnaire)      PUT    /api/contrats/H-1042/garanties/degat-des-eaux/plafond  200  en-cours
  résilier (le service commercial)           POST   /api/contrats/H-1042/resiliation                       200  resilie
```

Tout passe. L'assuré a chiffré lui-même ses dommages à 9 000 €. Sinistres a
appliqué ses règles, le plafond de 2 000 € de la garantie dégât des eaux,
puis la saga du chapitre V.5 a fait son travail : elle a demandé le
règlement.

```text
{"etat":"reglement_demande","indemnite_centimes":200000,"dernier":"règlement S-000001/R1 demandé : 2 000,00 € sur FR76 **** **** 0189"}
```

Il n'y a pas de faille dans les services : l'expertise est le geste de
l'expert, et Sinistres l'offre à juste titre. La faille est dans la
passerelle, qui expose à une interface des gestes qui ne sont pas les siens.

## Les routes déclarées avec leurs méthodes

Le BFF de l'espace assuré déclare ses routes avec leurs **méthodes** :

```yaml
routes:
  contrats:
    prefix: /api/contrats
    target: http://localhost:18141/v1/contrats
    timeout: 2s
    methods: [GET]
  sinistres:
    prefix: /api/sinistres
    target: http://localhost:18142/v1/sinistres
    timeout: 2s
```

La route `contrats` ne relaie que `GET` : l'assuré lit son contrat, il ne le
modifie pas depuis son espace. La route `sinistres` n'a **aucune méthode** :
elle n'est pas relayée du tout. Son backend ne sert qu'aux API de
composition, qui ne laissent passer que la déclaration. La méthode ne
suffirait pas ici : déclarer (`POST /v1/sinistres`) et chiffrer
(`POST /v1/sinistres/{numero}/expertise`) sont deux `POST` sous le même
préfixe.

C'est un ajout au squelette, d'une vingtaine de lignes : la configuration
accepte `methods` (ou `ROUTES_CONTRATS_METHODS=GET` dans l'environnement),
et le proxy répond 405 avec l'en-tête `Allow` pour une autre méthode. Une
route sans méthode ne relaie rien. **Rien n'est relayé sans être déclaré**,
jusqu'à la méthode.

Les mêmes gestes, devant ce BFF :

```text
== BFF de l'espace assuré : contrats en lecture seule, sinistres par l'espace seulement
  lire son contrat                           GET    /api/contrats/H-1042                                   200  en-cours
  lire son sinistre                          GET    /api/sinistres/S-000001                                404  no route for this path
  chiffrer soi-même ses dommages (l'expert)  POST   /api/sinistres/S-000001/expertise                      404  no route for this path
  lire les contrats des autres               GET    /api/contrats                                          200  H-1042 Claire Martin, H-2077 Paul Durand
  relever son plafond (le gestionnaire)      PUT    /api/contrats/H-1042/garanties/degat-des-eaux/plafond  405  method not allowed on this route
  résilier (le service commercial)           POST   /api/contrats/H-1042/resiliation                       405  method not allowed on this route
  déclarer un sinistre                       POST   /api/espace/H-1042/sinistres                           201  en_expertise 0
```

Les refus ne coûtent rien aux services : ils n'en voient même pas passer la
trace.

```text
== Requêtes que Contrats et Sinistres ont reçues du BFF de l'espace assuré
  contrats-api    1 GET /v1/contrats 200; 1 GET /v1/contrats/H-1042 200
  sinistres-api   1 POST /v1/sinistres 201
```

## Ce que le BFF ne règle pas encore

Une ligne reste en `200` : **lire les contrats des autres**. La route
`GET /api/contrats` est un geste de lecture, permis par la table de
routage. Elle rend pourtant le contrat de M. Durand à Mme Martin. Le BFF
dit quels gestes une interface peut faire. Il ne sait pas encore **qui**
les fait, ni **sur quoi** cette personne a des droits. C'est le rôle de
l'authentification et de l'autorisation, en partie VII : l'assuré ne voit
que ses dossiers, et chaque service revérifie, même derrière le BFF.

> [!WARNING]
> Une table de routage restreinte n'est pas une autorisation. Elle réduit ce
> que l'interface peut demander, ce qui est déjà beaucoup. Mais un service
> joignable autrement que par le BFF doit se protéger seul : la partie VII
> le place derrière un *side car* qui vérifie l'identité de l'appelant.
