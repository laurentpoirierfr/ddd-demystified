---
title: "VIII.6.3 Mettre à jour sans y penser"
weight: 3
---

# VIII.6.3 Mettre à jour sans y penser

## Le retard d'Indemnisation

Les cinq vulnérabilités de l'image d'Indemnisation (page
[VIII.6.1](../chaine/)) ne venaient pas d'une erreur. Indemnisation avait
été écrit au chapitre V.5, et personne n'avait relu ses dépendances
depuis ; Contrats et Sinistres, modifiés plus souvent, avaient suivi.
Une dépendance ne se met pas à jour toute seule, et personne n'y pense
quand tout marche.

Épingler aggrave le problème : une image épinglée par empreinte ne reçoit
plus aucun correctif sans un changement de code. L'épinglage n'est
raisonnable que si quelqu'un propose les mises à jour, régulièrement, et
que la chaîne les vérifie.

## Un robot qui ouvre des pull requests

**Renovate** lit le dépôt, reconnaît les fichiers de dépendances (go.mod,
Dockerfile, manifestes Kubernetes, workflows, package.json), cherche les
nouvelles versions, et ouvre une pull request par mise à jour. La pull
request passe par la chaîne comme n'importe quel changement : tests,
govulncheck, Trivy. Une mise à jour qui casse un test ne passe pas.

Sa configuration, [`renovate.json`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/renovate.json),
à la racine du dépôt, dit ce que le livre attend :

```json
{
  "extends": [
    "config:recommended",
    "docker:pinDigests",
    "helpers:pinGitHubActionDigests"
  ],
  "schedule": ["before 7am on monday"],
  "postUpdateOptions": ["gomodTidy"],
  "packageRules": [
    { "matchPackageNames": ["go.opentelemetry.io/**"], "groupName": "OpenTelemetry" },
    { "matchManagers": ["dockerfile"], "groupName": "images de base" },
    { "matchManagers": ["gomod"], "matchUpdateTypes": ["patch", "digest"], "schedule": ["at any time"] },
    { "matchUpdateTypes": ["major"], "dependencyDashboardApproval": true }
  ]
}
```

| Règle | Pourquoi |
|---|---|
| `docker:pinDigests`, `pinGitHubActionDigests` | toute image et toute action sont épinglées par empreinte ; Renovate tient l'empreinte à jour |
| le lundi matin | une fournée par semaine, relue d'un coup, plutôt qu'un flot |
| les correctifs Go à tout moment | une version corrective porte souvent un correctif de sécurité |
| OpenTelemetry regroupé | ses modules avancent ensemble, et une mise à jour partielle ne compile pas |
| les images de base regroupées | les cinq Dockerfile changent ensemble : un seul Go pour tous les services |
| les majeures sur approbation | une version majeure change l'API ; elle attend qu'on la demande |

## Ce qu'il proposerait

Renovate se lance aussi sur le poste, en conteneur, sans rien modifier :
en mode recherche (`--platform=local --dry-run=lookup`), il lit
`renovate.json` et le dépôt, et rapporte ce qu'il proposerait. La
démonstration, [`demo.sh`](demo.sh), le lance sur les services et les
manifestes :

```text
== Ce que Renovate surveille
  docker-compose                     : 3 fichiers, 13 dépendances, 13 à mettre à jour
  dockerfile                         : 5 fichiers, 16 dépendances, 6 à mettre à jour
  gomod                              : 5 fichiers, 409 dépendances, 36 à mettre à jour
  kubernetes                         : 20 fichiers, 64 dépendances, 18 à mettre à jour
  kustomize                          : 1 fichier, 7 dépendances, 0 à mettre à jour
  npm                                : 1 fichier, 15 dépendances, 6 à mettre à jour
```

524 dépendances, dans 35 fichiers. Les manifestes Kubernetes ne sont pas
reconnus d'office (un fichier YAML peut être n'importe quoi) : la règle
`kubernetes.managerFilePatterns` de `renovate.json` les désigne. Les
fichiers docker-compose sont ceux du développement local, hérités des
squelettes des services.

