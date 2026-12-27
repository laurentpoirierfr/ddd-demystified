---
title: "VIII.11 Déployer depuis git"
bookCollapseSection: true
weight: 11
---

# Chapitre VIII.11 — Déployer depuis git

Depuis le chapitre VIII.2, le système se déploie par `deployer.sh`, lancé
depuis un poste qui a les droits d'administration du cluster. Ce qui tourne
est ce que le dernier poste a appliqué ; un `kubectl scale` ne laisse pas
de trace ; les secrets viennent de fichiers que git ignore ; et une image
est désignée par un tag, qui peut changer de contenu.

Ce chapitre fait suivre au cluster un dépôt git : Argo CD le tire et y
ramène le cluster sans fin, les secrets y entrent scellés, et les images y
sont désignées par leur digest, signées, vérifiées par Kyverno avant de
s'exécuter. Tout tourne dans le cluster du livre : la forge, le registre et
les contrôleurs.

## Le fil rouge : le dépôt de déploiement

| Question | Avec deployer.sh | Ce qui le rend difficile |
|---|---|---|
| Qu'est-ce qui tourne ? | ce que le dernier poste a appliqué | un dépôt où rien n'est ignoré |
| Qui a changé quoi ? | le journal d'audit, s'il existe | les gestes faits à la main dans le cluster |
| Où sont les secrets ? | dans des fichiers du poste | les mettre dans git sans les livrer |
| Quelle image tourne ? | celle qui porte le tag aujourd'hui | désigner, signer et vérifier |

## Résultats clés

Les démonstrations tournent dans le cluster du livre (minikube, Kubernetes
1.37, un nœud), avec Argo CD 3.6.7, Sealed Secrets 0.41.2, cosign 3.1.7 et
Kyverno 1.20.0. Les deux CronJobs de sauvegarde attendent maintenant leur
base : lancées au redémarrage du cluster avant PostgreSQL, elles échouaient,
et Argo CD jugeait le système en mauvaise santé.

| Mesure | Résultat |
|---|---|
| Le dépôt sans les secrets | Synced, mais 13 pods sans leur configuration |
| Trois pods de menu, par un commit | en place 9 s après le push |
| Un `kubectl scale --replicas=1` | défait par Argo CD en 0,6 s |
| Une image qui n'existe pas | les anciens pods servent, le menu répond ; un `git revert` répare |
| 23 Secrets scellés dans le dépôt | 0 secret du poste en clair ; les 5 secrets de clients du realm, remplacés par des renvois |
| Un fichier scellé recopié sous un autre nom | « no key could decrypt secret » |
| La clé du contrôleur perdue | 23 SealedSecrets illisibles sur 23 ; tout revient avec sa sauvegarde |
| Une image du registre non signée, ou par son tag | refusée par Kyverno dès la comparaison d'Argo CD ; rien n'est appliqué |
| Une image chargée sur le nœud, hors registre | admise : hors du champ de la politique |

![Déployer depuis git : le poste pousse les manifestes, les secrets scellés et les images signées ; dans le cluster, Argo CD tire le dépôt, Sealed Secrets déchiffre, Kyverno vérifie les signatures](gitops.svg)

## Plan du chapitre

1. [Le cluster suit le dépôt](argo/) : GitOps et Argo CD, un dépôt où rien
   n'est ignoré, un changement par git, un changement à la main, un mauvais
   commit.
2. [Des secrets dans le dépôt](secrets/) : Sealed Secrets, le realm oublié,
   un fichier qui ne se recopie pas, la clé perdue et restaurée.
3. [Des images signées](signees/) : un registre, cosign et Kyverno, les
   images désignées par digest, ce que la politique refuse et ce qu'elle ne
   voit pas.
