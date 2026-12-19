---
title: "V.2.2 Le SQL écrit, le Go généré"
weight: 2
---

# V.2.2 Le SQL écrit, le Go généré

## Le schéma : des migrations embarquées

Le schéma vit dans des **migrations** numérotées, appliquées dans l'ordre
par golang-migrate ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== les migrations, embarquées dans le binaire
000001_init.down.sql
000001_init.up.sql
000002_outbox.down.sql
000002_outbox.up.sql
```

La première crée les tables du domaine (contrats, garanties, courriers, la
boîte de réception) ; la seconde, la table de l'outbox. Chaque migration a
son retour arrière (`down`). Les fichiers sont embarqués dans le binaire
par `//go:embed migrations/*.sql` : le programme migre sa propre base, sans
fichier à déployer à côté. En développement, `postgres.auto_migrate` le
fait au démarrage ; en production, la migration est une étape à part du
déploiement (partie VIII), avec ses droits à elle.

Une migration publiée ne se modifie plus : une base de production l'a déjà
appliquée et ne la relira pas. Renommer une colonne, c'est une migration
`000003`, jamais une correction de la `000001`. Les tests appliquent les
migrations sur une base neuve, puis une seconde fois pour vérifier qu'il
n'y a plus rien à faire :

```text
== les migrations, deux fois de suite sur une base neuve
--- PASS: TestMigrateIdempotent
PASS
```

## Les requêtes : du SQL nommé, du Go généré

Le dépôt n'écrit pas de SQL dans des chaînes Go, et n'utilise pas d'ORM. Les
requêtes sont des fichiers `.sql`, une par nom (`queries/contrats.sql`), et
**sqlc** en génère le code Go typé. Il lit le schéma dans les migrations
elles-mêmes : une seule source de vérité pour la base et pour le code.

```text
== les requêtes nommées, et ce que sqlc en génère
-- name: CreerContrat :execrows
-- name: LireContrat :one
-- name: ListerContrats :many
-- name: ListerGaranties :many
-- name: SupprimerGaranties :exec
-- name: AjouterGaranties :copyfrom
-- name: EnregistrerContrat :execrows
…
CreerContrat(arg CreerContratParams) (int64, error)
EnregistrerContrat(arg EnregistrerContratParams) (int64, error)
LireContrat(numero string) (Contrat, error)
ListerContrats(arg ListerContratsParams) ([]Contrat, error)
ListerGaranties(numeros []string) ([]Garantie, error)
SupprimerGaranties(numero string) error
AjouterGaranties(arg []AjouterGarantiesParams) (int64, error)
```

Le suffixe dit ce que rend la fonction : `:one` une ligne, `:many` une
tranche, `:execrows` le nombre de lignes touchées, `:copyfrom` une écriture
en masse par le protocole `COPY`. `EnregistrerContrat` est en `:execrows`
parce que le verrou optimiste se lit dans ce nombre : zéro ligne, et la
version avait changé.

Ces types générés (`db.Contrat`, `db.Garantie`) ont la forme des tables, pas
celle du domaine. Ils restent dans l'adaptateur : `repositories.go` les
convertit en agrégat, dans les deux sens, et le test d'architecture du
chapitre V.1 garantit qu'aucune autre couche ne les importe. Un détail le
montre : sqlc met au singulier à l'anglaise les noms de tables, et
`garanties` devenait `Garanty` ; une ligne de `sqlc.yaml` le renomme en
`Garantie`. Le langage du domaine s'arrête où commence le code généré, et
c'est l'adaptateur qui fait la traduction.

Le code généré est **versionné**, pour se lire en revue et se compiler sans
sqlc. `make generate` le régénère, dans un conteneur ; s'il change sans que
les requêtes aient changé, quelqu'un l'a modifié à la main :

```text
== régénérer : le code versionné est-il à jour ?
à jour : aucune différence
```

## Ce que sqlc vérifie, et ce qu'il ne vérifie pas

sqlc analyse chaque requête contre le schéma. Une requête qui cite une
colonne absente est refusée à la génération, avant toute compilation :

```text
== une colonne absente du schéma, citée directement
SELECT plafond_max FROM garanties WHERE numero = @numero;
# package db
internal/adapters/postgres/queries/contrats.sql:44:14: column "plafond_max" does not exist
→ génération refusée
```

Mais l'analyse a des limites. La même colonne, passée en argument d'une
fonction d'agrégat, n'est pas vérifiée, et la requête est générée :

```text
== la même colonne, dans l'argument d'une fonction
SELECT sum(plafond_max) FROM garanties WHERE numero = @numero;
→ générée sans erreur
```

Elle échouerait à sa première exécution. sqlc attrape la plupart des
fautes de frappe et des colonnes renommées ; il ne remplace pas un test
qui exécute chaque requête contre une vraie base. C'est le rôle de la suite
de contrat du chapitre V.1, lancée sur PostgreSQL : chaque requête du dépôt
y est exécutée au moins une fois.

## Un piège avec Podman

sqlc tourne dans un conteneur, et écrit dans le dossier du projet. Avec
Podman sans privilèges, `--userns=keep-id` ne suffit pas : l'image tourne
en root dans le conteneur, et un fichier **nouveau** appartient sur l'hôte
à un uid du sous-espace (100000), que l'utilisateur ne peut plus supprimer
et que git ne peut plus remplacer. Un fichier existant, réécrit sur place,
garde son propriétaire, ce qui masque le défaut tant qu'aucune requête
n'est ajoutée. Il faut les deux options :

```bash
docker run --rm --userns=keep-id --user "$(id -u):$(id -g)" \
  --volume "$PWD:/src" --workdir /src docker.io/sqlc/sqlc:1.31.1 generate
```

Le défaut a été trouvé en écrivant ce chapitre, sur un dossier temporaire ;
le `Makefile` du service et le script de régénération du chapitre IV.3 sont
corrigés.
