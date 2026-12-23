---
title: "VIII.8.2 Mesurer la perte"
weight: 2
---

# VIII.8.2 Mesurer la perte

## Le disque perdu

L'archivage copie le journal par segments, au plus tard toutes les 60
secondes. Ce qui a été écrit depuis la dernière copie n'existe que sur le
disque de l'instance. Si ce disque est perdu, ces écritures le sont
aussi, même si le client a reçu sa confirmation.

La démonstration, [`demo.sh`](demo.sh), le mesure. Après la sauvegarde de
la nuit, une boucle souscrit des contrats par l'API, l'un après l'autre,
pendant 150 secondes, et note chaque numéro et le code rendu au client.
Puis le disque est « perdu » : on restaure tout ce que les archives
contiennent, **sans** les segments archivés après cet instant, qu'un vrai
disque perdu n'aurait jamais livrés (`restaurer.sh` ne lit que les
segments copiés avant l'heure donnée par `ARCHIVES_AVANT`). On compare
ensuite ce que le client a reçu à ce que la base restaurée contient.

```text
== Le jour : des souscriptions, sans arrêt
  souscriptions confirmées (201)     : 4539, en 150 s
  dernier journal archivé            : 34 s avant la perte

== Le disque est perdu : restaurer tout ce que les archives contiennent
  sauvegarde de base : 20261223T122600Z
  redo done at 0/1D8DC068 system usage: CPU: user: 0.08 s, system: 0.01 s, elapsed: 0.16 s
  last completed transaction was at log time 2026-12-23 12:28:01.295982+00
  durée de la restauration           : 2 s
  confirmées et restaurées           : 3458
  confirmées et perdues              : 1081
  perdues depuis                     : 34 s avant la perte
```

Les 34 dernières secondes sont perdues : 1 081 contrats confirmés à leurs
clients, qui n'existent plus. Le dernier segment archivé datait de 34
secondes ; avec un archivage toutes les 60 secondes, la perte va de zéro
à une minute selon l'instant de la panne. C'est le RPO de cette
installation, et il se lit dans la configuration : `archive_timeout`.

La durée, elle, est petite parce que la base l'est : une sauvegarde de
base de quelques Mio, et deux minutes de journaux depuis elle. Elle
croît avec la taille de la base et avec le volume de journaux à rejouer
depuis la dernière sauvegarde de base : c'est ce qui fixe la fréquence de
celle-ci. À cette durée s'ajoute la bascule, que la démonstration ne fait
pas : pointer les services vers l'instance restaurée, ou remettre ses
fichiers sur un nouveau volume.

## Ce que le reste du système en sait

La base de Contrats a perdu ces contrats. Le reste du système, lui, les a
vus passer :

```text
== Ce que le reste du système en sait
  perdues, dans le journal contrats  : 1081
  perdues, connues de Sinistres      : 1081, dans l'instance perdue
  perdues, dans Sinistres restauré   : 0
```

Le journal `contrats` est chez Redpanda, sur d'autres disques : il garde
les 1 081 faits `contrat.souscrit`. Sinistres les avait consommés, mais sa
base est dans la même instance PostgreSQL : restaurée, elle les a perdus
aussi.

Et c'est là que la reprise devient un problème de domaine. Les groupes de
consommateurs de Sinistres (`couvertures`, `tableau`, `delais-expertise`)
gardent leurs positions chez Redpanda, pas dans sa base : ils ont déjà lu
ces messages, et ne les reliront pas. Une base restaurée
à l'instant P, un consommateur qui reprend après P + 34 s : les couvertures
de ces 1 081 contrats manqueraient pour toujours, sans erreur. Il faut
**replacer les consommateurs** avant de les redémarrer, à l'instant de la
dernière transaction restaurée, moins une marge :

```bash
# la dernière transaction restaurée : 12:28:01 ; une minute de marge
rpk group seek couvertures --topics contrats --to "$(date -d '2026-12-23 12:27:01Z' +%s)"
```

Il relit alors des messages déjà traités avant P : la boîte de réception
(page [V.4.3](../../../backend/integration/idempotence/)), restaurée avec la base, les reconnaît à leur `ce_id` et
les écarte. Les messages perdus, eux, sont traités de nouveau. Rejouer
trop tôt ne coûte rien ; rejouer trop tard perd des faits. L'idempotence
des consommateurs est ce qui rend une restauration possible.

Contrats, lui, est la source de ces faits. Ses contrats perdus sont dans
le journal, mais Contrats n'est pas construit à partir de ses événements
(pas d'*event sourcing*, page [V.6.3](../../../backend/cqrs/reconstruire/)) : il ne sait pas se reconstruire en les relisant. Ce sont
les autres contextes qui savent ce qu'il a oublié. Trois réponses, de la
moins chère à la plus chère :

- **comparer et prévenir** : la liste des contrats présents dans le
  journal et absents de la base, pour les ressaisir avec les clients ;
- **réduire la fenêtre** : un `archive_timeout` plus court (des segments
  presque vides, plus de place), ou mieux, l'archivage en continu
  (`pg_receivewal`, qui reçoit le journal au fil de l'eau) ;
- **ne plus dépendre d'un disque** : une réplique sur une autre machine,
  qui reçoit le journal en continu. En réplication **synchrone**, le client
  n'a sa confirmation qu'une fois la transaction écrite sur la réplique :
  la perte tombe à zéro, au prix d'un aller-retour par transaction.

> [!NOTE]
> En production sur Kubernetes, ce travail est celui d'un opérateur :
> CloudNativePG, par exemple, gère les répliques, l'archivage continu vers
> un stockage objet, les sauvegardes de base, la bascule automatique et la
> restauration à un instant, déclarés dans une ressource `Cluster`. Le
> livre a monté le mécanisme à la main pour le voir ; l'opérateur le rend
> exploitable. Les mesures de cette page restent à refaire avec lui :
> c'est l'exercice de restauration, à faire régulièrement.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
