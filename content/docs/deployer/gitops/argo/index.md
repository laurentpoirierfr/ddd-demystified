---
title: "VIII.11.1 Le cluster suit le dépôt"
weight: 1
---

# VIII.11.1 Le cluster suit le dépôt

## Ce que deployer.sh laisse au poste

Depuis le chapitre VIII.2, le système se déploie par un script,
[`deployer.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/deployer.sh),
lancé depuis un poste qui a les droits d'administration du cluster. Le
geste marche ; il laisse trois questions sans réponse :

- **qu'est-ce qui tourne ?** Ce que le dernier poste a appliqué, depuis sa
  copie des manifestes, commitée ou non ;
- **qui a changé quoi ?** Un `kubectl scale` ou un `kubectl edit` ne
  laisse de trace que dans le journal d'audit du cluster, s'il est
  activé ;
- **qui a les clés ?** Chaque poste qui déploie garde un accès
  d'administration au cluster.

## GitOps : le dépôt décrit, le cluster suit

**GitOps** retourne le geste. L'état voulu du système est décrit dans un
dépôt git, et un agent qui tourne *dans* le cluster lit ce dépôt et y
ramène le cluster, sans fin. Les principes d'[OpenGitOps](https://opengitops.dev/)
tiennent en quatre mots :

| Principe | Ce qu'il veut dire ici |
|---|---|
| Déclaratif | les manifestes Kustomize du livre, pas un script de commandes |
| Versionné | l'état voulu est un commit : il a un auteur, une date, un message |
| Tiré | l'agent du cluster lit le dépôt ; aucun poste ne pousse dans le cluster |
| Réconcilié sans fin | un écart, d'où qu'il vienne, est défait |

Le troisième principe répond à la question des clés : déployer, c'est
pousser un commit ; seul l'agent du cluster a besoin de droits sur lui.

L'agent est ici **Argo CD** (version 3.6.7), le plus répandu avec Flux. Il
compare l'état voulu, lu dans le dépôt, à l'état réel, lu dans l'API de
Kubernetes, et affiche deux verdicts :

- la **synchronisation** : `Synced` si le cluster est conforme au commit
  lu, `OutOfSync` sinon ;
- la **santé** : `Healthy`, `Progressing` (un déploiement en cours),
  `Degraded` (un objet en échec), selon des règles propres à chaque sorte
  d'objet.

## L'outillage du chapitre

Un vrai système a son dépôt de déploiement sur la forge de l'entreprise
(GitLab, GitHub). Le cluster du livre a la sienne, **Gitea**, dans l'espace
de noms `forge`, pour que tout se rejoue sans compte extérieur.
[`installer.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/installer.sh)
installe la forge, Argo CD par son manifeste publié, et le contrôleur de
Sealed Secrets de la page suivante.
[`depot.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/depot.sh)
publie dans le dépôt `livre/deploiement` la base, les composants et une
variante propre à GitOps,
[`overlays/gitops`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/overlays/gitops/kustomization.yaml).

L'application Argo CD dit quoi lire, et où le déployer
([`application.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/application.yaml)) :

```yaml
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: assurance
  namespace: argocd
spec:
  project: default
  source:
    repoURL: http://gitea.forge.svc:3000/livre/deploiement.git
    targetRevision: main
    path: overlays/gitops
  destination:
    server: https://kubernetes.default.svc
    namespace: assurance
  syncPolicy:
    automated: {prune: true, selfHeal: true}
    syncOptions: [ServerSideApply=true]
```

`automated` applique chaque commit de `main` ; `prune` retire du cluster ce
qui a quitté le dépôt ; `selfHeal` défait un changement fait à la main dans
le cluster.

## Un dépôt où rien n'est ignoré

La variante minikube génère ses Secrets depuis des fichiers du poste que
git ignore (chapitre VIII.2). Un dépôt de déploiement n'a pas de fichiers
ignorés : ce qui n'y est pas commité n'existe pas pour Argo CD. La variante
gitops est donc la variante minikube sans son `secretGenerator`. Le realm
de Keycloak, lui, porte les secrets de ses clients en clair : `depot.sh`
le publie avec des renvois à l'environnement à la place (page
[VIII.11.2](../secrets/)).

Un Job pose une difficulté de plus : il ne se modifie pas une fois créé.
`deployer.sh` supprime celui des comptes de Redpanda avant de le
réappliquer ; sous Argo CD, il devient un *hook* de synchronisation,
recréé à chaque passage (il est idempotent) :

