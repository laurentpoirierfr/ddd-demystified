---
title: "VIII.8.1 Restaurer à un instant"
weight: 1
---

# VIII.8.1 Restaurer à un instant

## Une sauvegarde par nuit ne suffit pas

Le coffre des clés a, depuis le chapitre VII.5, une sauvegarde par nuit :
un `pg_dump`, l'image de la base à 2 h 30. Si on la restaure à 15 h, on
perd treize heures de travail. Pour les bases des contextes, où chaque
souscription et chaque déclaration sont des engagements envers un client,
c'est trop.

PostgreSQL écrit chaque changement dans son **journal** (WAL, *write-ahead
log*) avant de toucher aux tables : c'est ce qui lui permet de repartir
après une coupure de courant. Le même journal, copié au fur et à mesure,
permet de repartir d'une **sauvegarde de base** (une copie des fichiers de
l'instance) et de **rejouer** les changements jusqu'à l'instant voulu, à la
transaction près. C'est la restauration à un instant donné (PITR,
*point-in-time recovery*).

Deux réglages dans le StatefulSet de PostgreSQL :

```yaml
args:
  - -c
  - archive_mode=on
  - -c
  - archive_timeout=60
  - -c
  - archive_command=mkdir -p /archives/wal && test ! -f /archives/wal/%f && cp %p /archives/wal/%f.tmp && mv /archives/wal/%f.tmp /archives/wal/%f
```

Chaque segment de journal rempli (16 Mio) est copié dans le volume
`archives-postgres`. Quand l'activité est faible, `archive_timeout`
force la copie au plus tard toutes les 60 secondes : c'est la borne de la
perte. La copie passe par un fichier temporaire, et refuse d'écraser un
segment déjà archivé : un segment à moitié copié ne doit jamais porter son
nom définitif.

Une tâche planifiée prend chaque nuit la sauvegarde de base, par
`pg_basebackup`, avec un compte qui ne peut que **répliquer** : copier les
fichiers de l'instance, sans pouvoir lire une table par une requête. Elle
efface les sauvegardes de plus de sept jours, et les segments qui ne
servaient qu'à elles. Le compte, son mot de passe et la règle de
`pg_hba.conf` qui le laisse passer sont créés comme les autres comptes de
la base (chapitre VIII.3), et la politique réseau de PostgreSQL ouvre le
port à ce seul pod de plus.

> [!WARNING]
> Dans minikube, le volume des archives est sur le même disque que les
> données. Perdre le disque emporterait les deux. En production, les
> archives vont dans un stockage objet, dans une autre zone, avec ses
> propres droits : le compte qui écrit les journaux ne doit pas pouvoir
> les effacer.

## L'erreur

La démonstration, [`demo.sh`](demo.sh), prend d'abord la sauvegarde de la
nuit, puis fait l'erreur qu'on fait un jour : une correction à la main,
pour retirer la garantie dommages électriques d'**un** contrat, sans le
numéro du contrat dans la condition.

```text
== La nuit : une sauvegarde de base
  sauvegarde de base : 20261223T122136Z, 9356 Kio
  journaux gardés depuis : 000000010000000000000004
  journaux archivés                  : 23 segments, échecs : 0

== Le matin : une correction à la main, sans la bonne condition
  garanties dommages électriques     : 14, sur 31 contrats
  DELETE, sans le numéro du contrat  : 14 lignes
  garanties dommages électriques     : 0
  souscrire H-28503261, ensuite      : 201, avec la garantie
```

Le système continue de servir : un client souscrit, avec la garantie
qu'on vient d'effacer chez les autres. Restaurer la base entière à
l'instant d'avant effacerait aussi ce contrat, et tout ce qui s'est passé
depuis. Ce qu'on veut, c'est **les lignes perdues, et seulement elles**.

L'erreur ne passe pas par le domaine : aucun événement n'est publié, et
Sinistres garde ses couvertures telles qu'elles étaient. Les deux
contextes sont en désaccord tant que la base de Contrats n'est pas
réparée.

