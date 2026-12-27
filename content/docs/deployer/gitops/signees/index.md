---
title: "VIII.11.3 Des images signées"
weight: 3
---

# VIII.11.3 Des images signées

## Ce que le dépôt ne dit pas

Le dépôt dit maintenant tout ce qui tourne, secrets compris, sauf une
chose : ce que contient une image. `localhost/ddd/menu:1.2.1` est un nom,
et un nom se réutilise. Une image reconstruite, ou poussée par quelqu'un
d'autre sous le même tag, change ce qui tourne sans changer une ligne du
dépôt. Depuis le chapitre VIII.1, le livre construit des images
reproductibles ; le chapitre [VIII.6.2](../../livraison/origine/) les a
signées et vérifiées à la main, en laissant de côté la vérification à
l'admission, faute de registre dans le cluster. Cette page la fait. Deux
mesures s'ajoutent :

- **désigner chaque image par son digest**, l'empreinte SHA-256 de son
  manifeste : une autre image a un autre digest, et le dépôt change avec
  elle ;
- **signer chaque image**, et refuser dans le cluster celles qui ne le
  sont pas : le digest dit *quelle* image, la signature dit *qui* l'a
  publiée.

## L'outillage

Jusqu'ici, `deployer.sh` chargeait les images directement dans le nœud. Une
signature se range à côté de l'image, dans un registre :
[`registre.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/registre.yaml)
en installe un dans le cluster, `registry` 3.1.5, en HTTP et sans compte,
comme il sied à une démonstration. Le nœud le joint par le nom du service,
que containerd apprend par un fichier de son dossier `certs.d`
([`registre.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/registre.sh)).

- **cosign** (version 3.1.7, celle du chapitre VIII.6.2), sur le poste,
  signe une image avec une paire de clés créée une fois ; la clé privée et son mot de passe ne quittent
  pas le poste.
- **Kyverno** (version 1.20.0), dans le cluster, vérifie la signature de
  chaque image au moment où un pod, ou l'objet qui le crée, est soumis à
  l'API.

Par défaut, cosign envoie chaque signature dans Rekor, le journal de
transparence public de Sigstore. Un registre de démonstration n'a rien à y
faire : [`publier.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/publier.sh)
signe sans journal, au format classique, une étiquette `.sig` à côté de
l'image. Le nouveau format de cosign 3, rangé ailleurs dans ce registre,
n'a pas été trouvé par Kyverno : « no signatures found ».

La politique de Kyverno
([`politique.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/politique.yaml))
vise les images du registre, dans l'espace de noms `assurance` :

```yaml
apiVersion: policies.kyverno.io/v1beta1
kind: ImageValidatingPolicy
metadata:
  name: images-signees
spec:
  validationActions: [Deny]
  failurePolicy: Fail
  matchImageReferences:
    - glob: "registre.registre.svc.cluster.local:5000/*"
  validationConfigurations:
    mutateDigest: false
    verifyDigest: true
    required: true
  attestors:
    - name: livre
      cosign:
        key:
          data: |
            -----BEGIN PUBLIC KEY-----
            …
  validations:
    - expression: >-
        images.all(sorte, images[sorte].all(image, verifyImageSignatures(image, [attestors.livre]) > 0))
      message: image non signée par la clé du livre
```

- `verifyDigest` refuse une image désignée par son seul tag ;
- `required` refuse une image du registre qu'aucune vérification n'a
  couverte ;
- `mutateDigest: false` : Kyverno sait remplacer un tag par le digest au
  passage, mais Argo CD verrait alors un écart entre le dépôt et le
  cluster. Le digest s'écrit dans le dépôt ;
- `failurePolicy: Fail` : si Kyverno ne répond pas, le pod est refusé, et
  non admis sans contrôle.

La première version de l'expression ne vérifiait que `images.containers`.
Le Deployment de `sinistres-worker` a un conteneur d'initialisation, ses
migrations, dans l'image de l'API : signée, mais jamais vérifiée, elle
tombait sous `required`, et Argo CD restait bloqué. L'expression parcourt
maintenant toutes les sortes de conteneurs.

## Publier, signer, désigner par digest

La démonstration, [`demo.sh`](demo.sh), pousse les sept images du système
dans le registre et les signe :

```text
  images signées                     : 7
  le menu                            : registre.registre.svc.cluster.local:5000/ddd/menu@sha256:d59fdc347522ab5c8a7ec68e342e0e05b22f8a811002aaaac2d776a8df3e207a
  sa signature                       : vérifiée avec la clé publique
```

Puis la variante gitops du dépôt désigne chaque image par le registre et
son digest, à la place de `localhost/ddd/…:1.2.1` :

