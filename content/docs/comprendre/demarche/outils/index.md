---
title: "I.3.3 Les outils et les exemples"
weight: 3
---

# I.3.3 Les outils et les exemples

## La pile technique

| Couche | Choix | Pourquoi |
|---|---|---|
| Modèle et services | Go | un langage simple, qui se lit sans framework ; le modèle reste du code ordinaire |
| Données | PostgreSQL 18 | transactions, contraintes, verrous : ce dont un agrégat a besoin |
| Requêtes | sqlc | du SQL écrit à la main, vérifié et transformé en Go à la compilation |
| API | Huma | une API HTTP décrite en Go, avec sa spécification OpenAPI générée |
| Journal des événements | Redpanda | du streaming au protocole Kafka : un journal ordonné par clé, gardé, que chaque consommateur relit à son rythme |
| Messages | NATS JetStream | de la messagerie : des commandes adressées, acquittées une à une, relivrées après un délai |
| Interface | React, TypeScript, Vite | la pile la plus répandue pour une application web |
| Identité | Keycloak | un fournisseur OpenID Connect libre, qu'on fait tourner soi-même |
| Déploiement | Kubernetes, Kustomize | le standard de fait ; Kustomize reste du YAML lisible |
| Traces | OpenTelemetry | suivre un sinistre de l'écran au règlement |

## Deux squelettes de départ

Le livre ne part pas d'une page blanche. Le code des parties V et VI part de
deux squelettes publiés à côté de ce livre :

- [`go-api-skeleton`](https://github.com/laurentpoirierfr/go-api-skeleton) :
  un service Go en architecture hexagonale, avec Huma, PostgreSQL et sqlc,
  une boîte d'envoi transactionnelle (*outbox*) vers NATS JetStream ou Redpanda, un
  consommateur idempotent, OpenTelemetry et des tests de bout en bout ;
- [`go-bff-skeleton`](https://github.com/laurentpoirierfr/go-bff-skeleton) :
  un BFF Go qui embarque une application React, relaie les appels vers les
  services selon une table de routage, et compose les réponses de plusieurs
  services.

Les squelettes apportent la tuyauterie ; le livre y met le domaine. Leur
domaine d'exemple (des commandes et des notifications) est remplacé par celui
de la compagnie, et le livre montre ce qu'on garde, ce qu'on change et
pourquoi.

## Les exemples du dépôt

Tout le code est dans le dossier `exemples/` du dépôt du livre, un module Go
par chapitre ou par service, réunis par un fichier `go.work`. Chaque page qui
démontre quelque chose a, dans son dossier, un `demo.sh` qui lance la
démonstration et un `resultats.txt` qui en garde la sortie. Les chiffres et
les messages cités dans les pages sont recopiés de ces fichiers, et un script
vérifie, à chaque publication, qu'ils y sont toujours.

```bash
git clone https://github.com/laurentpoirierfr/ddd-demystified.git
cd ddd-demystified
make exemples                                         # tests de tous les exemples
content/docs/comprendre/pourquoi-ddd/apports/demo.sh  # une démonstration
```

## Les versions

Les démonstrations ont été lancées avec ces outils
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Go           go version go1.27.4 linux/amd64
Podman       podman version 5.7.0
kubectl      Client Version: v1.37.2
minikube     v1.39.0
Helm         v4.3.1+gc0d08d0
Hugo         hugo v0.169.0
Node.js      absent
```

Node.js n'est pas installé sur la machine : l'application React se construit
dans un conteneur, comme le prévoit le squelette du BFF. Podman remplace
Docker ; les scripts appellent `docker`, que Podman fournit. Les images de
conteneurs sont toujours désignées par leur nom complet
(`docker.io/library/postgres:18`), que Podman exige.

## Ce qu'il faut retenir du chapitre

- **Le livre suit une démarche en huit étapes**, de la compréhension du
  domaine au déploiement, et chaque étape produit un artefact que la suivante
  utilise.
- **La démarche boucle** : un malentendu découvert dans le code ou en
  production renvoie à l'exploration, puis au modèle.
- **L'application visée a un BFF, quatre services et une base par
  contexte**, reliés par des API et des événements ; ce découpage est une
  hypothèse que les ateliers pourront changer.
- **Des services séparés ne sont pas une obligation du DDD** : un monolithe
  modulaire respecte les mêmes frontières.
- **Tout est démontré** : ateliers vérifiés par programme, modèle testé,
  services sur une vraie base, déploiement dans un vrai cluster.
