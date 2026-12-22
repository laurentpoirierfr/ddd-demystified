---
title: "VII.7.3 Garder le menu juste"
weight: 3
---

# VII.7.3 Garder le menu juste

Un menu dans une table se change sans toucher à l'application React.
C'est son intérêt, et son risque. Il faut savoir qui l'a changé, et quand.
Il faut aussi que ses entrées mènent toujours à une page. Et il doit
suivre les droits de la personne quand ils changent. La démonstration
([`demo.sh`](demo.sh), sortie complète dans [`resultats.txt`](resultats.txt))
reprend ces trois points.

## Changer le menu, c'est livrer une migration

Le service applique ses migrations au démarrage (chapitre IV.3). Ajouter
une entrée, la montrer à un profil de plus, la renommer : c'est un fichier
SQL de plus dans `internal/postgres/migrations`. Il se relit en revue
comme du code, et le service redémarre avec. L'application React, elle,
ne change pas.

Chaque changement des tables `entrees` et `visibilite` est noté par un
déclencheur dans `historique`, avec la migration en cours. golang-migrate
inscrit la version qu'il applique, marquée `dirty` jusqu'à la fin : c'est
elle qui fait le changement.

```sql
CREATE FUNCTION menu_journaliser() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    v bigint;
BEGIN
    SELECT version INTO v FROM schema_migrations WHERE dirty;
    INSERT INTO historique (migration, table_, operation, avant, apres)
    VALUES (v, TG_TABLE_NAME, TG_OP,
            CASE WHEN TG_OP <> 'INSERT' THEN to_jsonb(OLD) END,
            CASE WHEN TG_OP <> 'DELETE' THEN to_jsonb(NEW) END);
    RETURN NULL;
END $$;
```

```text
== L'historique, tel que les migrations l'ont rempli
  migration 2  entrees     INSERT  6 ligne(s)
  migration 2  visibilite  INSERT  10 ligne(s)
```

Un changement fait à la main, une correction urgente par exemple, est
noté aussi, avec le compte qui l'a fait, et **sans** numéro de migration.
Il se repère tout seul. L'historique, lui, ne se réécrit pas : un
déclencheur refuse toute modification, comme pour le journal d'audit du
chapitre VII.4.

```text
== Un changement à la main, hors migration
  17  postgres  hors migration  UPDATE  Mes contrats → Mes polices
  UPDATE historique SET par = 'personne' → ERROR:  l'historique du menu ne se réécrit pas
  DELETE FROM historique                 → ERROR:  l'historique du menu ne se réécrit pas
  TRUNCATE historique                    → ERROR:  l'historique du menu ne se réécrit pas
```

Ici, les migrations et la correction passent par le même compte,
`postgres` : seule la colonne `migration` les distingue. En production,
le service aurait son propre compte, sans droit sur `historique` au-delà
de l'insertion par le déclencheur (chapitre VIII.3).

**Pourquoi pas une API d'administration ?** Elle permettrait de changer le
menu sans redémarrer. Mais elle ajouterait des gestes à protéger
(qui administre ? avec quel rôle ?) et des menaces au registre, pour un
menu qui change rarement. La migration garde la revue, l'historique et le
retour arrière, avec les outils qui servent déjà au schéma.

## Une entrée de menu mène à une page

Une entrée est un chemin de l'application. Si l'application perd la page,
l'assuré voit « Page introuvable ». Pour que ce soit un test qui échoue,
pas un assuré qui se perde, les routes de l'application sont dans un
fichier à part, `frontend/src/routes.json`, que deux tests lisent :

```json
[
  { "chemin": "/", "page": "accueil" },
  { "chemin": "/contrats", "page": "contrats" },
  { "chemin": "/contrats/:numero", "page": "espace" },
  { "chemin": "/urgence", "page": "urgence" },
  { "chemin": "/garanties", "page": "garanties" },
  { "chemin": "/devis", "page": "devis" }
]
```

