---
title: "VIII.7 Faire évoluer le domaine"
bookCollapseSection: true
weight: 7
---

# Chapitre VIII.7 — Faire évoluer le domaine

Le système tourne. Mme Martin a un contrat, des sinistres se déclarent, des
règlements partent. Puis l'assureur lance une garantie nouvelle, et le
domaine change : une nature de dommage de plus, et une règle de calcul que
les contrats n'avaient pas. Le modèle du livre a été pensé pour changer.
Reste à le changer *pendant qu'il tourne*, sans arrêt de service, alors
que deux contextes, un journal d'événements et une base de données en
gardent l'ancienne forme.

Ce chapitre fait ce changement pour de vrai, dans le cluster, et compte ce
qu'il coûte : les appels refusés, les messages mis de côté, les données
perdues sans bruit.

## Le fil rouge : les dommages électriques

L'assureur propose une garantie **dommages électriques** : les appareils
abîmés par une surtension ou la foudre. Elle étend la garantie incendie,
et elle apporte une notion que le livre n'avait pas : la **vétusté**. Un
téléviseur de six ans n'est pas remboursé au prix du neuf ; une part des
dommages, ici 30 %, est retirée avant la franchise.

| Question | Ce qui la rend difficile |
|---|---|
| Qui doit apprendre la nouvelle nature ? | Contrats la vend, Sinistres la déclare, l'écran l'affiche : trois listes |
| Comment publier la vétusté ? | un lecteur qui l'ignorerait rembourserait au prix du neuf, sans erreur |
| Dans quel ordre déployer ? | pendant le déploiement, l'ancienne et la nouvelle version tournent ensemble |
| Et la base ? | la migration passe pendant que l'ancienne version la lit encore |

## Résultats clés

Les démonstrations tournent dans le cluster du livre (minikube 1.39,
Kubernetes 1.37), entre la version 1.0.0 du système (celle du chapitre
VIII.6) et la version 1.1.0 (la nouvelle garantie). La charge est faite de
quatre boucles d'appels à l'API Contrats, par Traefik, sur une seule
machine ; les nombres d'appels varient d'un passage à l'autre, pas les
erreurs.

| Mesure | Résultat |
|---|---|
| La nouvelle garantie, souscrite ou déclarée auprès de la 1.0.0 | 422 : la nature n'est pas dans la liste |
| L'expertise d'un sinistre électrique, 1 200 € de dommages | 690 € : 30 % de vétusté, puis 150 € de franchise |
| L'événement v2, reçu par un Sinistres 1.0.0 | refusé (version inconnue), rangé dans la DLQ, rejoué ensuite |
| Contrats 1.0.0 → 1.1.0 sous charge, migration comprise | 0 erreur |
| Redémarrer les pods sans pause avant l'arrêt | des 502 et des appels expirés, à chaque fois |
| Revenir à la 1.0.0 après la migration | le pod ne démarre pas ; les pods 1.1.0 servent toujours |
| Renommer une colonne pendant que la version courante tourne | plus d'un appel sur deux en erreur 500 |
| Un pod 1.0.0 qui modifie un contrat de la 1.1.0 | la vétusté perdue, et les deux contextes en désaccord |

![L'ordre de déploiement : le lecteur d'abord, puis le producteur et sa migration additive ; ce qui retire vient plus tard](ordre.svg)

## Plan du chapitre

1. [Une nouvelle garantie](garantie/) : une valeur de plus dans le langage
   publié, les listes qui la refusent, et le bon ordre de déploiement.
2. [Versionner les événements](versions/) : un champ nouveau qui change le
   sens, la v2 à côté de la v1, et ce que coûte le mauvais ordre.
3. [Migrer sans interruption](migration/) : la migration qui ajoute, la
   pause avant l'arrêt, et trois façons d'interrompre le service.
