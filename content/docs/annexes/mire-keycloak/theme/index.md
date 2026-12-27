---
title: "D.1 Un thème qui ne recopie rien"
weight: 1
---

# D.1 Un thème qui ne recopie rien

## Ce qu'est un thème Keycloak

Keycloak dessine ses pages (connexion, compte, administration, courriels)
avec des **thèmes**. Un thème de connexion (`login`) est un dossier qui
peut contenir quatre sortes de choses :

| Quoi | Où | Ce que c'est |
|---|---|---|
| Propriétés | `theme.properties` | le parent, les feuilles de style à charger, les classes CSS des éléments, le mode sombre |
| Gabarits | `*.ftl` | les pages elles-mêmes, en FreeMarker : `login.ftl`, `template.ftl`… |
| Messages | `messages/messages_fr.properties` | chaque texte de la page, par langue |
| Ressources | `resources/css`, `resources/img`, `resources/js` | ce que le navigateur télécharge |

Un thème **hérite** d'un parent (`parent=`). Pour chaque fichier, Keycloak
cherche d'abord dans le thème, puis dans son parent, et ainsi de suite.
Pour un message, la recherche se fait clé par clé : le thème ne déclare que
les textes qui changent. Le thème de connexion par défaut de Keycloak 26
est `keycloak.v2`, bâti sur PatternFly 5, qui sait suivre le mode sombre du
système de la personne.

## Pourquoi pas les gabarits

Recopier `login.ftl` pour y changer un mot est tentant, et c'est ce que
montrent beaucoup d'exemples. Mais `keycloak.v2` compte une quarantaine de
gabarits, que chaque version de Keycloak retouche : un champ ajouté, une
faille corrigée, un attribut d'accessibilité. Un gabarit recopié fige la
version du jour. À la montée suivante, la page de connexion de la
compagnie est la seule à ne pas avoir la correction, et personne ne le
remarque.

La règle de cette annexe : **le thème `assurance` hérite de tout, et ne
fournit qu'une feuille de style, des messages et une image**. Ce qu'on ne
peut pas obtenir ainsi, on y renonce, ou on le demande au métier de
l'identité.

## Les quatre fichiers

Le thème est dans
[`exemples/securite/themes/assurance`](https://github.com/laurentpoirierfr/ddd-demystified/tree/main/exemples/securite/themes/assurance) :

- `login/theme.properties`
- `login/messages/messages_fr.properties`
- `login/resources/css/assurance.css`
- `login/resources/img/maison.svg`

### Les propriétés

[`theme.properties`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/securite/themes/assurance/login/theme.properties)
tient en quelques lignes :

```properties
parent=keycloak.v2
import=common/keycloak

styles=css/styles.css css/assurance.css

darkMode=true

locales=fr
```

`styles` remplace la liste du parent : elle doit donc reprendre
`css/styles.css`, la feuille de `keycloak.v2`, que Keycloak trouve chez le
parent, puis ajouter la nôtre, qui se charge après et ne fait que
surcharger. `darkMode=true` garde le comportement du parent : un petit
script pose la classe `pf-v5-theme-dark` sur la page quand le système est
en mode sombre.

### Les messages

[`messages_fr.properties`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/securite/themes/assurance/login/messages/messages_fr.properties)
ne déclare que neuf clés, dans les mots de l'espace :

```properties
loginTitleHtml=Espace assuré
loginTitle=Connexion à l''espace assuré
loginAccountTitle=Se connecter
usernameOrEmail=Identifiant
doLogIn=Se connecter
invalidUserMessage=Identifiant ou mot de passe incorrect.
```

L'apostrophe s'écrit doublée : c'est le format de `MessageFormat`, en Java.
Le refus reste le même pour un identifiant inconnu et pour un mauvais mot
de passe : le dire différemment apprendrait à un attaquant quels
identifiants existent ([chapitre VII.1](../../../securiser/menaces/)).

### La feuille de style

[`assurance.css`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/securite/themes/assurance/login/resources/css/assurance.css)
reprend les variables de l'espace assuré
([`index.css`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/espace-assure/frontend/src/index.css)),
avec leurs valeurs claires sur `:root` et sombres sur `.pf-v5-theme-dark`.
Elle ne touche ensuite que des **variables de PatternFly** et quelques
identifiants stables de Keycloak (`#kc-header`, `#kc-page-title`), jamais
la structure des pages :

```css
.pf-v5-c-button.pf-m-primary {
  --pf-v5-c-button--m-primary--BackgroundColor: var(--acc-t);
  --pf-v5-c-button--m-primary--Color: var(--cadre);
}
```

Un cas mérite d'être montré. La feuille de `keycloak.v2` impose la couleur
du bandeau avec `!important` :

```css
#kc-header-wrapper {
    color: var(--pf-v5-global--Color--light-100) !important;
}
```

Surenchérir avec un autre `!important` marcherait, jusqu'au jour où le
parent change de sélecteur. La feuille redéfinit plutôt la **variable**, sur
ce seul élément ; la règle du parent reste en place, et prend notre
couleur :

```css
#kc-header-wrapper {
  --pf-v5-global--Color--light-100: var(--texte);
}
```

### L'icône

[`maison.svg`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/securite/themes/assurance/login/resources/img/maison.svg)
dessine une maison qui abrite un bouclier, aux couleurs des schémas. Le
gabarit n'a pas de place pour une image : la feuille la pose devant le nom,
dans un pseudo-élément.

```css
#kc-header-wrapper::before {
  content: "";
  width: 2rem;
  height: 2rem;
  background: url("../img/maison.svg") center / contain no-repeat;
}
```

L'image porte ses propres couleurs claires et sombres, par
`prefers-color-scheme` : c'est la même préférence que celle qui pose
`pf-v5-theme-dark` sur la page, les deux restent donc d'accord.

Suite : [Monter le thème, le choisir](../monter/).
