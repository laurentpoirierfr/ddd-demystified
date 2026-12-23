---
title: "VIII.9.2 Monter en charge"
weight: 2
---

# VIII.9.2 Monter en charge

## Sceller par lots

La page précédente a trouvé le goulot : chaque déclaration verrouille la
tête de la chaîne d'audit jusqu'à la fin de sa transaction. Sinistres
1.2.0 (le système passe en version 1.2.0) sépare les deux gestes :

- **inscrire** : la déclaration ajoute son entrée à une table d'attente,
  `audit_attente`, dans sa propre transaction et sans verrou. Le geste et
  son entrée restent inséparables : l'un n'est jamais validé sans l'autre ;
- **sceller** : le worker, toutes les 250 ms, prend les entrées en attente
  dans l'ordre d'arrivée, les enchaîne à la tête et les retire de
  l'attente, en une transaction. Un verrou par lot, et non par geste.

```go
// ScellerAudit enchaîne au plus max entrées en attente, dans l'ordre
// d'arrivée, en une transaction : la tête est verrouillée une fois par lot,
// et non une fois par geste.
func ScellerAudit(ctx context.Context, pool *pgxpool.Pool, max int32) (int, error) {
	// …
	tete, err := q.TeteAudit(ctx)                // SELECT … FOR UPDATE
	attente, err := q.AuditEnAttente(ctx, max)   // ORDER BY id LIMIT max
	for _, l := range attente {
		e.Sceller(seq, empreinte, l.Le)          // la même empreinte qu'au chapitre VII.4
		// … INSERT INTO audit
	}
	// … DELETE FROM audit_attente, UPDATE audit_tete, COMMIT
}
```

La chaîne est la même, et la commande `audit` du chapitre VII.4 la vérifie
sans changement ; lire le journal scelle d'abord ce qui attend. Le prix :
pendant une fraction de seconde, une entrée n'est pas encore protégée par
la chaîne. Un test, `TestAuditParLots`, fait inscrire 200 gestes
concurrents, dont 20 annulés, pendant que deux scelleurs travaillent : la
chaîne a les 180 autres, chacun une fois, et se vérifie.

La démonstration, [`demo.sh`](demo.sh), refait la tempête avec 2 pods
d'API, comme avant :

```text
== Le journal d'audit scellé par lots, 2 pods d'API, 2 pods de BFF
  Sinistres                          : 1.2.0, schéma 6
  20 LWLock:WALWrite commit
  2 Lock:transactionid AjouterAuCompteur
  1 IO:WalSync commit
  entrées en attente de scellement   : 203
  demandé 800/s, obtenu 665/s, abandonnées 1769
  durée p50 9 ms, p95 1425 ms, p99 1858 ms
  codes : 0 × 114, 201 × 22118
  en attente, après la tempête       : 0

  à 1600 par seconde
  demandé 1600/s, obtenu 1065/s, abandonnées 15037
  durée p50 576 ms, p95 1797 ms, p99 2400 ms
  codes : 201 × 32964
```

Plus de file devant `TeteAudit` : les connexions attendent maintenant
l'écriture du journal de PostgreSQL sur disque (`WALWrite`, `WalSync`),
le travail normal d'une base qui valide beaucoup de transactions. Quelques
centaines d'entrées attendent leur scellement pendant la tempête, aucune
après. Le débit obtenu dépasse largement les 200 par seconde de la 1.1.0.
Le compteur `AjouterAuCompteur` est celui du tableau de bord (chapitre
V.6) : une ligne par nature et par état, très disputée elle aussi, mais
dans le worker, hors du chemin de la déclaration. C'est le service que
rend une projection : sa contention ne ralentit pas l'écriture.

## L'autoscaler, et le maillon suivant

L'autoscaler (HorizontalPodAutoscaler, [`hpa.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/base/sinistres/hpa.yaml))
ajoute des pods d'API quand leur usage du processeur dépasse 70 % de ce
qu'ils demandent, entre 2 et 8 pods, en doublant au plus toutes les 15
secondes ; il ne retire des pods qu'après deux minutes de calme. Ses
mesures viennent de metrics-server, activé dans le profil minikube du
livre.

