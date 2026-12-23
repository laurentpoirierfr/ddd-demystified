---
title: "VIII.7.3 Migrer sans interruption"
weight: 3
---

# VIII.7.3 Migrer sans interruption

## La migration passe avant le premier pod

Dans le cluster, chaque pod de Contrats commence par un conteneur
d'initialisation, `migrer`, qui applique les migrations avant que l'API
démarre (chapitre VIII.3). Pendant un déploiement progressif, le premier
pod de la 1.1.0 migre donc la base **pendant que les pods de la 1.0.0
servent encore**. La migration doit convenir aux deux versions à la fois.

Celle de la vétusté ne fait qu'ajouter :

```sql
ALTER TABLE garanties
    ADD COLUMN vetuste_pourcent integer NOT NULL DEFAULT 0
        CHECK (vetuste_pourcent BETWEEN 0 AND 80);
```

L'ancien code ne la voit pas. En écriture, il n'envoie pas la colonne, qui
prend sa valeur par défaut. En lecture, sqlc a écrit les colonnes en
toutes lettres à la génération : le `SELECT *` de la requête source est
devenu `SELECT numero, rang, nature, …, plafond FROM garanties`, et une
colonne de plus ne change pas ce qu'il lit. Depuis PostgreSQL 11, une
valeur par défaut constante ne réécrit pas la table : l'ajout est immédiat,
même sur une grosse table.

La démonstration, [`demo.sh`](demo.sh), déploie la 1.1.0 sous charge :
quatre boucles d'appels à l'API, par Traefik, du début à la fin du
déploiement.

```text
== Déployer la 1.1.0 sous charge
  avant                              : Contrats 1.0.0, schéma 3
  200                                : 6782
  après                              : Contrats 1.1.0, schéma 4, en 18 s
```

Pas une erreur. Mais ce résultat doit beaucoup à un réglage ajouté
pendant ce chapitre.

## La pause avant l'arrêt

Le premier essai donnait des 502 à chaque déploiement, migration ou non.
Quand Kubernetes arrête un pod, deux choses partent en même temps : le
retrait du pod des points d'accès (EndpointSlice, que Traefik surveille),
et le signal SIGTERM au pod. L'API reçoit le signal, ferme son port, et
Traefik, pas encore prévenu, lui envoie encore des appels. Une **pause
avant l'arrêt** laisse le retrait se propager d'abord :

```yaml
lifecycle:
  preStop:
    sleep: {seconds: 5}
```

L'image distroless n'a pas de commande `sleep` : l'action `sleep` est
exécutée par le kubelet lui-même. La démonstration redémarre les pods
avec la pause, puis sans :

```text
== L'arrêt d'un pod, avec une pause puis sans
  avec une pause de 5 s : redémarrer les pods
  200                                : 6773
  sans pause : redémarrer les pods
  000                                : 8
  200                                : 2384
  502                                : 24
  remettre la pause : les pods sans pause s'arrêtent
  000                                : 8
  200                                : 2130
  502                                : 20
```

Les deux sortes d'échecs ont deux causes. Les 502 sont des appels arrivés
après la fermeture du port. Les 000 sont des appels restés sans réponse
cinq secondes : un pod arrêté sans pause disparaît sans fermer ses
connexions, et Traefik en réutilise pour les appels suivants, qui
attendent dans le vide. Avec la pause, l'API ferme proprement ses
connexions avant de partir. Remettre la pause coûte encore des erreurs :
ce sont des pods sans pause qui s'arrêtent.

Il a fallu le comprendre pour mesurer juste : un premier essai comptait,
dans la mesure « avec pause », les connexions mortes laissées par les pods
du changement précédent. Chaque mesure attend maintenant que les pods
remplacés aient fini de s'arrêter (`rollout status` rend la main dès que
les nouveaux sont prêts, pas quand les anciens sont partis).

Les manifestes de l'API Contrats, de l'API Sinistres, du BFF et du menu
portent maintenant cette pause.

## Revenir en arrière

Un déploiement qui tourne mal se défait : `kubectl rollout undo`, ou la
version précédente redéployée. Mais la base, elle, ne revient pas :

```text
== Revenir à la 1.0.0
  200                                : 23437
  pod de la 1.0.0                    : Error
    migrations: no migration found for version 4: read down for version 4 migrations: file does not exist
  pods de la 1.1.0, prêts            : 2
  après rollout undo                 : Contrats 1.1.0, schéma 4
```

Le pod de la 1.0.0 ne démarre pas : golang-migrate trouve une base en
version 4, et la 1.0.0 ne connaît pas cette version. Il refuse plutôt que
de deviner, et c'est le bon réflexe. Le déploiement progressif a protégé
le service : tant que le nouveau pod n'est pas prêt, les anciens restent,
et aucun appel n'a échoué.

