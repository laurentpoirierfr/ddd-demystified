---
title: "V.2.1 Du modèle aux tables"
weight: 1
---

# V.2.1 Du modèle aux tables

## Un agrégat, deux tables

Le contrat est un agrégat : une racine et ses garanties, qui ne vivent pas
sans lui (chapitre IV.2). En base, ce sont deux tables, créées par la
première migration :

```sql
CREATE TABLE contrats (
    numero         text        PRIMARY KEY,
    assure_nom     text        NOT NULL,
    assure_courriel text       NOT NULL,
    bien_adresse   text        NOT NULL,
    bien_valeur    bigint      NOT NULL CHECK (bien_valeur >= 0), -- centimes
    effet          date        NOT NULL,
    fin            date,
    resilie        boolean     NOT NULL DEFAULT false,
    version        integer     NOT NULL CHECK (version > 0),
    souscrit_le    timestamptz NOT NULL,
    modifie_le     timestamptz NOT NULL
);

CREATE TABLE garanties (
    numero             text    NOT NULL REFERENCES contrats (numero) ON DELETE CASCADE,
    rang               integer NOT NULL,
    nature             text    NOT NULL,
    franchise_fixe     bigint  NOT NULL DEFAULT 0,
    franchise_pourcent integer NOT NULL DEFAULT 0,
    franchise_min      bigint  NOT NULL DEFAULT 0,
    franchise_max      bigint  NOT NULL DEFAULT 0,
    plafond            bigint  NOT NULL CHECK (plafond >= 0),
    PRIMARY KEY (numero, nature)
);
```

Les objets-valeurs n'ont pas de table : un `Montant` devient une colonne
`bigint` en centimes, une `Periode` deux colonnes `effet` et `fin`, une
`Franchise` quatre colonnes. La clé primaire `(numero, nature)` redit en SQL
un invariant du domaine, « pas deux garanties de même nature », et les
`CHECK` refusent un montant négatif. La base ne remplace pas le domaine ;
elle est un dernier filet, pour les écritures qui ne passeraient pas par lui
(un script de reprise, une correction à la main).

La colonne `version` n'appartient pas au métier : c'est le verrou optimiste
du chapitre IV.3, porté par la ligne racine. Une modification d'une garantie
incrémente la version du contrat, parce que c'est l'agrégat entier qui
change.

## Lire : reconstituer, et revérifier

`Lire` envoie deux requêtes, la racine puis ses garanties (depuis le
chapitre V.8, l'historique des garanties, dont la version courante donne
celles d'aujourd'hui), et rend un
agrégat par `contrat.Reconstituer`, qui **revérifie les invariants**. Un
contrat dont le plafond dépasse la valeur du bien, après une correction
maladroite en base, n'entre pas en mémoire comme s'il était valide : la
lecture échoue en le disant. Le domaine ne fait confiance qu'à lui-même.

## Une commande, vue de la base

Le dépôt n'a pas d'`UpdatePlafond` : il enregistre l'agrégat entier.
L'écriture tient en trois instructions : la ligne racine, par un `UPDATE`
conditionné à la version lue ; les garanties, effacées puis réécrites
d'un bloc par `COPY` ; et l'événement, dans l'outbox. Depuis le chapitre
[V.8](../../avenants/), s'y ajoute l'historique des garanties. Un traceur pgx, branché
sur le pool dans un test, note chaque instruction d'une modification de
plafond ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== les instructions d'une modification de plafond
   1  begin
   2  LireContrat
   3  ListerVersions
   4  EnregistrerContrat
   5  SupprimerGaranties
   6  COPY "garanties" (numero…)
   7  RemplacerVersion
   8  AjouterVersion
   9  AjouterVersion
  10  INSERT INTO "watermill_outbox" …
  11  commit
  12  begin
  13  LireContrat
  14  ListerVersions
  15  commit
```

Les lignes 1 à 11 sont **une** transaction : tout est écrit, ou rien. Les
lignes 7 à 9 tiennent l'historique (chapitre V.8) : même un avenant du
jour coupe la version courante en deux, l'avant et l'après. Les
lignes 12 à 15 sont la relecture que fait `Modifier` pour rendre le contrat
tel qu'il est en base, avec sa nouvelle version ; c'est un choix de
simplicité, qui coûte une transaction de lecture par commande et pourrait
s'éviter en faisant rendre la version par `EnregistrerContrat`.

Réécrire toutes les garanties plutôt que calculer la différence est un
autre choix assumé : un contrat en a cinq au plus, `COPY` les écrit en un
aller-retour, et le code n'a aucun cas particulier à oublier (garantie
ajoutée, retirée, modifiée). Pour un agrégat de centaines de lignes, la
différence vaudrait la peine ; c'est souvent le signe d'un agrégat trop
gros.

## Lister sans N+1

Une liste de contrats ne doit pas lire les garanties contrat par contrat.
La requête de l'historique, qui porte les garanties depuis le chapitre
V.8, prend tous les numéros de la page à la fois :

```sql
-- name: ListerVersions :many
-- L'historique de plusieurs contrats en une requête, remplacées comprises.
SELECT * FROM versions_garanties
WHERE numero = ANY (sqlc.arg(numeros)::text[])
ORDER BY numero, saisie_le, du;
```

Le même test compte les requêtes ([`resultats.txt`](resultats.txt)) :

```text
== lister vingt contrats, ou les lire un par un
  Lister(20)         :  2 requêtes
  20 × Lire(numero)  : 40 requêtes
```

Deux requêtes quel que soit le nombre de contrats, contre deux par contrat.
`Lire` et `Lister` partagent le même code de reconstitution
(`avecGaranties`) : lire un contrat, c'est lister une page d'un seul.
