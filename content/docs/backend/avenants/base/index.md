---
title: "V.8.2 L'historique en base"
weight: 2
---

# V.8.2 L'historique en base

## Une table où rien ne s'efface

L'historique a sa table, créée par une nouvelle migration
([`000005_historique.up.sql`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/migrations/000005_historique.up.sql)) :

```sql
CREATE TABLE versions_garanties (
    id           bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    numero       text        NOT NULL REFERENCES contrats (numero) ON DELETE CASCADE,
    du           date        NOT NULL,
    au           date        CHECK (au > du),
    garanties    jsonb       NOT NULL,
    suspendu     boolean     NOT NULL DEFAULT false,
    saisie_le    timestamptz NOT NULL,
    remplacee_le timestamptz CHECK (remplacee_le >= saisie_le),
    -- L'invariant bitemporel, gardé par la base : pour un contrat, deux
    -- versions tenues pour vraies au même instant ne s'appliquent jamais au
    -- même jour. Une borne nulle est l'infini.
    CONSTRAINT une_version_par_jour_et_par_instant EXCLUDE USING gist (
        numero WITH =,
        daterange(du, au) WITH &&,
        tstzrange(saisie_le, remplacee_le) WITH &&
    )
);
```

Les garanties d'une version sont un document `jsonb` : on les lit et on les
écrit toujours ensemble, et une table de plus, une ligne par garantie et par
version, n'apporterait que des jointures. Une version ne se modifie jamais,
sauf pour noter l'instant où elle cesse d'être vraie (`remplacee_le`). Il
n'y a ni `DELETE`, ni `UPDATE` de son contenu.

