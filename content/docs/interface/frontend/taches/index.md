---
title: "VI.2.1 Des écrans pour des tâches"
weight: 1
---

# VI.2.1 Des écrans pour des tâches

## Le piège du formulaire par table

Une application de gestion naît souvent d'un modèle de données : une page
« Contrat » avec ses champs modifiables, une page « Sinistre » avec les
siens, des boutons Créer, Modifier, Supprimer. L'écran devient un éditeur de
tables, et il hérite d'un problème qu'il ne peut pas résoudre seul : sur
chaque champ, il faut savoir qui a le droit de le changer, quand, et
pourquoi. L'assuré peut-il modifier l'état de son sinistre ? Son indemnité ?
Le plafond de sa garantie ? La réponse est dans le domaine, pas dans la
table.

Le DDD prend le problème par l'autre bout. Les contextes de la partie V
n'exposent pas des tables, mais des **commandes** (chapitre V.3) : déclarer,
expertiser, rectifier ses coordonnées, résilier. Chacune appartient à un
acteur. L'écran de l'assuré se construit alors à partir de ses **tâches** à
lui, et de rien d'autre.

## Trois tâches, trois composants

Mme Martin a trois choses à faire dans son espace : **consulter** ce que
couvre son contrat, **suivre** ses sinistres, en **déclarer** un. Chaque
tâche est un composant, rangé avec les autres dans `src/espace/` :

```text
src/espace/
  EspacePage.tsx   l'écran : une requête au BFF, trois tâches
  Garanties.tsx    consulter : ce que le contrat couvre, franchise et plafond
  Sinistres.tsx    suivre : où en est chaque dossier
  suivi.ts         suivre : recharger tant qu'un dossier avance (page suivante)
  Declarer.tsx     déclarer : la seule commande de l'assuré
```

![Des tâches de l'assuré aux opérations des services : consulter, suivre et déclarer mènent aux composants Garanties, Sinistres et Declarer, puis à deux API du BFF (GET /api/espace/H-1042 et POST …/sinistres), qui atteignent trois opérations (lire-contrat, lister-sinistres, declarer-sinistre) sur les dix-sept qu'offrent Contrats et Sinistres ; les quatorze autres sont grisées.](taches.svg)

La démonstration ouvre l'espace dans Chromium, piloté par Puppeteer, sur le
système complet (chapitres V.4 à VI.1), et déclare un vol
([`demo.sh`](demo.sh), [`taches.js`](taches.js),
[`resultats.txt`](resultats.txt)). Voici toutes les requêtes du navigateur :

```text
== Les requêtes du navigateur : ouvrir son espace, déclarer un vol
  GET  /contrats/H-1042                  200
  GET  /assets/index-….js                200
  GET  /assets/index-….css               200
  GET  /favicon.svg                      200
  GET  /api/espace/H-1042                200
  POST /api/espace/H-1042/sinistres      201
  GET  /api/espace/H-1042                200
```

Une requête pour l'écran, une pour la commande, une pour revoir l'écran.
Derrière le BFF, trois opérations seulement :

```text
== Ce que Contrats et Sinistres ont reçu pendant ce parcours
  contrats-api  2 GET /v1/contrats/H-1042
  sinistres-api  2 GET /v1/sinistres
  sinistres-api  1 POST /v1/sinistres
```

sur les dix-sept que leurs API publient :

```text
  contrats    8 opérations : lister-contrats souscrire lire-contrat changer-de-bien ajouter-garantie retirer-garantie modifier-plafond resilier
  sinistres   9 opérations : lire-couverture verifier-couverture lister-sinistres declarer-sinistre lire-sinistre rectifier-coordonnees expertiser-sinistre lire-tableau lire-delais-expertise
```

Les quatorze autres sont les gestes d'autres acteurs (souscrire, résilier,
expertiser, relever un plafond), ou des lectures que le BFF fait à la place
de l'écran. Il n'y a donc pas de bouton à cacher selon l'utilisateur : ces
gestes ne sont pas dans cette application.

## Ce que l'écran ne décide pas

La première version du formulaire ne proposait que les natures que le
contrat couvre : incendie, dégât des eaux, catastrophe naturelle. Cela
paraît prévenant : pourquoi laisser déclarer un vol qui sera refusé ? C'est
pourtant une règle de Sinistres (un sinistre est couvert si sa nature l'est,
à sa date) recopiée dans l'écran, et elle y est déjà fausse : la couverture
dépend de la date du sinistre, que l'écran ne regarde pas. Et l'assuré
victime d'un vol veut une réponse, pas un menu où le vol n'existe pas.

Le formulaire propose donc ce que Sinistres accepte de **déclarer**,
l'énumération de son API, et laisse Sinistres **décider** :

```text
== Ce que l'écran affiche ensuite : le message, puis la liste des sinistres
  Sinistre S-000001 déclaré.
  Dossier | Nature | Survenu le | Où en est-il ? | Indemnité
  S-000001 | Vol | 2026-04-02 | refusé — contrat H-1042, vol : garantie non souscrite | 0,00 €
```

![L'espace assuré après la déclaration d'un vol : les trois garanties du contrat H-1042, le sinistre S-000001 refusé avec son motif « contrat H-1042, vol : garantie non souscrite », et le formulaire avec le message « Sinistre S-000001 déclaré. ».](ecran.png)

Le dossier existe, refusé, avec un motif que l'assuré peut lire et contester.
C'est le langage du métier qui arrive jusqu'à l'écran, sans traduction en
règle locale. À ce stade, la liste des natures est recopiée dans `api.ts` ; le
[chapitre VI.3](../../langage/publie/) la tire du langage publié par Sinistres.

## Ce que pèse l'application

```text
== L'application, par tâche (lignes, tests exclus)
  espace/EspacePage.tsx      37
  espace/Garanties.tsx       22
  espace/Sinistres.tsx       47
  espace/suivi.ts            44
  espace/Declarer.tsx       126
  api.ts                    103
  le reste (routes, pages)  125
  JavaScript livré au navigateur : 222 Kio, 69 Kio compressé
```

La plus grosse tâche est la déclaration, la seule qui écrive : c'est elle
qui doit gérer l'envoi, les refus du métier, et le réseau qui flanche
(page VI.2.3). Les lectures sont courtes, parce que le BFF leur a préparé
exactement ce qu'elles affichent.

> [!NOTE]
> Rectifier ses coordonnées après un virement rejeté est aussi une tâche de
> l'assuré : Sinistres l'offre (`rectifier-coordonnees`), et un dossier
> peut l'attendre (« coordonnées à rectifier »). Elle viendra avec
> l'authentification, en partie VII : il faut savoir qui rectifie avant de
> laisser changer l'IBAN où part l'argent.
