---
title: "V.6.1 Lire autrement qu'on écrit"
weight: 1
---

# V.6.1 Lire autrement qu'on écrit

## Deux usages, deux formes

Le modèle des chapitres précédents est un modèle d'**écriture**. Le
sinistre est un agrégat : on le charge en entier, on lui donne une commande,
il vérifie ses règles et produit ses effets, et on l'enregistre en entier.
Sa forme sert cet usage : un document JSON par dossier, avec son historique,
sa garantie, son IBAN, et une version pour le verrou optimiste.

Le tableau de bord a l'usage inverse :

| | Le modèle d'écriture | Le tableau de bord |
|---|---|---|
| Combien de dossiers à la fois | un | tous |
| Ce qu'il lit | tout le dossier | quelques champs : nature, état, indemnité, dates |
| Ce qu'il fait | décider, refuser, produire des effets | compter, trier, filtrer |
| Ce qui compte | la cohérence du dossier | la vitesse de la lecture, et sa fréquence |
| Peut-il être un peu en retard | non : on décide sur l'état réel | oui, s'il le dit |

**CQRS** tire la conséquence : un modèle pour écrire, un autre pour lire.
Le modèle de lecture n'est fait que pour répondre aux questions de l'écran,
dans la forme où l'écran les pose. Ce n'est pas forcément une autre base, ni
un autre service : ici, ce sont trois tables dans la base de Sinistres.

| Table | Ce qu'elle contient | Pour quelle question |
|---|---|---|
| `tableau_dossiers` | une ligne par dossier, en colonnes typées : nature, état, indemnité, date de déclaration, escalade, rang du dernier événement | la liste des dossiers escaladés |
| `tableau_compteurs` | une ligne par nature et par état : nombre de dossiers, total des indemnités | les compteurs |
| `tableau_position` | la date du dernier événement appliqué | « à jour au » |

Le côté lecture n'a pas de règle à protéger : les décisions ont été prises
du côté écriture. Il n'y a donc ni agrégat, ni dépôt, ni cas d'usage. La
route `GET /v1/tableau` lit les tables telles quelles
(`internal/adapters/postgres/tableau.go`).

## Les compteurs, tenus à jour plutôt que comptés

Les compteurs ne sont pas calculés à la lecture. Chaque événement qui fait
changer un dossier d'état le retire de son ancienne case et l'ajoute à la
nouvelle :

```sql
INSERT INTO tableau_compteurs (nature, etat, nombre, indemnites_centimes)
VALUES (@nature, @etat, @nombre, @indemnites_centimes)
ON CONFLICT (nature, etat) DO UPDATE SET
    nombre = tableau_compteurs.nombre + excluded.nombre,
    indemnites_centimes = tableau_compteurs.indemnites_centimes + excluded.indemnites_centimes;
```

La requête est appelée deux fois par événement : avec `-1` pour l'ancienne
case, `+1` pour la nouvelle. Lire le tableau, c'est lire quinze lignes.

Pourquoi ne pas le faire dans la transaction du dossier ? Parce que tous les
dossiers d'une même case écriraient la même ligne de compteur. PostgreSQL
verrouille une ligne modifiée jusqu'à la fin de la transaction : deux
déclarations de dégât des eaux, en même temps, se mettraient en file sur la
ligne « dégât des eaux, en expertise ». Le tableau, qui n'est qu'une vue,
ralentirait la saga, qui est le métier. Tenu à part, par un consommateur
unique (page [V.6.2](../projection/)), il ne gêne personne.

## La démonstration : six mois de sinistres

