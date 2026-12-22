---
title: "VII.7.1 Un menu masqué ne protège rien"
weight: 1
---

# VII.7.1 Un menu masqué ne protège rien

## Où calculer le menu ?

Un menu dépend de la personne : l'anonyme veut un devis, Mme Martin veut
ses contrats. Trois endroits peuvent le calculer.

- **L'application React.** C'est le plus simple, et c'est impossible ici :
  le navigateur n'a pas le jeton, le BFF le garde (chapitre VII.2). L'écran
  sait seulement s'il y a une session et le nom de la personne. Et ce
  qu'il calculerait resterait entre les mains du navigateur, qui en fait
  ce qu'il veut.
- **Le BFF.** Il a le jeton, mais il ne le lit pas : il le joint aux
  appels. Pour faire le menu, il devrait décoder le jeton, connaître les
  rôles et les entrées. Il deviendrait un second endroit qui comprend les
  droits, en plus des services.
- **Un service du menu.** Il reçoit le jeton comme les autres services,
  le vérifie lui-même, et rend les entrées que voient les profils de la
  personne. C'est le choix de ce chapitre : un seul service lit le jeton ;
  les autres le laissent à leur sidecar.

Quel que soit l'endroit, une règle reste vraie. Le menu dit ce que
l'écran **propose** ; il ne décide pas de ce qui est **permis**. Une
entrée cachée n'est pas une porte fermée : c'est un lien qui n'est pas
affiché, vers une adresse qui existe toujours.

## Ce que le menu montre, ce que les services répondent

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système du chapitre VII.3,
avec le service du menu. Elle demande le menu de chaque profil. Elle tente
ensuite des gestes que ces menus ne montrent pas, directement auprès des
services, avec le jeton de chaque personne :

```text
== Ce que montre le menu
  anonyme   anonyme → Accueil · Que faire après un sinistre · Nos garanties · Demander un devis
  martin    authentifie,assure → Accueil · Mes contrats · Que faire après un sinistre · Nos garanties
  lefebvre  authentifie,gestionnaire → Accueil · L'intranet des gestionnaires
  roussel   authentifie,expert → Accueil · L'intranet des gestionnaires
```

Chaque menu commence par les profils que le service a reconnus : les
rôles du jeton (`assure`, `gestionnaire`, `expert`), plus `authentifie`
pour tout jeton valide, ou `anonyme` sans jeton. L'anonyme a ses propres
entrées, que Mme Martin n'a pas : le devis s'adresse à qui n'est pas
encore client. C'est l'exigence E1 du chapitre VII.1 : l'anonyme est un
profil à part entière, pas une absence de droits.

```text
== Une page cachée s'ouvre : l'application n'est qu'un écran
  anonyme   GET /contrats/H-1042 (la page)               → 200
  anonyme   GET /api/espace/H-1042 (les données)         → 401
```

Le menu de l'anonyme ne mène pas au contrat H-1042. L'adresse s'ouvre
quand même : le BFF sert l'application pour tout chemin de l'application
(chapitre VI.1), et elle s'affiche. Ce sont les données qui ne viennent
pas. Le BFF exige une session sur `/api/espace/…`, et l'écran invite à se
connecter.

```text
== Ce que répondent les services, menu ou pas
  martin    lister les contrats                          → 200 H-1042
  martin    lister ceux de M. Durand                     → 200 H-1042
  martin    lire H-2077, le contrat de M. Durand         → 404 contrat introuvable
  martin    relever un plafond de H-1042                 → 403 réservé aux gestionnaires
  lefebvre  lister les contrats (pas dans son menu)      → 200 H-1042, H-2077
  roussel   lister les contrats                          → 403 réservé aux gestionnaires, et aux assurés pour leurs contrats
```

Ligne par ligne :

- **Mme Martin liste ses contrats.** C'est l'entrée « Mes contrats » de
  son menu. Avant ce chapitre, lister était réservé aux gestionnaires. La
  règle de Contrats change : un assuré liste aussi, mais **le filtre est
  son courriel**, quoi qu'il demande. Quand elle demande les contrats de
  M. Durand, elle reçoit encore le sien. La règle est dans le domaine,
  avec les autres (chapitre VII.3) :

  ```go
  // Lister : un gestionnaire parcourt le portefeuille, avec le filtre qu'il
  // demande ; un assuré, ses seuls contrats, quel que soit le filtre demandé.
  func Lister(a Acteur, courriel string) (string, error) {
      if a.Est(Gestionnaire) {
          return courriel, nil
      }
      if a.Est(Assure) && a.Courriel != "" {
          return a.Courriel, nil
      }
      return "", Refus{"réservé aux gestionnaires, et aux assurés pour leurs contrats"}
  }
  ```

- **Le contrat d'un autre et le plafond** restent refusés, comme au
  chapitre VII.3 : aucun menu n'y mène, et ce n'est pas ce qui les protège.
- **M. Lefebvre n'a pas « Mes contrats » dans son menu**, et liste quand
  même tout le portefeuille. Le menu a raison : l'espace assuré n'est pas
  son outil. Contrats a raison aussi : lister le portefeuille fait partie
  de son métier. Faut-il l'empêcher d'utiliser l'espace assuré ? C'est une
  autre décision, et elle ne revient pas au menu. Keycloak pourrait la
  prendre, en réservant le client `espace-assure` au rôle `assure`. Le BFF
  aussi, en refusant une session sans ce rôle.
- **M. Roussel, expert**, n'a aucun droit de liste : 403, menu ou pas.

## Le registre des menaces

Le service du menu publie une opération, `lire-menu`. Le test du registre
des menaces (chapitre VII.1) l'a donc exigée dans `menaces.yaml`, avec ses
trois menaces :

```yaml
menu.lire-menu:
  acteurs: [anonyme, assure, gestionnaire, expert]
  menaces:
    - {stride: elevation, quoi: "croire protégé un geste parce que le menu le cache", exigences: [E3, E7]}
    - {stride: usurpation, quoi: "obtenir le menu d'un autre profil avec un jeton forgé, expiré ou destiné à un autre service", exigences: [E1, E7]}
    - {stride: divulgation, quoi: "servir à une personne le menu d'une autre, par un cache partagé", exigences: [E7]}
```

La première menace est celle de cette page : elle se traite dans chaque
service, pas dans le menu. La page suivante traite la deuxième, la
dernière page la troisième.