La démonstration, [`demo.sh`](demo.sh), rejoue l'histoire de la page
précédente à travers le service, sur PostgreSQL 17 (Testcontainers), puis
lit la table
([`historique_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/historique_test.go)) :

```text
== les lignes de versions_garanties, et un avenant rétroactif vu de la base
  du           au           saisie_le    remplacee_le dde          garanties
  01/01        —            01/01 09h    21/03 10h    200000       3
  01/01        21/03        21/03 10h    05/04 10h    200000       3
  21/03        —            21/03 10h    05/04 10h    200000       4
  01/01        01/03        05/04 10h    —            200000       3
  01/03        21/03        05/04 10h    —            500000       3
  21/03        —            05/04 10h    —            500000       4
```

Ce sont les six versions de la page V.8.1, ligne pour ligne. La colonne
`dde` est le plafond dégât des eaux, en centimes ; `garanties` en compte
trois, puis quatre avec le vol.

## Un avenant rétroactif, vu de la base

Le lendemain, un second avenant porte le plafond vol à 9 000 € avec effet
au 25 mars. Voici ce que la transaction envoie :

```text
  le 06/04, plafond vol 9 000 € au 25/03 : les instructions envoyées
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
  11  INSERT INTO "watermill_outbox" …
  12  commit
  13  begin
  14  LireContrat
  15  ListerVersions
  16  commit
```

L'agrégat est lu en deux requêtes : le contrat, puis son historique, d'où
il tire aussi ses garanties d'aujourd'hui (la version courante sans fin).
L'écriture fait le reste, dans la même transaction que le verrou optimiste
du chapitre V.2 :

- `RemplacerVersion` clôt la version du 21 mars, la seule que l'avenant
  touche. Le dépôt n'envoie que les versions remplacées par cette commande :
  les plus anciennes sont déjà closes en base ;
- deux `AjouterVersion` : du 21 au 25 mars, l'ancien plafond ; à partir du
  25 mars, le nouveau ;
- deux événements dans la boîte d'envoi : le plafond modifié, et l'avenant
  rétroactif.

L'ordre compte. Tant que la version du 21 mars n'est pas close, une
nouvelle version qui la recouvre viole la contrainte d'exclusion : le dépôt
clôt d'abord, ajoute ensuite.

La table `garanties` du chapitre V.2 est toujours écrite (lignes 5 et 6) :
elle reste la photographie d'aujourd'hui, pour les requêtes qui ne veulent
que le présent. Mais l'historique fait foi, et c'est lui qu'on lit. Le
chapitre V.2 en montre la trace ([V.2.1](../../persistance/depot/)).

## Lire selon deux dates, en SQL

La lecture bitemporelle se fait aussi en SQL, avec les mêmes intervalles
que la contrainte : le jour d'effet doit tomber dans `daterange(du, au)`,
l'instant de connaissance dans `tstzrange(saisie_le, remplacee_le)`.

```sql
SELECT g->>'plafond'
FROM versions_garanties v, jsonb_array_elements(v.garanties) g
WHERE v.numero = 'H-1042' AND g->>'nature' = 'degat-des-eaux'
  AND daterange(v.du, v.au) @> $1::date
  AND tstzrange(v.saisie_le, v.remplacee_le) @> $2::timestamptz
```

```text
== la lecture bitemporelle en SQL
  dégât des eaux le 10/03, connu le 20/03 à midi : 200000 centimes
  dégât des eaux le 10/03, connu le 06/04        : 500000 centimes
--- PASS: TestLaLectureBitemporelleEnSQL
PASS
```

C'est la requête qu'un auditeur poserait : quel plafond le gestionnaire
avait-il sous les yeux le jour du règlement ? Le service, lui, répond avec
la méthode `Couverture` de l'agrégat ; les deux lisent les mêmes lignes.

## La base garde l'invariant

L'agrégat ne produit jamais deux versions vraies au même instant pour le
même jour. Mais une reprise de données, un script de correction ou un bogue
du dépôt le pourraient. La contrainte d'exclusion le refuse, quel que soit
l'auteur :

```text
== la contrainte d'exclusion
  du 15/03 au 16/03, saisie le 05/04 à 18 h : refusée (23P01)
    conflicting key value violates exclusion constraint "une_version_par_jour_et_par_instant"
    Key (numero, daterange(du, au), tstzrange(saisie_le, remplacee_le))=(H-1042, [2026-03-15,2026-03-16), ["2026-04-05 18:00:00+00",)) conflicts with existing key (numero, daterange(du, au), tstzrange(saisie_le, remplacee_le))=(H-1042, [2026-03-01,2026-03-21), ["2026-04-05 10:00:00+00",)).
--- PASS: TestLaBaseRefuseDeuxVersionsPourUnMemeJour
PASS
```

Une version écrite à la main, du 15 au 16 mars, saisie le 5 avril à 18 h,
recouvre celle du 1er au 21 mars, tenue pour vraie depuis le 5 avril à
10 h. PostgreSQL la refuse (code `23P01`) et nomme la version en conflit.

`EXCLUDE USING gist` généralise l'unicité : deux lignes sont en conflit si
**tous** les opérateurs répondent vrai, ici l'égalité du numéro et le
recouvrement des deux intervalles. L'égalité sur du texte dans un index
GiST demande l'extension `btree_gist`, que la migration installe ; c'est
une extension de confiance, que le propriétaire de la base installe sans
être superutilisateur.

## Ce que l'historique coûte

```text
== lister vingt contrats, ou les lire un par un (le test du chapitre V.2)
  Lister(20)         :  2 requêtes
  20 × Lire(numero)  : 40 requêtes
--- PASS: TestListerSansNPlusUn
PASS
```

Le test du chapitre V.2 compte toujours deux requêtes pour une page de
vingt contrats, et deux par contrat lu un à un : l'historique a remplacé la
lecture des garanties, il ne s'y est pas ajouté. Il est chargé en entier à
chaque lecture, versions remplacées comprises. C'est raisonnable pour un
contrat, qui reçoit quelques avenants par an, et chacun en ajoute deux ou
trois lignes. Un agrégat dont l'historique grossirait sans fin (un compteur,
un compte) demanderait de ne charger que les versions courantes, et de
lire les autres à la demande.

La migration crée aussi une première version pour chaque contrat déjà
souscrit : ses garanties d'aujourd'hui depuis la date d'effet, saisies le
jour de la souscription. Les tests partent d'une base vide : ce chemin-là
n'est pas exercé par la démonstration.
