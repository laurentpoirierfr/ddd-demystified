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

ARG GO_VERSION=1.27

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:${GO_VERSION} AS build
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
FROM gcr.io/distroless/static-debian13:nonroot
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
