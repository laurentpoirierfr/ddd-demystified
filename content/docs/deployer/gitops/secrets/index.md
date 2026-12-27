---
title: "VIII.11.2 Des secrets dans le dépôt"
weight: 2
---

# VIII.11.2 Des secrets dans le dépôt

## Le geste qui restait à la main

La page précédente a laissé une exception au principe : les 23 Secrets du
système, créés à la main depuis les fichiers du poste. Tant qu'ils restent
hors du dépôt, reconstruire le cluster demande ce poste, et changer un mot
de passe ne laisse aucune trace dans l'historique.

Trois familles de réponses existent :

| Approche | Le dépôt contient | Exemples |
|---|---|---|
| Un coffre externe | une référence au secret | External Secrets Operator, avec Vault ou le coffre d'un cloud |
| Un fichier chiffré, déchiffré par l'agent | le secret chiffré | SOPS, avec une clé KMS ou age |
| Un objet chiffré, déchiffré par le cluster | le secret chiffré | Sealed Secrets |

Un coffre externe est la réponse d'une entreprise qui en a déjà un. Le
livre n'en a pas : il prend **Sealed Secrets** (version 0.41.2), qui
n'ajoute qu'un contrôleur au cluster.

## Sceller : la clé publique suffit

Le contrôleur crée, à son premier démarrage, une paire de clés RSA. Il
garde la clé privée dans un Secret de `kube-system`, et publie la clé
publique. Sur le poste, `kubeseal` chiffre chaque valeur avec cette clé
publique ; seul le contrôleur peut défaire le chiffrement. L'objet obtenu,
un `SealedSecret`, va dans le dépôt ; le contrôleur en tire, dans le
cluster, le Secret ordinaire que les pods lisent.

