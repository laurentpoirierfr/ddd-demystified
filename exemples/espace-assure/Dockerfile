# syntax=docker/dockerfile:1
#
# Une image par binaire, à partir du même Dockerfile :
#
#   docker build --build-arg APP=bff         --build-arg VERSION=1.0.0 -t espace-assure-bff .
#
# Trois étapes : Node construit l'application React, Go compile le binaire en
# l'embarquant, et l'image finale ne contient que le binaire statique (pas
# de shell, pas de configuration, utilisateur non root).

# Les images de base sont épinglées par leur empreinte (chapitre VIII.6) :
# une étiquette comme golang:1.27 change de contenu sans prévenir, une
# empreinte jamais. L'étiquette reste pour le lecteur et pour Renovate, qui
# propose les mises à jour.

# --- Application React --------------------------------------------------------
FROM docker.io/library/node:24.24.0-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS web
WORKDIR /web
# Les dépendances d'abord : cette couche ne change qu'avec package-lock.json.
COPY frontend/package.json frontend/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
WORKDIR /src
COPY go.mod go.sum ./
# Les modules vont dans cette couche, pas dans un cache monté : un cache
# monté vit hors de l'image, sans contrôle. Sous /var/tmp, le nettoyage
# du système y a effacé les fichiers des modules en laissant leurs
# dossiers, et Go les a crus complets (chapitre VIII.1.3).
RUN go mod download
COPY . .
# Le build de l'application, embarqué par frontend/embed.go (go:embed).
COPY --from=web /web/dist ./frontend/dist
ARG APP=bff
ARG VERSION=dev
# CGO_ENABLED=0 : un binaire statique, qui tourne sans libc (distroless/static).
# Pas de cache de compilation monté non plus : Go y garde l'index de chaque
# module, calculé ici sur les modules tronqués, et il l'aurait cru encore.
RUN CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X github.com/laurentpoirierfr/ddd-demystified/exemples/espace-assure/internal/platform/version.Version=${VERSION}" \
      -o /out/app ./cmd/${APP}

# --- Exécution -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG PORT=8080
WORKDIR /app
COPY --from=build /out/app /app/app
# Pas de configs/bff.yaml : ses routes visent les services du poste de
# développement. Le déploiement donne la table de routage par
# l'environnement (ROUTES_CONTRATS_TARGET…, chapitre VIII.1.2).
# En conteneur, le journal est en JSON, pour les collecteurs.
ENV LOG_FORMAT=json
EXPOSE ${PORT}
USER nonroot:nonroot
ENTRYPOINT ["/app/app"]
