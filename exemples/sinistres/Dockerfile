# syntax=docker/dockerfile:1
#
# Une image par binaire, à partir du même Dockerfile :
#
#   docker build --build-arg APP=api    --build-arg VERSION=1.2.0 -t sinistres-api .
#   docker build --build-arg APP=worker --build-arg VERSION=1.2.0 -t sinistres-worker .
#
# L'image finale ne contient que le binaire statique : pas de shell, pas de
# gestionnaire de paquets, pas de configuration, un utilisateur non root. La
# configuration et les secrets (POSTGRES_URL…) viennent de l'environnement.

# Les images de base sont épinglées par leur empreinte (chapitre VIII.6) :
# une étiquette comme golang:1.27 change de contenu sans prévenir, une
# empreinte jamais. L'étiquette reste pour le lecteur et pour Renovate, qui
# propose les mises à jour.

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
WORKDIR /src

# Les dépendances d'abord : cette couche ne change que si go.mod ou go.sum
# changent, et se réutilise d'une construction à l'autre.
COPY go.mod go.sum ./
# Les modules vont dans cette couche, pas dans un cache monté : un cache
# monté vit hors de l'image, sans contrôle. Sous /var/tmp, le nettoyage
# du système y a effacé les fichiers des modules en laissant leurs
# dossiers, et Go les a crus complets (chapitre VIII.1.3).
RUN go mod download

COPY . .
ARG APP=api
ARG VERSION=dev
# CGO_ENABLED=0 : un binaire statique, qui tourne sans libc (distroless/static).
# -trimpath et -s -w : des chemins neutres et un binaire sans symboles de
# débogage, plus petit.
# Pas de cache de compilation monté non plus : Go y garde l'index de chaque
# module, calculé ici sur les modules tronqués, et il l'aurait cru encore.
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X github.com/laurentpoirierfr/ddd-demystified/exemples/sinistres/internal/platform/version.Version=${VERSION}" \
      -o /out/app ./cmd/${APP}

# --- Exécution -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG APP=api
ARG PORT=8080

WORKDIR /app
COPY --from=build /out/app /app/app
# Pas de configs/<app>.yaml : c'est la configuration du développement
# (identifiants de compose.yaml, collecteur sur localhost). L'image garde les
# valeurs par défaut du code ; le déploiement donne le reste par
# l'environnement (chapitre VIII.1.2).

# En conteneur, le journal est en JSON, pour les collecteurs.
ENV LOG_FORMAT=json
EXPOSE ${PORT}
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]