Deux réglages ont été nécessaires avant même de mesurer. La **demande de
processeur** de l'API était de 50m : l'autoscaler compte en pourcentage
de cette demande, et un premier essai voyait chaque pod à plus de
2 000 %. Elle est passée à 200m, plus proche de ce qu'un pod consomme. Et
le Deployment ne fixe plus `replicas` : chaque déploiement le remettrait à
sa valeur, contre l'avis de l'autoscaler.

```text
== L'autoscaler pour Sinistres ; le BFF et la base comme avant
  BFF, redémarrages avant            : 0 (aucun)
  à 0 s                              : Sinistres 2 pods (4 %), BFF 2 pods, fixe, connexions 19 sur 100
  à 15 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 30 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 45 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 60 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 75 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 90 s                             : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 105 s                            : Sinistres 2 pods ( %), BFF 2 pods, fixe, connexions 37 sur 100
  à 120 s                            : Sinistres 4 pods (1047 %), BFF 2 pods, fixe, connexions 57 sur 100
  demandé 1600/s, obtenu 1361/s, abandonnées 15103
  durée p50 32 ms, p95 873 ms, p99 1763 ms
  codes : 0 × 195, 201 × 170745, 500 × 7, 502 × 2796, 503 × 3165, 504 × 1
  BFF, redémarrages après            : 3 (OOMKilled)
  refus de PostgreSQL                : 0 « too many clients »
```

Deux choses. L'autoscaler a mis **deux minutes** à réagir : metrics-server
mesure toutes les 15 à 60 secondes, l'autoscaler décide toutes les 15
secondes, un pod démarre en quelques secondes de plus. Une tempête arrive
en quelques secondes. L'autoscaler suit une charge qui monte en minutes ;
pour un pic annoncé, on monte les pods à l'avance (un `minReplicas` plus
haut le matin d'une alerte météo), et pour l'imprévu, on protège l'entrée
(page [VIII.9.3](../limites/)).

Et pendant que Sinistres attendait des renforts, le **BFF est tombé** :
tué faute de mémoire (OOMKilled), trois fois. Il tient chaque déclaration
en mémoire le temps de l'appel à Sinistres, et des centaines à la fois ne
tenaient pas dans 128 Mio. Les 502 et 503 sont ses redémarrages. Rendre
un service extensible déplace le goulot vers le suivant sur le chemin.

## Le BFF, puis les connexions

Le BFF reçoit son autoscaler et 256 Mio :

```text
== Un autoscaler pour le BFF aussi, 256 Mio ; la base comme avant
  BFF, redémarrages avant            : 0 (aucun)
  à 0 s                              : Sinistres 2 pods (0 %), BFF 2 pods (1 %), connexions 20 sur 100
  à 15 s                             : Sinistres 2 pods (0 %), BFF 2 pods (1 %), connexions 39 sur 100
  à 30 s                             : Sinistres 2 pods (0 %), BFF 2 pods (1 %), connexions 39 sur 100
  à 45 s                             : Sinistres 2 pods (0 %), BFF 2 pods (1 %), connexions 39 sur 100
  à 60 s                             : Sinistres 4 pods (521 %), BFF 4 pods (280 %), connexions 50 sur 100
  à 75 s                             : Sinistres 8 pods (521 %), BFF 6 pods (280 %), connexions 62 sur 100
  à 90 s                             : Sinistres 8 pods (521 %), BFF 6 pods (280 %), connexions 93 sur 100
  à 105 s                            : Sinistres 8 pods (521 %), BFF 6 pods (280 %), connexions 98 sur 100
  à 120 s                            : Sinistres 8 pods (867 %), BFF 6 pods (404 %), connexions 99 sur 100
  demandé 1600/s, obtenu 1333/s, abandonnées 24377
  durée p50 234 ms, p95 1147 ms, p99 3439 ms
  codes : 0 × 566, 201 × 166790, 502 × 235, 504 × 29
  BFF, redémarrages après            : 0 (aucun)
  refus de PostgreSQL                : 226 « too many clients »
```

