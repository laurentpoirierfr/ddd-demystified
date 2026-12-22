---
title: "VIII.3.2 Un compte par contexte"
weight: 2
---

# VIII.3.2 Un compte par contexte

## Le compte qui peut tout

Jusqu'ici, chaque service se connectait avec le compte `postgres`, le
superutilisateur. Une injection SQL dans l'API Contrats, ou un intrus qui
prend la main sur son pod, aurait pu lire la base de Sinistres, réécrire
le journal d'audit après avoir désarmé son déclencheur, ou supprimer les
tables. Les protections des chapitres VII.4 et VII.7, posées dans la base,
ne valaient que contre un compte qui n'en a pas le droit.

## Le propriétaire et le service

Chaque contexte a maintenant deux comptes, créés au premier démarrage de
PostgreSQL ([`comptes.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/composants/dependances/comptes.sh)) :

- le **propriétaire** (`contrats`) possède la base et ses tables ; il
  passe les migrations, et lui seul peut changer le schéma ;
- le **service** (`contrats_service`) ne possède rien ; il lit et écrit
  les données des tables que le propriétaire lui ouvre.

```sql
CREATE DATABASE contrats OWNER contrats;
REVOKE ALL ON DATABASE contrats FROM PUBLIC;
GRANT CONNECT ON DATABASE contrats TO contrats_service;
\connect contrats
ALTER DEFAULT PRIVILEGES FOR ROLE contrats IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO contrats_service;
```

Les **privilèges par défaut** donnent ces droits sur toute table que le
propriétaire créera, migration après migration, sans qu'il faille y
penser. Ce que le service doit perdre ensuite est écrit à part, contexte
par contexte, et appliqué après chaque migration :

```sql
-- base/contrats/droits.sql
REVOKE UPDATE, DELETE, TRUNCATE ON audit FROM contrats_service;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON schema_migrations FROM contrats_service;
```

## Les migrations avant le service

Il faut donc que les migrations passent avec le compte propriétaire, et
le service avec le sien. Le pod les sépare, par deux **conteneurs
d'initialisation** qui s'exécutent dans l'ordre, avant le service :

```yaml
initContainers:
  - name: migrer                       # l'image de l'API, en mode migration
    image: localhost/ddd/contrats-api
    args: [-migrate]
    envFrom:
      - secretRef: {name: contrats-proprietaire}
  - name: droits                       # ce que le service perd après elles
    image: docker.io/library/postgres:18
    command: [sh, -c, 'psql … "$POSTGRES_URL" -f /droits/droits.sql']
    envFrom:
      - secretRef: {name: contrats-proprietaire}
  - name: oauth2-proxy                 # le sidecar (chapitre VIII.2)
    restartPolicy: Always
    …
containers:
  - name: api
    envFrom:
      - secretRef: {name: contrats}    # le compte contrats_service
```

L'option `-migrate`, ajoutée à l'API de Contrats, à celle de Sinistres et
au menu, applique les migrations puis s'arrête. Le secret du propriétaire
n'est donné qu'aux conteneurs d'initialisation : le service qui tourne ne
le voit pas. Si deux pods démarrent ensemble, golang-migrate prend un
verrou dans la base, et le second attend.

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) regarde qui a fait quoi :

```text
== Qui a passé les migrations
  conteneur migrer : database migrated, version 3
  propriétaire des tables de contrats : contrats
```

Puis elle se connecte avec le compte de l'API Contrats, et essaie :

```text
== Le compte de l'API Contrats (contrats_service)
  lire les contrats                  : permis
  inscrire dans l'audit              : permis
  réécrire l'audit                   : permission denied for table audit
  désarmer le déclencheur            : must be owner of table audit
  créer une table                    : permission denied for schema public
  changer la version du schéma       : permission denied for table schema_migrations
  ouvrir la base de Sinistres        : permission denied for database "sinistres"
```

C'est la promesse du chapitre VII.4 : sur `audit`, le service n'a que
`INSERT` et `SELECT`. Le déclencheur `audit_immuable` reste en place, mais
il n'est plus la seule défense : le compte n'a même pas le droit d'essayer,
et seul le propriétaire pourrait le désarmer. Un intrus dans l'API ne
sort pas non plus de son contexte : la base de Sinistres lui est fermée.

Le menu va plus loin. Son service ne fait que lire : les changements du
menu sont des migrations (chapitre VII.7).

```text
== Le compte du menu (menu_service)
  lire les entrées                   : permis
  ajouter une entrée                 : permission denied for table entrees
  lire l'historique                  : permission denied for table historique
```

L'historique s'écrit toujours, par le déclencheur, pendant les migrations
du propriétaire. Le service ne le voit même pas.

## Le coffre, une instance à part

Le coffre des clés (chapitre VII.5) est maintenant une instance
PostgreSQL à part, avec son propre disque et ses comptes. Une copie de la
base de Sinistres, même complète, ne contient pas les clés qui ouvrent ses
données personnelles. Un compte par usage
([`coffre.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/composants/dependances/coffre.sh)) :
Contrats et Sinistres créent et lisent des clés ; seule la commande
`oubli` en oublie ; la sauvegarde ne fait que lire.

```text
== Le coffre, une instance à part
  les clés, dans la base de Contrats : relation "cles" does not exist
  Contrats lit une clé               : permis
  Contrats oublie une clé            : permission denied for table cles
  la commande oubli oublie une clé   : permis
  la sauvegarde change une clé       : permission denied for table cles
```

Le coffre créait sa table lui-même, au démarrage du premier service qui
l'ouvrait. Avec un compte qui ne peut rien créer, c'est impossible : la
table est créée par le propriétaire, au premier démarrage de l'instance,
et le coffre ne la crée plus que si elle manque (sur le poste, où il a
tous les droits).

## Des sauvegardes qui expirent

Le chapitre VII.5 l'avait annoncé : l'effacement par la clé ne vaut que si
la clé disparaît aussi des sauvegardes du coffre. Une sauvegarde gardée un
an rend un an de clés oubliées. Les sauvegardes du coffre sont donc faites
à part, et gardées **moins longtemps** que celles des contextes.

Un **CronJob** les fait chaque nuit, avec le compte de sauvegarde, sur un
volume réservé, puis efface celles qui ont dépassé la rétention :

```conf
pg_dump --format=custom --file="$f" "$COFFRE_URL"
find /sauvegardes -name 'coffre-*.dump' -mtime +"$RETENTION_JOURS" -delete
```

La démonstration dépose une sauvegarde de onze jours, puis lance le
CronJob à la main (`kubectl create job --from=cronjob/…`) :

```text
== Les sauvegardes du coffre
  rétention : 7 jours, chaque jour à 2 h 30
  sauvegarde : coffre-AAAAMMJJTHHMMSSZ.dump
  expirée : coffre-ancienne.dump
```

Une clé oubliée aujourd'hui aura quitté toutes les sauvegardes du coffre
dans sept jours au plus. C'est ce délai qu'on annonce à l'assuré qui
demande l'effacement. Une vraie sauvegarde irait aussi hors du cluster,
dans un stockage à part ; le volume, ici, montre le mécanisme.