```yaml
patches:
  - target: {kind: Job, name: redpanda-comptes}
    patch: |
      - op: add
        path: /metadata/annotations
        value:
          argocd.argoproj.io/hook: Sync
          argocd.argoproj.io/hook-delete-policy: BeforeHookCreation
```

La démonstration, [`demo.sh`](demo.sh), part d'un dépôt vide, publie les
manifestes et crée l'application :

```text
  le dépôt de la forge               : 48 fichiers, commit a31f836
  Secrets dans le dépôt              : 0
  Argo CD                            : Synced, Progressing, commit a31f836
  pods sans leur configuration       : 13
  pourquoi                           : secret "coffre-comptes" not found
```

Argo CD a tout appliqué, et dit vrai : le cluster est conforme au dépôt.
Mais treize pods attendent un Secret que personne n'a créé.

## Les Secrets, à la main

Faute de mieux, les Secrets se créent hors de git, sous leurs noms simples,
depuis les fichiers du poste :

```text
  Secrets créés                      : 23
  Argo CD                            : Synced, Healthy, commit a31f836
  en mauvaise santé                  : aucun
  le menu                            : 200
```

Les pods en attente ont démarré d'eux-mêmes : le kubelet réessaie tant que
le Secret manque. Argo CD, lui, recalcule la santé à son propre rythme,
après les objets : la démonstration attend qu'il dise `Healthy`. Avant les
corrections du chapitre, il restait `Degraded` pour une raison sans
rapport : une sauvegarde de la nuit, lancée par le CronJob au redémarrage
du cluster avant que PostgreSQL réponde, avait échoué, et un CronJob dont
la dernière exécution a échoué est en mauvaise santé. Les deux CronJobs de
sauvegarde attendent maintenant leur base avant de commencer.

Ce geste à la main est exactement ce que GitOps voulait retirer : la page
suivante le remplace.

## Un changement par git

Passer le menu de deux à trois pods, c'est maintenant un commit :

```text
  commit                             : 53a1018
  Argo CD                            : Synced, Progressing, commit 53a1018
  pods de menu                       : 3, 9 s après le push
```

Argo CD relit le dépôt toutes les trois minutes ; la démonstration lui
demande de le relire tout de suite (l'annotation `argocd.argoproj.io/refresh`),
comme le ferait un *webhook* de la forge à chaque push.

## Un changement à la main

Un `kubectl scale` sur le cluster crée un écart entre le dépôt et le
cluster. `selfHeal` le défait :

```text
  aussitôt                           : 1 pod(s) demandé(s)
  Argo CD le défait                  : 3 pods demandés, après 0,6 s
```

L'écart n'a duré que le temps qu'Argo CD le voie : il suit les objets du
cluster en continu, et n'attend pas sa relecture du dépôt. D'une exécution
à l'autre, ce délai a varié, d'une fraction de seconde à plusieurs
secondes. Pour changer le nombre de
pods, il faut passer par le dépôt ; un autoscaler (chapitre VIII.9) se
déclare, lui, dans le dépôt, et Argo CD ignore alors le champ `replicas`
qu'il pilote.

## Un mauvais commit

Un commit peut être faux. Ici, une version d'image qui n'existe pas :

```text
  commit                             : 2d3b16c
  Argo CD                            : Synced, Progressing, commit 2d3b16c
  le nouveau pod de menu             : Init:ImagePullBackOff
  les anciens pods                   : 3 en service
  le menu                            : 200
  git revert                         : 2a5723d
  Argo CD                            : Synced, Healthy, commit 2a5723d
```

Le déploiement progressif de Kubernetes (chapitre VIII.2) a gardé les
anciens pods tant que le nouveau n'était pas prêt : le menu a continué de
répondre. Revenir en arrière, c'est un `git revert`, un commit de plus, et
non un geste sur le cluster.

## L'historique

```text
  2a5723d Revert "Le menu en 9.9.9"
  2d3b16c Le menu en 9.9.9
  53a1018 Trois pods de menu
  a31f836 Les manifestes du livre
```

Le dépôt répond aux trois questions du début : ce qui tourne est le dernier
commit ; qui a changé quoi, son historique ; et seul Argo CD, dans le
cluster, a les droits de déployer.

Chaque démonstration du chapitre rend ensuite le cluster à `deployer.sh` :
l'application est supprimée sans toucher aux objets, puis le script
réapplique la variante minikube. Argo CD pose un finaliseur sur ses hooks ;
l'application partie, plus personne ne l'ôte, et la suppression du Job des
comptes de Redpanda attendait sans fin. La démonstration le retire.

La sortie complète est dans [`resultats.txt`](resultats.txt).
