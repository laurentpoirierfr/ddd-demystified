---
title: "VIII.9.1 Mesurer avant de régler"
weight: 1
---

# VIII.9.1 Mesurer avant de régler

## La tempête

Une nuit de décembre, une tempête traverse la région. Au matin, des
milliers d'assurés ouvrent l'espace assuré et déclarent un sinistre, tous
en même temps. C'est le pic de charge d'un assureur : rare, prévisible
dans sa forme, et le pire moment pour que le service tombe.

Avant de régler quoi que ce soit (des pods en plus, des connexions, des
limites), on mesure : jusqu'où le système tient, et **ce qui cède en
premier**. Régler sans mesurer, c'est ajouter des pods à un système dont
le goulot n'est pas dans les pods.

## Le banc de charge

La charge vient de [k6](https://k6.io), lancé dans un pod du cluster : un
port-forward depuis le poste serait lui-même le goulot. Le scénario,
[`declarations.js`](../declarations.js), déclare des sinistres comme
l'écran le fait : un `POST` à l'espace assuré, avec un cookie de session,
l'en-tête `Origin` et une clé d'idempotence, par Traefik, le BFF, le
sidecar et l'API Sinistres. Les sessions sont de vraies sessions,
ouvertes par la connexion à Keycloak (fonction `session` de
[`charge.sh`](../charge.sh)).

```js
scenarios: {
  tempete: {
    executor: 'constant-arrival-rate',
    rate: Number(__ENV.DEBIT),
    timeUnit: '1s',
    duration: __ENV.DUREE || '30s',
    preAllocatedVUs: 50,
    maxVUs: 1000,
  },
},
```

Le modèle est **ouvert** : les déclarations arrivent au débit demandé, que
le système suive ou non. Un modèle fermé (N utilisateurs qui attendent
chaque réponse avant la suivante) ralentirait avec le système, et ne
verrait jamais la saturation : les clients d'une tempête ne savent pas
que les autres déclarent en même temps. Quand le système ne suit plus, k6
manque d'utilisateurs virtuels pour tenir le débit, et compte les
déclarations **abandonnées**.

Ce que la mesure dit : le débit obtenu, les durées (médiane, 95e et 99e
centiles) et les codes de réponse ; 0 est une déclaration sans réponse en
10 secondes. La moyenne ne dit rien d'utile ici : un système qui répond
en 10 ms à 95 % des clients et en 10 s aux autres a une moyenne
acceptable et des clients perdus.

## Où le système cède

La démonstration, [`demo.sh`](demo.sh), monte le débit palier par palier,
30 secondes chacun, contre Sinistres 1.1.0 et ses 2 pods d'API :

```text
== 50 déclarations par seconde
  demandé 50/s, obtenu 50/s, abandonnées 0
  durée p50 13 ms, p95 20 ms, p99 21 ms
  codes : 201 × 1500

== 100 déclarations par seconde
  demandé 100/s, obtenu 100/s, abandonnées 0
  durée p50 8 ms, p95 19 ms, p99 59 ms
  codes : 201 × 3001

== 200 déclarations par seconde
  demandé 200/s, obtenu 190/s, abandonnées 285
  durée p50 23 ms, p95 1765 ms, p99 2306 ms
  codes : 201 × 5716

== 400 déclarations par seconde
  demandé 400/s, obtenu 212/s, abandonnées 3627
  durée p50 1142 ms, p95 10000 ms, p99 10001 ms
  codes : 0 × 1001, 201 × 7367, 504 × 6

== 800 déclarations par seconde
  demandé 800/s, obtenu 362/s, abandonnées 9629
  durée p50 1816 ms, p95 10000 ms, p99 10001 ms
  codes : 0 × 949, 201 × 13407, 504 × 15
```

Jusqu'à 100 déclarations par seconde, tout va bien : 20 ms au 95e
centile. À 200, la médiane tient encore, mais un client sur vingt attend
près de deux secondes. À 400, le système ne fait pas mieux qu'à 200 : le
débit obtenu plafonne autour de 200 par seconde, et ce qui dépasse
attend, puis expire. Au-delà, le débit obtenu ne monte plus, et les
durées s'envolent : c'est la forme d'une **file d'attente** devant un
point de passage unique.

## Ce qui cède

Pendant le palier à 800, la démonstration regarde ce que font les
connexions de Sinistres à PostgreSQL, et ce que consomment les pods :

```text
== À 800 par seconde : ce que font les connexions de Sinistres
  15 Lock:tuple TeteAudit
  3 Lock:transactionid TeteAudit
  1 Client:ClientRead DossierDuTableau
  postgres-0                         : 813m de processeur
  sinistres-api                      : 493m de processeur
  sinistres-api                      : 528m de processeur
```

Les connexions ne travaillent pas : elles **attendent un verrou**, toutes
sur la même requête, `TeteAudit`. Et les processeurs sont loin d'être
pleins. Le goulot n'est ni le code, ni la machine : c'est une décision de
conception.

Au chapitre VII.4, le journal d'audit de Sinistres est devenu une chaîne :
chaque entrée porte l'empreinte de la précédente, si bien qu'on ne peut
ni modifier, ni retirer, ni insérer une entrée sans casser la suite. Pour
enchaîner, chaque geste verrouille la tête de la chaîne (une seule ligne,
`audit_tete`) jusqu'à la fin de sa transaction, écriture du journal de
PostgreSQL sur disque comprise. Deux déclarations ne peuvent donc pas
s'enregistrer en même temps, **dans tout le système** : chacune attend la
fin de la précédente. Quelques millisecondes par transaction, c'est
quelques centaines de déclarations par seconde au plus, quel que soit le
nombre de pods.

C'est la vérification qui manquait :

```text
== Deux fois plus de pods d'API
  Sinistres                          : 4 pods d'API
  demandé 800/s, obtenu 264/s, abandonnées 15048
  durée p50 1956 ms, p95 9512 ms, p99 10001 ms
  codes : 0 × 190, 201 × 8761, 504 × 2
```

Deux fois plus de pods d'API, et pas une déclaration de plus par seconde.
Les pods en plus ne font qu'allonger la file devant le même verrou.

## Un invariant global est un goulot global

Le chapitre [IV.2](../../../modeliser/agregats/) l'a posé : un agrégat est la frontière de
cohérence, et ce qui doit être cohérent à chaque instant doit tenir dans
un agrégat. La chaîne d'audit, telle que VII.4 l'a écrite, est un
invariant **global** (« chaque entrée suit la précédente, dans tout le
système, à chaque transaction ») : elle fait de tout le système un seul
agrégat, le temps d'une écriture.

Deux sorties sont possibles :

- **découper l'invariant** : une chaîne par dossier, par exemple, au lieu
  d'une chaîne pour tout le système. Deux dossiers ne s'attendent plus ;
  la preuve porte sur chaque dossier, et il faut une ancre commune pour
  qu'on ne puisse pas retirer un dossier entier ;
- **différer l'invariant** : le geste inscrit son entrée sans verrou, dans
  sa transaction, et un scelleur l'enchaîne peu après, par lots. La
  chaîne reste unique, mais une entrée n'y est protégée qu'après son
  scellement, une fraction de seconde plus tard.

Le livre prend la seconde (page [VIII.9.2](../echelle/)) : la chaîne
unique, et sa vérification du chapitre VII.4, ne changent pas. La
cohérence immédiate devient une cohérence à terme, ce que le livre fait
depuis la partie V chaque fois qu'un invariant traverse des agrégats.

> [!NOTE]
> Les nombres de ces pages dépendent de la machine : un seul nœud
> minikube, seize cœurs partagés entre le cluster, k6 et PostgreSQL. Ils
> varient d'un passage à l'autre, surtout près de la saturation. Ce qui ne
> varie pas, c'est la forme : le plateau du débit, et le verrou qui
> l'explique.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