- **Côté React** (`menu.test.tsx`), chaque route mène à une page, et pas
  à « Page introuvable ». L'application choisit sa page d'après ce
  fichier : une route ajoutée sans sa page fait échouer ce test.
- **Côté Go** (`TestMenuMeneAuxRoutes`), le test applique les migrations
  à une base neuve, puis vérifie que chaque entrée interne du menu
  correspond à une route.

C'est la même idée que le test du registre des menaces (chapitre VII.1) :
deux listes qui doivent rester d'accord, et un test qui les confronte. La
démonstration retire `/devis` des routes, comme si une version de
l'application avait perdu la page, et lance le test du menu :

```text
== Une route retirée de l'application, le menu encore dessus
  routes.json, sans /devis : / /contrats /contrats/:numero /urgence /garanties
  l'entrée "Demander un devis" (/devis) ne mène à aucune route de l'application
  FAIL
  avec le vrai routes.json :
  ok
```

Le test ne protège que ce qui est dans le dépôt. Une correction à la
main, en production, ne passe par aucun test. C'est une raison de plus de
la repérer dans l'historique.

## Des droits qui changent

Mme Martin résilie son dernier contrat, et la compagnie lui retire le rôle
`assure` dans Keycloak. La démonstration le fait, puis compare l'ancien
jeton et un nouveau :

```text
== Un rôle retiré : le menu suit le jeton, comme les services
  le rôle assure est retiré à Mme Martin dans Keycloak
  ancien jeton : menu authentifie,assure → Accueil · Mes polices · Que faire après un sinistre · Nos garanties ; Contrats 200
  nouveau      : menu authentifie → Accueil ; Contrats 403
  un jeton reste valable 300 s après sa délivrance
```

Le menu ne garde rien : il lit les rôles du jeton à chaque appel. Avec
l'ancien jeton, menu et Contrats répondent comme avant ; avec le nouveau,
ils changent ensemble. Le délai est celui du jeton, cinq minutes, pour le
menu comme pour les services. Le menu n'est ni en avance ni en retard sur
eux. Pour aller plus vite, il faut des jetons plus courts, ou révoquer la
session dans Keycloak : le BFF ne pourra plus la renouveler (chapitre
VII.2).

« Mes polices » est encore dans l'ancien menu : la correction à la main
de la section précédente est toujours en place.

## Aucun cache partagé

Le menu d'une personne ne doit pas être servi à une autre. Le service le
dit dans sa réponse :

```text
== Le menu est propre à la personne : aucun cache partagé ne le garde
  Cache-Control: private, no-store
  Vary: Authorization
```

`private` et `no-store` interdisent à un cache intermédiaire de le garder.
`Vary: Authorization` rappelle que la réponse dépend du jeton. Côté
service, aucun cache non plus : la requête lit quelques lignes, et
garder le résultat reviendrait à garder des rôles qui ont peut-être
changé.

## Ce qu'il faut retenir du chapitre

- **Un menu masqué ne protège rien** : il dit ce que l'écran propose, pas
  ce qui est permis. Une page cachée s'ouvre quand même. Chaque service
  revérifie chaque geste ; c'est sa réponse qui compte.
- **Un seul service lit le jeton pour le menu**, et le vérifie comme un
  sidecar : signature, émetteur, destinataire, expiration. Sans jeton,
  c'est l'anonyme ; un jeton faux est un refus, jamais l'anonyme.
- **L'anonyme est un profil à part entière**, avec ses propres entrées
  (urgence, garanties, devis), et non une absence de droits.
- **Le menu est une donnée** : des entrées et des profils dans une table,
  changés par migration, avec un historique qui ne se réécrit pas, et un
  test qui confronte le menu aux routes de l'application.
- **Le menu suit le jeton, comme les services** : un droit retiré
  disparaît du menu et des services en même temps, à la fin du jeton.
  Aucun cache partagé ne garde le menu d'une personne.
