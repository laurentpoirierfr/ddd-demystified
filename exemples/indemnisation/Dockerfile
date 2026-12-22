# syntax=docker/dockerfile:1
#
# L'image du simulateur d'Indemnisation (chapitre V.5) :
#
#   docker build -t indemnisation .
#
# Deux étapes : Go compile un binaire statique, l'image finale ne contient que
# lui. INDEMNISATION_POSTGRES_URL et INDEMNISATION_NATS_URL sont passés par
# l'environnement.

ARG GO_VERSION=1.27

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:${GO_VERSION} AS build
WORKDIR /src
# Les modules dans une couche, qui ne change qu'avec go.mod ou go.sum (pas
# de cache monté : voir le chapitre VIII.1.3).
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/indemnisation .

# --- Exécution -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/indemnisation /app/indemnisation
# La sonde écoute sur toutes les interfaces : en conteneur, la boucle locale
# n'est joignable que du conteneur lui-même.
ENV INDEMNISATION_HTTP=:8090
EXPOSE 8090
USER nonroot:nonroot
ENTRYPOINT ["/app/indemnisation"]