```text
  images:
    - name: localhost/ddd/contrats-api
      newName: registre.registre.svc.cluster.local:5000/ddd/contrats-api
      digest: sha256:6ea77aef2f0c7b28e089ed6b52e82e891089c072ebc3b619502e10e404314744
  commit                             : d03fc96
  Argo CD                            : Synced, Healthy, commit d03fc96
  pods sur une image du registre     : 11
  le menu                            : 200
```

Onze pods tournent sur une image du registre : les sept images, certaines
en deux exemplaires. Promouvoir une version, c'est maintenant commiter un digest : celui qui a
été testé, et pas un tag qui aurait pu bouger depuis.

## Une image sans signature

Une image du menu est retouchée (une étiquette de plus), poussée sans
signature, et son digest commité :

```text
  commit                             : a8d1e9a
  Argo CD                            : Unknown, Healthy, commit a8d1e9a
  refusé                             : Deployment/menu : images-signees failed: image non signée par la clé du livre
  le menu dans le cluster            : la signée, 2 pods en service
  git revert                         : b1a37c3
  Argo CD                            : Synced, Healthy, commit b1a37c3
```

Le refus arrive avant le cluster. Argo CD compare le dépôt au cluster par
une application à blanc côté serveur, et Kyverno vérifie aussi les
Deployments, pas seulement les pods. La comparaison échoue : l'état passe à
`Unknown`, rien n'est appliqué, et le menu continue de tourner sur l'image
signée. Le revers : tant que le commit fautif est là, plus aucun
changement de l'application ne passe, qu'il touche le menu ou non.

## Une image par son tag

La bonne image, mais désignée par son tag :

```text
  commit                             : bb942bd
  Argo CD                            : Unknown, Healthy, commit bb942bd
  refusé                             : Deployment/menu : images-signees failed: image registre.registre.svc.cluster.local:5000/ddd/menu:1.2.1 does not have a digest
  le menu dans le cluster            : la signée, 2 pods en service
  git revert                         : 1f5fe4f
  Argo CD                            : Synced, Healthy, commit 1f5fe4f
```

## Ce que la politique ne voit pas

Une politique ne vaut que pour ce qu'elle vise. Trois pods, soumis à
blanc :

```text
  le menu signé, par digest          : admis
  le menu retouché, par digest       : Policy images-signees failed: image non signée par la clé du livre
  le menu chargé sur le nœud         : admis
```

L'image chargée directement sur le nœud, hors registre, passe : la
politique ne vise que le registre. Les images des dépendances
(`docker.io/library/postgres`, Keycloak, Redpanda…) passent aussi. Dans un
vrai cluster, une seconde règle n'admet que les registres connus, et
chaque image de dépendance est vérifiée par la signature de son éditeur, ou
recopiée et signée dans le registre de l'entreprise.

## Le retour aux images locales

Le retour à `deployer.sh`, après une première version de cette page, a
laissé des pods en échec :
le kubelet voulait tirer `localhost/ddd/indemnisation:1.2.1`, une image
pourtant présente sur le nœud. Le kubelet du cluster (Kubernetes 1.37)
note chaque image qu'il tire, et sous quel nom, dans
`/var/lib/kubelet/image_manager` ; sa politique par défaut s'appelle
`NeverVerifyPreloadedImages`. Une image chargée à la main dans
le nœud est dite « préchargée », et sert sans contrôle ; mais la même
image, tirée une fois depuis le registre, ne l'est plus : sous son nom
local, le kubelet exige de la tirer, ce qui ne peut qu'échouer. La
démonstration efface ces notes et redémarre le kubelet avant de rendre le
cluster à `deployer.sh`
([`gitops.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/content/docs/deployer/gitops/gitops.sh)).
Dans un vrai cluster, la question ne se pose pas : toutes les images
viennent d'un registre.

La sortie complète est dans [`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le dépôt décrit, le cluster suit** : Argo CD tire le dépôt et y
  ramène le cluster sans fin. Un changement est un commit, un retour
  arrière un `git revert`, et un `kubectl scale` est défait dès qu'Argo CD le
  voit.
- **Un dépôt de déploiement n'ignore rien** : ce qui n'y est pas commité
  n'existe pas pour Argo CD. Les secrets y entrent scellés, avec la clé
  publique du contrôleur ; un fichier scellé ne se recopie pas sous un
  autre nom.
- **Chercher un secret par sa valeur** : la vérification a trouvé les
  secrets des clients dans le realm de Keycloak, à côté des Secrets
  scellés. Keycloak les lit maintenant depuis son environnement.
- **La clé du contrôleur est le point unique** : perdue, aucun fichier
  scellé ne se déchiffre plus. Elle se sauvegarde hors du cluster, et se
  restaure pour vérifier qu'elle sert.
- **Un digest dit quelle image, une signature qui l'a publiée** : Kyverno
  refuse une image du registre non signée ou désignée par son tag, dès la
  comparaison d'Argo CD ; ce qu'une politique ne vise pas, elle le laisse
  passer.