```text
== Les propositions, par nature
  major                              : 17
  minor                              : 52
  patch                              : 4
  pinDigest                          : 36
```

Le premier passage est le plus lourd : 36 épinglages, pour toutes les
images qui portaient encore une simple étiquette (PostgreSQL, Keycloak,
Redpanda, NATS, dans les manifestes et les fichiers compose). Ensuite,
chaque semaine n'apporte que ce qui a changé. Quelques propositions :

```text
== Quelques propositions
  docker.io/library/postgres         : 18 → 19 (major)
  docker.io/redpandadata/redpanda    : v25.2.4 → v25.3.18 (minor)
  docker.io/valkey/valkey            : 9.0 → 9.2 (minor)
  github.com/jackc/pgx/v5            : v5.12.0 → v5.13.0 (minor)
  github.com/nats-io/nats.go         : v1.52.0 → v1.56.0 (minor)
  go.opentelemetry.io/otel           : v1.47.0 → v1.48.0 (minor)
  quay.io/keycloak/keycloak          : 26.8.4 → 26.8.4@sha256:2fb894a2f22d… (pinDigest)
```

Les actions de la chaîne n'y figurent pas : sans jeton GitHub, Renovate
ne peut pas interroger leurs versions depuis le poste. Sur GitHub, il en
a un.

## Ce qui reste à relire

Une mise à jour qui passe les tests n'est pas forcément sans risque. Trois
cas demandent un humain :

- **PostgreSQL 18 → 19** : une majeure de la base change le format des
  fichiers sur disque. Le volume persistant du chapitre VIII.3 ne se lit
  pas par la version suivante sans migration (`pg_upgrade`, ou une copie
  logique). La chaîne teste les migrations du schéma sur une base neuve,
  pas la montée de version d'une base remplie : c'est le rôle de la
  sauvegarde, et du chapitre VIII.8.
- **Keycloak** : l'import du royaume et la configuration par variables
  d'environnement dépendent de sa version. Une mise à jour se vérifie par
  une connexion de bout en bout dans le cluster, que la chaîne ne fait
  pas.
- **La chaîne d'outils Go** : Renovate propose l'image `golang` dans les
  Dockerfile ; la ligne `toolchain` de `go.work` se change dans la même
  pull request, pour que le poste, la chaîne et les images gardent le
  même Go. Le livre ne compte pas sur Renovate pour `go.work`.

Ce que Renovate change vraiment, c'est le coût d'une mise à jour : une
pull request toute faite, déjà testée, avec les notes de version de la
bibliothèque. Une dépendance à jour chaque semaine est une petite revue ;
une dépendance oubliée deux ans est un projet.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Une machine vérifie chaque changement** : tests, qualité,
  vulnérabilités, sur une machine neuve, à chaque poussée et à chaque pull
  request. La version de Go est fixée à un seul endroit (`toolchain` dans
  `go.work`), pour que le poste et la chaîne compilent pareil.
- **Deux analyses, deux regards** : govulncheck dit ce que le code peut
  atteindre ; Trivy dit ce que l'image livre. Indemnisation n'appelait
  pas ses modules vulnérables, mais les livrait : la mise à jour coûte
  moins que la preuve qu'ils sont inoffensifs.
- **Une empreinte plutôt qu'une étiquette** : images de base, actions de
  la chaîne et images déployées sont désignées par leur empreinte, qui ne
  bouge pas. L'étiquette reste, pour le lecteur.
- **Signer, et faire vérifier** : la nomenclature dit ce que contient
  l'image, la signature dit qui l'a produite ; elles ne servent que si le
  cluster refuse à l'admission ce qui n'est pas signé par la bonne
  identité.
- **Épingler oblige à mettre à jour** : Renovate propose chaque semaine
  des pull requests déjà testées ; les majeures, la base de données et la
  chaîne d'outils restent relues par un humain.
