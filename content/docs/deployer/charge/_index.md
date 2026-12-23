---
title: "VIII.9 Tenir la charge"
bookCollapseSection: true
weight: 9
---

# Chapitre VIII.9 — Tenir la charge

Une tempête traverse la région dans la nuit. Au matin, des milliers
d'assurés déclarent un sinistre par l'espace assuré, tous en même temps.
C'est le jour où le service compte le plus, et celui où il risque le plus
de tomber.

Ce chapitre fait tomber le système, pour de vrai, dans le cluster : une
charge croissante de déclarations, jusqu'à ce que quelque chose cède. Il
cherche ce qui a cédé, le corrige, et recommence, jusqu'à la limite de la
machine. Puis il décide de ce que fait le système au-delà de cette limite.

## Le fil rouge : la tempête

| Question | Ce qui la rend difficile |
|---|---|
| Combien de déclarations par seconde le système tient-il ? | près de la saturation, les moyennes mentent : il faut des centiles |
| Pourquoi cède-t-il ? | le goulot n'est pas toujours là où l'on ajoute des pods |
| Des pods en plus suffisent-ils ? | chacun réclame de la mémoire, du processeur, des connexions à la base |
| Et au-delà de la capacité ? | une file qui grossit fait attendre tout le monde, puis expirer |

## Résultats clés

Les démonstrations tournent dans le cluster du livre : un seul nœud
minikube de seize cœurs, partagés entre k6, Traefik, les services et
PostgreSQL. Les débits varient d'un passage à l'autre, jusqu'à un tiers près
de la saturation ; les goulots, eux, se retrouvent à chaque fois.

| Mesure | Résultat |
|---|---|
| Sinistres 1.1.0, 2 pods d'API | décroche vers 200 déclarations par seconde : chaque geste attend la tête de la chaîne d'audit |
| Les mêmes, avec 4 pods d'API | pas une déclaration de plus par seconde |
| Sinistres 1.2.0, la chaîne scellée par lots | plus de 1 000 par seconde avec les mêmes 2 pods |
| L'autoscaler | deux minutes pour réagir ; le BFF, resté à 2 pods, tué faute de mémoire |
| 8 pods d'API sans PgBouncer | 99 connexions sur 100, et PostgreSQL qui en refuse |
| Avec PgBouncer | plus aucun refus, l'attente déplacée à sa porte |
| 2 400 déclarations par seconde, sans puis avec un plafond d'appels en cours | 21 666 servies en 30 s, puis 42 307, en 115 ms au 95e centile |
| Vider le nœud | la seconde éviction refusée tant que la première n'est pas remplacée |

![Le chemin d'une déclaration : Traefik, le BFF, l'API Sinistres, PgBouncer, PostgreSQL ; ce qui a cédé, dans l'ordre, et la réponse à chaque fois](chemin.svg)

## Plan du chapitre

1. [Mesurer avant de régler](mesure/) : k6 dans le cluster, une charge
   en modèle ouvert ; le plateau du débit, et le verrou qui l'explique.
2. [Monter en charge](echelle/) : la chaîne d'audit scellée par lots,
   l'autoscaler, le BFF qui tombe, PgBouncer ; et la machine pleine.
3. [Refuser plutôt que tomber](limites/) : la limite par session, le
   plafond d'appels en cours, et le budget de perturbation.
