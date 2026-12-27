---
title: "D.3 Avant, après"
weight: 3
---

# D.3 Avant, après

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
lance Keycloak 26.8.4 seul, avec le realm `assurance` et le thème monté ;
elle ouvre la mire dans un vrai navigateur (Chromium, piloté par
Puppeteer, [`mire.js`](mire.js)), la capture, se trompe de mot de passe,
puis choisit le thème dans le realm et recommence.

## Le thème trouvé

```text
== Le thème dans le conteneur
  ./login/messages/messages_fr.properties
  ./login/resources/css/assurance.css
  ./login/resources/img/maison.svg
  ./login/theme.properties
  thèmes de connexion connus : assurance, keycloak, keycloak.v2
```

## Avant

```text
== Avant : le realm assurance tel qu'importé
  loginTheme (aucun : keycloak.v2, le défaut) ; langues (non activées)
  onglet    : Sign in to Assurance habitation
  bandeau   : Assurance habitation
  titre     : Sign in to your account
  champs    : Username or email ; Password
  bouton    : Sign In
  feuilles  : common/keycloak/vendor/patternfly-v5/patternfly.min.css, common/keycloak/vendor/patternfly-v5/patternfly-addons.css, login/keycloak.v2/css/styles.css
  sombre    : fond rgba(0, 0, 0, 0), classe pf-v5-theme-dark true
  refus     : Invalid username or password.
```

![La mire de connexion par défaut, en mode sombre : « ASSURANCE HABITATION » en capitales sur un fond de polygones gris, le cadre « Sign in to your account », les champs « Username or email » et « Password », le bouton bleu « Sign In »](avant-sombre.png)

La page est juste, et elle ne ressemble à rien de ce que l'assuré connaît :
la langue, la police, le fond, le titre en capitales. Le fond est une image
(`rgba(0, 0, 0, 0)` pour la couleur), celle de Keycloak.

## Le choix

```text
== Le realm choisit le thème, et le français
  PUT /admin/realms/assurance → 204
  loginTheme assurance ; langues fr, par défaut fr
```

## Après

```text
== Après
  onglet    : Connexion à l'espace assuré
  bandeau   : Espace assuré
  titre     : Se connecter
  champs    : Identifiant ; Mot de passe
  bouton    : Se connecter
  feuilles  : common/keycloak/vendor/patternfly-v5/patternfly.min.css, common/keycloak/vendor/patternfly-v5/patternfly-addons.css, login/assurance/css/styles.css, login/assurance/css/assurance.css
  sombre    : fond rgb(17, 24, 39), classe pf-v5-theme-dark true
  refus     : Identifiant ou mot de passe incorrect.
  sélecteurs: 14 dans assurance.css ; sans élément sur la page : aucun
  clair     : fond rgb(243, 244, 246), classe pf-v5-theme-dark false
```

![La mire au thème de l'espace assuré, en mode sombre : un bandeau bleu avec l'icône d'une maison qui abrite un bouclier et « Espace assuré », un cadre gris « Se connecter », les champs « Identifiant » et « Mot de passe », le bouton bleu clair « Se connecter »](apres-sombre.png)

![La même mire en mode clair : fond gris clair, bandeau bleu pâle avec l'icône et « Espace assuré », cadre blanc, bouton bleu « Se connecter »](apres-clair.png)

Le refus, en mode sombre, avec l'orange des schémas :

![La mire après un mauvais mot de passe : sous le champ « Identifiant », rempli avec « martin », le message orange « Identifiant ou mot de passe incorrect. »](apres-refus.png)

Trois lignes méritent qu'on s'y arrête.

- **Les feuilles.** Après, la page charge `login/assurance/css/styles.css` :
  ce fichier n'existe pas dans le thème, Keycloak l'a trouvé chez le
  parent. Puis vient `assurance.css`, la seule feuille écrite pour la
  compagnie.
- **Le mode sombre.** La classe `pf-v5-theme-dark` est posée en sombre et
  absente en clair, comme avant : le thème n'a rien eu à faire pour suivre
  le système de la personne, seulement à donner deux jeux de couleurs.
- **Les sélecteurs.** La feuille compte 14 sélecteurs, et chacun trouve au
  moins un élément de la page du refus ; un pseudo-élément (`::before`) est
  cherché par son élément.

## Un contrôle pour les montées de version

Ce dernier contrôle est fait pour le jour où Keycloak change de version.
Une règle CSS dont le sélecteur ne trouve plus rien ne produit aucune
erreur : elle cesse d'agir, en silence. Le script relit la feuille telle
que le navigateur l'a chargée, et liste les sélecteurs sans élément. Monter
Keycloak d'une version, relancer la démonstration, et lire cette ligne :
« aucun », le thème suit ; un nom, il faut regarder ce que PatternFly ou
Keycloak a renommé.

Le contrôle a déjà servi pendant l'écriture de cette annexe : la feuille
avait une règle pour les liens, que la mire du realm `assurance` n'affiche
pas (le realm n'offre pas « Mot de passe oublié ? »). Plutôt que de garder
une règle jamais vue à l'œuvre, la feuille l'a perdue.

Il a ses limites : il dit qu'une règle vise encore un élément, pas que le
résultat est beau. La capture reste à regarder, en clair et en sombre. Et
il ne voit que la mire et le refus : les autres pages du thème (mot de
passe à changer, code à usage unique) ne sont pas exercées ici.

## Ce qu'il faut retenir de l'annexe

- **Une mire qui ne ressemble pas au site entraîne l'assuré à l'hameçonnage** :
  la page où il tape son mot de passe doit être reconnaissable, dans sa
  langue.
- **Un thème hérite, et ne fournit que ce qui change** : ici quatre
  fichiers, des propriétés, une feuille, neuf messages et une icône, sur
  un parent, `keycloak.v2`, qui garde ses gabarits et ses corrections.
- **Surcharger des variables, pas la structure** : les couleurs passent par
  les variables de PatternFly, même là où le parent impose un `!important`.
- **Monter, puis choisir** : le dossier dans `/opt/keycloak/themes`, puis
  `loginTheme` et la langue dans le realm ; en production, le thème voyage
  dans l'image.
- **Chaque montée de version se vérifie** : une capture à regarder, et un
  contrôle qui liste les règles devenues sans effet.