Revenir en arrière demande donc une décision. Soit on joue la migration
inverse (`000004_vetuste.down.sql` existe), et on perd les vétustés déjà
saisies. Soit on corrige en avant : une 1.1.1. Une migration qui
n'ajoute que des colonnes laisse une troisième voie, qui évite de toucher
à la base : une version de l'ancien code qui accepte un schéma plus
récent.

## Une migration qui retire

Supposons maintenant qu'on veuille renommer `plafond` en
`plafond_par_sinistre`, maintenant que la vétusté rend le mot ambigu. La
démonstration joue ce renommage à la main, cinq secondes, pendant que la
version courante tourne : c'est ce que vit l'ancienne version quand une
migration destructive passe avant elle.

```text
== Une migration qui renomme une colonne, sous charge
  200                                : 1480
  500                                : 1864
    lister les garanties : ERROR: column "plafond" does not exist (SQLSTATE 42703)
```

Plus d'un appel sur deux en erreur. Un renommage, une suppression, un type
qui change : tout ce qui retire casse la version qui tourne encore. La
réponse est de découper en plusieurs versions, chacune compatible avec la
précédente (*expand and contract*) :

| Version | Le schéma | Le code |
|---|---|---|
| N+1 | ajoute `plafond_par_sinistre` | écrit les deux colonnes, lit l'ancienne |
| — | recopie les valeurs existantes | — |
| N+2 | — | lit la nouvelle colonne |
| N+3 | retire `plafond` | n'en parle plus |

Trois déploiements pour un renommage. C'est le prix d'un système qui ne
s'arrête pas.

## L'ancien pod qui réécrit

Le dernier piège ne fait aucune erreur. Au milieu d'un déploiement, un pod
de la 1.1.0 et un pod de la 1.0.0 servent ensemble. La démonstration
souscrit un contrat avec vétusté par le premier, puis modifie un plafond
par le second :

```text
== Un pod de la 1.0.0, au milieu du déploiement
  souscrire H-21046148, en 1.1.0     : 201, vétusté 30 %
  Sinistres connaît le contrat       : oui
  plafond incendie, en 1.0.0         : 200
  vétusté, dans Contrats             : 0 %
  vétusté, dans Sinistres            : 30 %
```

La 1.0.0 enregistre l'agrégat entier : elle supprime les garanties du
contrat et les réécrit, sans la colonne qu'elle ne connaît pas. La
vétusté retombe à zéro dans Contrats, sans erreur. Sinistres, qui n'a reçu
qu'un changement de plafond, garde 30 % : les deux contextes ne disent
plus la même chose du même contrat. Les documents jsonb de Sinistres ont
le même défaut en puissance : un pod ancien qui réécrit un document perd
les champs qu'il ignore.

```text
  souscrire avec vétusté, en 1.0.0   : 422
    body.garanties[2].nature : valeur hors de la liste "incendie, degat-des-eaux, vol, bris-de-glace, catastrophe-naturelle"
    body.garanties[2].vetuste_pourcent : unexpected property
```

À l'inverse, un client à jour qui tombe sur un ancien pod est refusé :
l'erreur se voit, au moins.

La réponse est la même que pour le renommage : **la colonne d'abord,
l'usage ensuite**. Une première version sait lire et écrire la vétusté,
mais ne la laisse pas encore saisir ; une fois qu'aucun pod plus ancien ne
tourne, un réglage ou une version suivante ouvre la saisie. Le livre ne
l'a pas fait pour la 1.1.0 : le déploiement dure moins de vingt secondes,
et la démonstration montre ce qu'il risque pendant ces secondes.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Une valeur nouvelle dans le langage publié traverse plusieurs
  listes** : le domaine, les API, le BFF, l'écran. Le lecteur tolérant la
  laisse passer ; ceux qui décident sur elle doivent l'apprendre, et le
  compilateur de l'écran le rappelle.
- **Un champ dont l'absence change la décision est une nouvelle
  version** : la vétusté ignorée, c'est un remboursement au prix du neuf,
  sans erreur. Le lecteur refuse une version inconnue, garde les
  anciennes tant que le journal en contient, et passe le premier.
- **Le mauvais ordre se paie en messages à rejouer** : la DLQ garde
  l'événement refusé, le rejeu le republie, et l'idempotence des
  consommateurs le rend sans danger.
- **Une migration qui tourne pendant un déploiement ne fait qu'ajouter** :
  ce qui renomme ou retire se découpe en plusieurs versions. Le retour en
  arrière bute sur le schéma : le prévoir avant d'en avoir besoin.
- **Zéro interruption se mesure** : une pause avant l'arrêt supprime les
  502 de chaque déploiement, et un ancien pod peut encore effacer sans
  bruit ce qu'il ne connaît pas. La colonne d'abord, l'usage ensuite.
