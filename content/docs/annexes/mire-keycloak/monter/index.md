---
title: "D.2 Monter le thème, le choisir"
weight: 2
---

# D.2 Monter le thème, le choisir

Un thème écrit ne sert à rien tant que Keycloak ne le trouve pas, et qu'un
realm ne l'a pas choisi. Deux gestes, dans cet ordre.

## Le thème dans le conteneur

Keycloak cherche les thèmes dans `/opt/keycloak/themes`, un dossier par
thème. Pour le banc d'essai, le dossier du dépôt y est monté en lecture
seule, à côté du realm importé du [chapitre VII.2](../../../securiser/authentifier/)
([`demo.sh`](../avant-apres/demo.sh)) :

```bash
docker run -d --name ddd-v7-keycloak -p 18180:8080 \
  -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin \
  --volume "$RACINE/exemples/securite/keycloak:/opt/keycloak/data/import:ro,Z" \
  --volume "$RACINE/exemples/securite/themes/assurance:/opt/keycloak/themes/assurance:ro,Z" \
  quay.io/keycloak/keycloak:26.8.4 start-dev --import-realm
```

Le nom du dossier, `assurance`, est le nom du thème. Keycloak le liste
alors parmi les thèmes de connexion qu'il connaît, à côté de `keycloak` et
`keycloak.v2` : la démonstration le vérifie par l'API d'administration
(`/admin/serverinfo`) avant d'aller plus loin
([D.3](../avant-apres/)).

En mode développement (`start-dev`), Keycloak ne met pas les thèmes en
cache : une modification de la feuille se voit au rechargement de la page.
C'est ce qui rend le réglage supportable, capture après capture.

## Le choix dans le realm

Un thème monté n'est utilisé par personne : chaque realm choisit le sien.
Trois réglages du realm `assurance` changent ensemble :

| Réglage | Valeur | Pourquoi |
|---|---|---|
| `loginTheme` | `assurance` | le thème de la mire de ce realm |
| `internationalizationEnabled` | `true` | sans lui, Keycloak parle anglais, quels que soient les messages du thème |
| `supportedLocales`, `defaultLocale` | `fr` | une seule langue : le sélecteur de langue disparaît de la mire |

La démonstration les pose par l'API d'administration, comme un
administrateur le ferait depuis la console :

```bash
curl -X PUT "$KEYCLOAK/admin/realms/assurance" \
  -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' \
  -d '{"loginTheme":"assurance","internationalizationEnabled":true,
       "supportedLocales":["fr"],"defaultLocale":"fr"}'
```

Keycloak ne change que les champs envoyés ; le reste du realm est intact.
Pour un realm décrit dans le dépôt, les mêmes quatre champs vont dans son
fichier d'import, à côté de `displayName` : c'est la voie à retenir dès que
le thème sert ailleurs qu'au banc d'essai, pour que le choix soit relu et
versionné comme le reste.

> [!NOTE]
> Le realm du livre
> ([`assurance-realm.json`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/securite/keycloak/assurance-realm.json))
> ne choisit pas le thème : les autres démonstrations lancent Keycloak sans
> le monter, et leurs résultats restent ceux des chapitres qui les citent.
> Seule cette annexe l'active, le temps de ses captures.

## En production

Trois différences avec le banc d'essai :

- **Le cache.** En mode `start`, Keycloak garde les thèmes en mémoire : une
  nouvelle version du thème demande un redémarrage. C'est ce qu'on veut :
  la mire ne change pas sous les pieds d'une personne en train de se
  connecter.
- **L'emballage.** Un volume monté depuis le poste n'existe pas dans un
  cluster. Le thème voyage plutôt dans l'image : une image dérivée de celle
  de Keycloak, qui copie le dossier dans `/opt/keycloak/themes`, ou une
  archive JAR déposée dans `/opt/keycloak/providers`. Il est alors
  construit, signé et déployé comme les autres images
  ([chapitre VIII.1](../../../deployer/images/), [VIII.11](../../../deployer/gitops/)).
- **La montée de version.** Elle reste un test à faire, même sans gabarit
  recopié : les variables et les classes de PatternFly peuvent changer de
  nom. La page suivante en fait un contrôle.

> [!IMPORTANT]
> Le livre n'a pas déployé ce thème dans le cluster de la partie VIII :
> l'image de Keycloak y est l'image officielle, et le realm y est importé
> d'un ConfigMap. L'image dérivée est un travail à faire.

Suite : [Avant, après](../avant-apres/).
