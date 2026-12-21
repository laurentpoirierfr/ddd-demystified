# espace-assure

Le **BFF** (*Backend For Frontend*) de l'espace assuré de la compagnie
d'assurance fictive du livre *DDD Demystified* (partie VI) : il sert
l'application React de l'assuré, embarquée dans le binaire (`go:embed`), et
lui donne ce dont ses écrans ont besoin, à partir des services Contrats
(`exemples/contrats`) et Sinistres (`exemples/sinistres`).

- **Proxy** : la table de routage (`configs/bff.yaml`) déclare les backends.
  Une route ne relaie que ses méthodes : l'assuré lit son contrat
  (`GET /api/contrats/…`), il ne le résilie pas depuis son espace (405). Une
  route sans méthode n'est pas relayée du tout : son backend ne sert qu'aux
  API de composition.
- **Composition** (`internal/compose`) : `GET /api/espace/{contrat}` demande
  en parallèle le contrat et ses sinistres, et ne garde que ce que l'écran
  affiche ; sans Sinistres, la réponse est dégradée (`partial`), sans
  Contrats, c'est une erreur. `POST /api/espace/{contrat}/sinistres` relaie
  la déclaration, et elle seule : l'expertise et la rectification ne sont pas
  des gestes de l'assuré.
- Le BFF ne décide rien : les règles restent dans les contextes.

Le BFF part du squelette go-bff-skeleton, dont il garde l'infrastructure
(proxy, service de l'application, configuration, traces) ; les schémas
génériques du squelette sont dans son dépôt. L'authentification viendra en
partie VII.

## Configuration

Les valeurs par défaut sont dans [`configs/reference.yaml`](configs/reference.yaml),
le fichier de développement dans [`configs/bff.yaml`](configs/bff.yaml), et
toute clé se surcharge par l'environnement (`routes.contrats.target` →
`ROUTES_CONTRATS_TARGET`, `routes.contrats.methods` → `ROUTES_CONTRATS_METHODS=GET`).

```bash
go run ./cmd/bff -print-config     # configuration effective, source de chaque valeur
make config-reference              # régénère reference.yaml et bff.env.example
```

## Connexion (chapitre VII.2)

Désactivée par défaut (`auth.enabled: false`) : les API sont alors ouvertes
à tous, comme aux parties V et VI. Activée, le BFF connecte la personne par
OpenID Connect (code d'autorisation avec PKCE), garde ses jetons dans une
session en mémoire, ne donne au navigateur qu'un cookie HttpOnly, exige
une session sur `/api/` (sauf `/api/moi`), refuse les écritures venues
d'une autre origine, et joint le jeton d'accès aux appels des backends
(`internal/auth`). Les clés `auth.*` sont dans `configs/reference.yaml`.

## Tests

| Niveau | Ce qui est testé | Commande |
|--------|------------------|----------|
| unitaires | configuration, proxy (réécriture, méthodes, en-têtes, erreurs), composition (champs internes écartés, mode dégradé, déclaration), service de l'application | `make check` |
| bout en bout | le binaire compilé, configuré par l'environnement seul, face à des doublures de Contrats et de Sinistres ; proxy, composition, application, pannes | `make e2e` |
| frontend | oxlint, types, build | `make web-lint`, `make web` |

Face aux vrais services : les démonstrations du chapitre VI.1
(`content/docs/interface/bff/`), qui lancent tout le système.

## Développement

```bash
make help    # les tâches disponibles
make web     # construit l'application React (Node dans un conteneur)
make check   # formatage, analyse statique et tests
make lint    # golangci-lint (dans un conteneur)
make run     # le BFF, face à Contrats (18141) et Sinistres (18142)
```

## Licence

[MIT](LICENSE) : réutilisation libre, y compris commerciale, en gardant la
mention de copyright.
