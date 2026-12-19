---
title: "IV.3.3 Le schéma : migrations et sqlc"
weight: 3
---

# IV.3.3 Le schéma : migrations et sqlc

## Le schéma évolue par migrations

La colonne `version` n'existait pas au début : elle est arrivée avec le
verrou. Un schéma de base ne se modifie pas à la main ; il évolue par
**migrations**, des fichiers SQL numérotés et versionnés avec le code. La
compagnie utilise golang-migrate : chaque migration a un fichier de montée
et un de descente (`exemples/modele/depot/migrations/`) :

```text
000001_contrats.up.sql      000001_contrats.down.sql
000002_version.up.sql       000002_version.down.sql
```

```sql
-- Le verrou optimiste : chaque enregistrement du contrat incrémente sa
-- version, et n'aboutit que si la version lue n'a pas changé entre-temps.
ALTER TABLE contrat ADD COLUMN version integer NOT NULL DEFAULT 1;
```

Les migrations sont **embarquées** dans le binaire (`//go:embed`), et le
programme les applique au démarrage : le schéma de la base est toujours
celui qu'attend le code qui tourne. golang-migrate garde dans une table,
`schema_migrations`, le numéro de la dernière migration appliquée
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . migrations
migrer jusqu'à la 1          version 1 ; contrat : numero, assure, adresse, valeur_bien, debut, fin, resilie
migrer jusqu'au bout         version 2 ; contrat : numero, assure, adresse, valeur_bien, debut, fin, resilie, version
migrer encore                version 2 ; contrat : numero, assure, adresse, valeur_bien, debut, fin, resilie, version
revenir à la 1               version 1 ; contrat : numero, assure, adresse, valeur_bien, debut, fin, resilie
migrer jusqu'au bout         version 2 ; contrat : numero, assure, adresse, valeur_bien, debut, fin, resilie, version
```

Trois propriétés se lisent dans cette sortie :

- **migrer est idempotent** : la seconde montée ne fait rien ;
- **chaque migration se défait** : la descente retire la colonne ;
- **une migration ne se modifie jamais une fois publiée** : la 2 a peut-être
  déjà tourné en production ; une correction est une migration 3.

> [!WARNING]
> Une migration de descente détruit des données : ici, toutes les versions
> des contrats. Elle sert en développement et en cas d'incident juste après
> un déploiement, pas comme moyen ordinaire de revenir en arrière. Le
> chapitre VIII.7 montre comment faire évoluer un schéma sans interruption.

## Les requêtes, vérifiées par sqlc

Les requêtes ne sont pas des chaînes dans le code Go. Elles sont écrites en
SQL, nommées, dans `depot/requetes/contrats.sql`, et **sqlc** en génère le
code Go : une fonction typée par requête, un type par résultat. sqlc lit les
migrations comme schéma : une requête qui cite une colonne inexistante, ou
avec un mauvais type, ne se génère pas.

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "depot/migrations"
    queries: "depot/requetes"
    gen:
      go:
        package: "db"
        out: "depot/db"
        sql_package: "pgx/v5"
```

Le code généré (`depot/db/`) est versionné. sqlc tourne dans un conteneur,
sans installation (`depot/genere.sh`) ; sa commande `diff` vérifie que le
code versionné correspond aux requêtes et au schéma, ce que ferait une
intégration continue ([`resultats.txt`](resultats.txt)) :

```text
== depot/genere.sh diff
(code de sortie : 0 : le code généré est à jour)
```

## Qui sait quoi

| Couche | Ce qu'elle sait | Ce qu'elle ignore |
|---|---|---|
| `contrat` (domaine) | les invariants, la version lue | SQL, tables, sqlc |
| `depot` (adaptateur) | les tables, la conversion, le verrou | les règles du contrat |
| `depot/db` (généré) | les requêtes, typées | tout le reste |
| `depot/migrations` | l'histoire du schéma | le code |

Le domaine ne voit jamais un type de sqlc : le dépôt convertit, dans les
deux sens, et laisse l'agrégat juger.

## Ce qu'il faut retenir du chapitre

- **L'agrégat garde ses invariants pour une personne à la fois** : deux
  modifications concurrentes, valides chacune, peuvent ensemble violer un
  invariant ou s'écraser.
- **Sans verrou, deux échecs silencieux** : la mise à jour perdue quand on
  écrit tout, l'écriture biaisée quand on écrit colonne par colonne.
- **Le verrou optimiste** : une version lue avec l'agrégat, une condition
  `WHERE version = …` à l'enregistrement, un conflit quand elle a bougé.
- **Sur conflit, on relit et on rejoue la commande**, jamais l'état ;
  l'agrégat juge alors le changement sur l'état réel.
- **Le schéma évolue par migrations embarquées, les requêtes sont générées
  par sqlc** à partir de ces migrations : le domaine ne voit ni l'un ni
  l'autre.