Le BFF tient. Mais les pods de Sinistres se multiplient, chacun avec un
pool de 10 connexions à PostgreSQL ; s'y ajoutent le worker, Contrats,
Keycloak. PostgreSQL en accepte 100 : le compteur monte à 99, et
PostgreSQL refuse les suivantes (« *too many clients* »). Les pods en
plus, censés aider, épuisent la ressource que tous partagent.

## PgBouncer

[PgBouncer](https://www.pgbouncer.org) se place entre l'API et
PostgreSQL, et met les connexions en commun : en mode **transaction**, une
connexion à PostgreSQL n'est prêtée que le temps d'une transaction, puis
rendue. Deux pods de PgBouncer, vingt connexions chacun vers PostgreSQL,
quel que soit le nombre de pods de l'API.

```conf
[databases]
sinistres = host=postgres port=5432 dbname=sinistres

[pgbouncer]
pool_mode = transaction
default_pool_size = 20
max_client_conn = 2000
max_prepared_statements = 200
```

Le mode transaction a ses règles : rien de ce qui dure plus qu'une
transaction (un verrou de session, `LISTEN`, un `SET` hors transaction)
ne peut passer par lui. Les migrations prennent un verrou de session
(golang-migrate) : elles restent en direct, comme le worker. Les requêtes
préparées de pgx passent depuis PgBouncer 1.21 (`max_prepared_statements`).
L'API reçoit l'adresse de PgBouncer par une variable à part,
`POSTGRES_URL_POOLEUR`.

```text
== Et PgBouncer devant PostgreSQL
  BFF, redémarrages avant            : 0 (aucun)
  à 0 s                              : Sinistres 2 pods (0 %), BFF 2 pods (1 %), connexions 19 sur 100
  à 15 s                             : Sinistres 2 pods (0 %), BFF 2 pods (3 %), connexions 54 sur 100
  à 30 s                             : Sinistres 2 pods (0 %), BFF 2 pods (3 %), connexions 54 sur 100
  à 45 s                             : Sinistres 2 pods (0 %), BFF 2 pods (3 %), connexions 54 sur 100
  à 60 s                             : Sinistres 2 pods (0 %), BFF 2 pods (3 %), connexions 54 sur 100
  à 75 s                             : Sinistres 4 pods (746 %), BFF 4 pods (424 %), connexions 61 sur 100
  à 90 s                             : Sinistres 8 pods (746 %), BFF 6 pods (424 %), connexions 67 sur 100
  à 105 s                            : Sinistres 8 pods (746 %), BFF 6 pods (424 %), connexions 74 sur 100
  à 120 s                            : Sinistres 8 pods (746 %), BFF 6 pods (424 %), connexions 74 sur 100
  demandé 1600/s, obtenu 1162/s, abandonnées 42191
  durée p50 638 ms, p95 1615 ms, p99 3373 ms
  codes : 0 × 311, 201 × 149475, 502 × 5, 504 × 11
  BFF, redémarrages après            : 0 (aucun)
  refus de PostgreSQL                : 0 « too many clients »
```

Plus aucun refus, et le nombre de connexions reste sous 75. Le débit,
lui, est plus bas : les déclarations attendent maintenant leur tour
**à la porte de PgBouncer**, au lieu d'être refusées par PostgreSQL.
PgBouncer ne crée pas de capacité ; il protège la base, et rend l'attente
réglable (`default_pool_size`).

Surtout, la machine est pleine : un seul nœud de seize cœurs, partagés
entre k6, Traefik, le BFF, l'API, PgBouncer, PostgreSQL et le reste. Au-delà
d'environ 1 300 déclarations par seconde, un pod de plus ne trouve pas de
processeur libre. Dans un vrai cluster, c'est l'autoscaler des **nœuds**
qui prendrait le relais, en minutes lui aussi.

```text
== Après la tempête
  4 minutes plus tard                : Sinistres 2 pods, BFF 2 pods
```

Quatre minutes après la tempête, l'autoscaler a rendu les pods : il
attend deux minutes de calme avant d'en retirer, au cas où une seconde
vague viendrait.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
