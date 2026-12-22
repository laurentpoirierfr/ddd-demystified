# syntax=docker/dockerfile:1
#
# L'image du service du menu (chapitre VII.7) :
#
#   docker build --build-arg VERSION=1.0.0 -t menu .
#
# Deux étapes : Go compile un binaire statique, l'image finale ne contient que
# lui. Les migrations sont embarquées dans le binaire. POSTGRES_URL et
# AUTH_ISSUER sont passés par l'environnement.

ARG GO_VERSION=1.27

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:${GO_VERSION} AS build
WORKDIR /src
# Les modules dans une couche, qui ne change qu'avec go.mod ou go.sum (pas
# de cache monté : voir le chapitre VIII.1.3).
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/menu ./cmd/menu

# --- Exécution -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/menu /app/menu
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/menu"]