[`sceller.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/sceller.sh)
lit la clé publique une fois, puis scelle chaque Secret sans plus parler au
cluster. La liste des Secrets est celle du `secretGenerator` de la variante
minikube : une seule source, pas de liste tenue en double. Les fichiers
scellés vont dans `overlays/gitops/secrets/`, un dossier qui n'existe que
dans le dépôt de déploiement :

```bash
kubectl create secret generic "$nom" -n assurance --from-env-file=… --dry-run=client -o yaml |
  kubeseal --cert "$CERT" --format yaml >"$DEST/$nom.yaml"
```

La démonstration, [`demo.sh`](demo.sh), repart d'un dépôt vide, scelle, et
cherche dans le dépôt chaque mot de passe et chaque secret du poste :

```text
  Secrets scellés                    : 23
  un fichier scellé                  : overlays/gitops/secrets/coffre-comptes.yaml
  apiVersion: bitnami.com/v1alpha1
  kind: SealedSecret
  metadata:
    name: coffre-comptes
    namespace: assurance
  spec:
    encryptedData:
      MDP_COFFRE: AgBo5Prgmq1qavNVII5Z08y5…
      MDP_COFFRE_CONTRATS: AgA78RgAP2xw2wTp/UTGAKgX…
      MDP_COFFRE_OUBLI: AgAgG2QM1jyByrHdVhoXA0Yc…
      MDP_COFFRE_SAUVEGARDE: AgCFo2tpDUtCKxER7PNXs58u…
      MDP_COFFRE_SINISTRES: AgBGDGRBkqzHq3BHbsonf03Y…
  secrets du poste lus en clair      : 0
  clients, realm du livre            : 5 en clair
  clients, realm du dépôt            : 5 renvois
  un renvoi                          : ${KC_CLIENT_CONTRATS}
  commit                             : 355be64
```

Chaque valeur est chiffrée à part, avec une clé de session tirée au
hasard : sceller deux fois la même valeur donne deux chiffrés différents.
`sceller.sh` rescelle tout à chaque passage, et le `git diff` qui suit
change toutes les lignes, sans dire quelle valeur a vraiment changé. Pour un
historique lisible, on ne rescelle que la clé modifiée
(`kubeseal --merge-into`).

## Le realm, oublié

La première version de cette vérification ne lisait que les fichiers `.env`
du poste. Elle a trouvé des valeurs en clair dans le dépôt, et aucune dans
un Secret : les secrets des clients du realm de Keycloak, que le livre
importe tel quel depuis le chapitre VII.2 (`contrats-secret-dev` et les
autres, des valeurs de développement). Sceller les Secrets ne servait à
rien tant que le realm, à côté d'eux, portait les mêmes valeurs. Deux autres
clients, `banc-essai` et `intranet`, n'apparaissaient dans aucun fichier
`.env` : la vérification ne les voyait même pas.

Keycloak sait résoudre, à l'import d'un realm, des renvois à son
environnement : `"secret": "${KC_CLIENT_CONTRATS}"`.
[`depot.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/depot.sh)
publie le realm avec un renvoi à la place de chaque secret de client, et un
Secret de plus, `keycloak-clients`, scellé comme les autres, en donne les
valeurs à Keycloak
([`clients.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/gitops/clients.sh)).
La vérification lit maintenant aussi le realm du livre : ce sont les lignes
« clients » ci-dessus.

La leçon dépasse le realm : un secret se cache aussi dans un fichier de
configuration, une URL de connexion, un script d'initialisation. Le
chercher par sa valeur, et non par le nom du fichier, est la vérification
qui l'a trouvé.

## Argo CD déploie tout

Les fichiers scellés sont commités ; Argo CD les applique avec le reste, et
le contrôleur en tire les Secrets :

```text
  Argo CD                            : Synced, Healthy, commit 355be64
  en mauvaise santé                  : aucun
  SealedSecrets                      : 23
  Secrets déchiffrés                 : 23
  propriétaire de coffre-comptes     : SealedSecret/coffre-comptes
  le menu                            : 200
```

Plus aucun geste à la main : le dépôt suffit à reconstruire le système,
avec les droits du cluster sur sa propre clé.

## Un fichier scellé ne se recopie pas

Par défaut, le nom et l'espace de noms du Secret entrent dans le
chiffrement. Un fichier scellé recopié sous un autre nom, ou dans un autre
espace de noms, ne se déchiffre pas :

```text
  coffre-copie                       : no key could decrypt secret (MDP_COFFRE, MDP_COFFRE_CONTRATS, MDP_COFFRE_OUBLI, MDP_COFFRE_SAUVEGARDE, MDP_COFFRE_SINISTRES)
  Secret coffre-copie                : secrets "coffre-copie" not found
```

Qui peut écrire dans le dépôt ne peut donc pas, en recopiant le fichier du
coffre, lire ses mots de passe depuis un Secret à lui.

## La clé privée

Tout repose sur une clé, qui ne vit que dans le cluster :

```text
  clés du contrôleur                 : 1
  taille de la clé, par défaut       : 4096 bits
  nouvelle clé, par défaut           : toutes les 720h0m0s
```

Une clé RSA de 4096 bits, et une nouvelle toutes les 720 heures, soit 30
jours, valeurs par défaut que le contrôleur affiche lui-même. Il garde les
anciennes clés : il scelle avec la plus récente et déchiffre avec toutes. Ce
renouvellement protège les secrets à venir, pas les anciens, qui restent
lisibles avec les anciennes clés. Pour en changer vraiment un, il faut
changer la valeur elle-même.

Si le cluster est perdu, sa clé l'est avec lui. La démonstration le
simule : la clé est supprimée, le contrôleur redémarre et en crée une
nouvelle, puis le Secret du coffre est retiré pour qu'il le recrée. Les pods
qui tournent gardent les valeurs qu'ils ont lues au démarrage ; le prochain
qui démarre ne trouvera plus rien :

```text
  nouvelle clé                       : 1
  coffre-comptes                     : False no key could decrypt secret (MDP_COFFRE, MDP_COFFRE_CONTRATS, MDP_COFFRE_OUBLI, MDP_COFFRE_SAUVEGARDE, MDP_COFFRE_SINISTRES)
  SealedSecrets illisibles           : 23 sur 23
  Secret coffre-comptes              : secrets "coffre-comptes" not found
```

Le dépôt est intact, et ne sert plus à rien : aucun fichier scellé ne se
déchiffre avec la nouvelle clé. Il faut tout resceller depuis le poste, qui
a les valeurs ; un poste perdu en plus, et les mots de passe le sont
aussi. La sauvegarde de la clé répare tout :

```text
  coffre-comptes                     : True
  Secret coffre-comptes              : SealedSecret/coffre-comptes
```

La clé du contrôleur se sauvegarde donc comme le coffre au chapitre
[VIII.8.3](../../reprise/coffre/) : hors du cluster, chiffrée, et restaurée
au moins une fois pour vérifier qu'elle sert. Ici, elle ne vit que le temps
de la démonstration, dans un fichier temporaire lisible par son seul
propriétaire.

La sortie complète est dans [`resultats.txt`](resultats.txt).