Le test joue six mois de la vie du service sur PostgreSQL, avec le vrai
service et une horloge qu'on avance d'un jour à chaque tour : 200 contrats,
une cinquantaine de déclarations par jour, des rapports d'expertise qui
arrivent entre 3 et 30 jours plus tard (ou jamais, pour 5 % d'entre eux),
des règlements, des rejets de la banque, des relances et des escalades. La
graine du hasard est fixe : les mêmes dossiers à chaque passage
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt),
[`cqrs_demo_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/postgres/cqrs_demo_test.go)).
Les événements du journal sont ensuite appliqués au modèle de lecture.

```text
  8 801 sinistres déclarés du 05/01 au 30/06/2026 : 40 587 transactions, 36 668 événements dans le journal
    sinistres            8 801 lignes, 11 MB
    tableau_dossiers     8 801 lignes, 3256 kB
    tableau_compteurs       15 lignes, 3256 kB
```

Quinze lignes de compteurs, et pourtant 3 Mo. Chaque événement a réécrit
une de ces lignes, et PostgreSQL ne modifie pas une ligne en place : il en
écrit une nouvelle version, et laisse l'ancienne à l'autovacuum (la taille
varie d'un passage à l'autre, selon le moment où il est passé). C'est le
prix des compteurs tenus à jour : peu de lignes, beaucoup d'écritures. Le
test passe `VACUUM` avant de mesurer, comme le ferait l'autovacuum en
production.

```text
  le tableau, à jour au 30/06/2026 :
    regle                     5 961 dossiers   56 426 815,10 €
    refuse                    1 687 dossiers            0,00 €
    en_expertise                995 dossiers            0,00 €
    sans_indemnite               88 dossiers            0,00 €
    reglement_demande            67 dossiers      602 443,10 €
    coordonnees_a_rectifier       3 dossiers        6 000,00 €
    escaladés et toujours ouverts, les plus anciens : S-000027, S-000030, S-000071…
  les deux modèles donnent les mêmes réponses
```

Le test pose aussi chaque question au modèle d'écriture, en lisant les
documents JSON, et vérifie que les réponses sont les mêmes, ligne à ligne :

```sql
SELECT document->>'nature', etat, count(*), sum((document->>'indemnite_centimes')::bigint)::bigint
FROM sinistres GROUP BY 1, 2 ORDER BY 1, 2
```

Puis il mesure (médiane de 31 exécutions, cache chaud, sur une seule
machine ; les durées varient d'un passage à l'autre, les pages lues non) :

```text
  question                                modèle d'écriture      modèle de lecture
  compteurs par nature et état             6,29 ms  1401 pages       0,25 ms    15 pages
  les 10 escalades les plus anciennes       1,78 ms  1401 pages       0,23 ms     3 pages
```

Le modèle d'écriture relit ses 1 401 pages, soit toute la table, à chaque
question : il ne sait pas compter sans tout lire, ni trouver les dossiers
escaladés sans ouvrir chaque document. Le modèle de lecture lit les quinze
compteurs, ou parcourt un index partiel qui ne contient que les dossiers
escaladés encore ouverts. Six mois, c'est 8 801 dossiers ; dix ans en
feraient vingt fois plus. La première colonne lit toute la table, et
devrait grandir avec elle ; la seconde lit les compteurs et l'index, et ne
devrait guère bouger. Ce n'est pas mesuré ici : c'est ce que disent les
plans d'exécution.

> [!NOTE]
> **Un index aurait-il suffi ?** Pour la liste des escalades, oui : un index
> sur une expression JSON (`(document->>'escalade')`) donnerait le même
> parcours. Pour les compteurs, non : un index ne compte pas. Et chaque
> nouvel écran ajouterait ses index sur la table que la saga écrit, et
> ralentirait chacune de ses écritures. Le modèle de lecture garde les
> besoins de l'écran de son côté.

## Ce que coûte la séparation

| Ce qu'on gagne | Ce qu'on paie |
|---|---|
| des lectures dans la forme de l'écran, sans calcul | un second modèle, à tenir à jour |
| aucune lecture du tableau sur les tables de la saga | une projection à écrire, tester, surveiller |
| le droit d'ajouter des vues sans toucher au domaine | un retard entre l'écriture et la lecture |
| des vues qu'on peut jeter et refaire | un journal à garder, pour les refaire |

Sur un écran qui lit un dossier à la fois (le détail d'un sinistre), CQRS ne
rapporte rien : `GET /v1/sinistres/{numero}` lit l'agrégat, et c'est très
bien. Il rapporte sur les écrans qui lisent beaucoup de dossiers, souvent,
dans une forme que l'écriture n'a pas.