## Restaurer à côté

Le script [`restaurer.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/restaurer.sh)
crée un pod `postgres-restauree`, à côté de l'instance qui tourne. Il part
de la dernière sauvegarde de base prise avant l'instant visé, la décompresse
dans un volume temporaire, et démarre PostgreSQL en mode restauration :

```conf
restore_command = 'cp /archives/wal/%f %p'  # lire un segment archivé
recovery_target_time = '…'                  # l'instant d'avant l'erreur
recovery_target_action = 'promote'          # puis s'ouvrir en écriture
archive_mode = off
```

PostgreSQL rejoue les segments archivés, s'arrête avant la première
transaction validée après l'instant visé, puis s'ouvre en écriture. Il lit
les archives sans les écrire : la restauration ouvre une nouvelle ligne
temporelle (*timeline*), qui ne doit pas se mêler aux journaux de
l'instance qui tourne.

Avant de restaurer, la démonstration force la copie du segment en cours
(`pg_switch_wal()`) : la transaction fautive doit être dans les archives
pour que PostgreSQL sache où s'arrêter. Sans elle, il refuse de
s'ouvrir : « *recovery ended before configured recovery target was
reached* », plutôt que de rendre un état qui n'est pas celui demandé.

```text
== Restaurer à côté, à l'instant d'avant
  sauvegarde de base : 20261223T122136Z
  recovery stopping before commit of transaction 2575, time 2026-12-23 12:21:43.122765+00
  redo done at 0/14012C98 system usage: CPU: user: 0.00 s, system: 0.00 s, elapsed: 0.05 s
  last completed transaction was at log time 2026-12-23 12:21:38.535047+00
  durée de la restauration           : 3 s
  dans l'instance restaurée          : 14
  H-28503261, dans cette instance    : absent
```

La transaction 2575 est le `DELETE` : PostgreSQL s'arrête juste avant elle.
L'instance restaurée a les 14 garanties, et pas le contrat souscrit après.

Trouver l'instant est souvent le plus long. Ici, la démonstration l'a
noté. Dans un incident réel, on le cherche dans les journaux de
l'application ou de PostgreSQL, ou dans les journaux archivés eux-mêmes
(`pg_waldump` liste chaque transaction avec son heure). On peut aussi
viser une transaction précise (`recovery_target_xid`) plutôt qu'une heure.

## Reprendre les lignes perdues

Reste à copier les lignes de l'instance restaurée vers celle qui tourne,
sans écraser ce qui a changé depuis :

```sql
CREATE TEMP TABLE perdues (LIKE garanties);
COPY perdues FROM STDIN;      -- les garanties de l'instance restaurée
INSERT INTO garanties SELECT p.* FROM perdues p JOIN contrats c USING (numero)
  ON CONFLICT (numero, nature) DO NOTHING;
```

```text
== Reprendre les lignes perdues, et seulement elles
  garanties dommages électriques     : 15
  H-28503261                         : 3 garanties, gardées
  lu par l'API                       : 200, incendie, catastrophe-naturelle, dommages-electriques
```

Les 14 garanties sont revenues, et le contrat du matin a gardé la sienne.
La jointure écarte une garantie dont le contrat aurait disparu depuis ;
`ON CONFLICT` ne remplace pas une ligne réécrite depuis. Ces deux règles
sont propres à ce cas : chaque réparation demande de se demander ce qui a
pu changer, légitimement, depuis l'erreur. Une garantie retirée à bon
droit entre l'erreur et la réparation reviendrait ici ; seul le métier
sait si c'est possible.

> [!NOTE]
> La réparation passe, comme l'erreur, à côté du domaine : aucun
> événement, aucune trace dans l'historique du contrat. C'est ce qui la
> rend sûre ici (les lignes reviennent telles qu'elles étaient, et
> Sinistres ne les avait jamais perdues). Une réparation qui change le
> sens des données passerait par les cas d'usage, pour que les autres
> contextes l'apprennent.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
