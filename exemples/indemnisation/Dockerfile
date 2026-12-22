# syntax=docker/dockerfile:1
#
# L'image du simulateur d'Indemnisation (chapitre V.5) :
#
#   docker build -t indemnisation .
#
# Deux étapes : Go compile un binaire statique, l'image finale ne contient que
# lui. INDEMNISATION_POSTGRES_URL et INDEMNISATION_NATS_URL sont passés par
# l'environnement.

# Les images de base sont épinglées par leur empreinte (chapitre VIII.6) :
# une étiquette comme golang:1.27 change de contenu sans prévenir, une
# empreinte jamais. L'étiquette reste pour le lecteur et pour Renovate, qui
# propose les mises à jour.

# --- Compilation ---------------------------------------------------------------
FROM docker.io/library/golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
WORKDIR /src
# Les modules dans une couche, qui ne change qu'avec go.mod ou go.sum (pas
# de cache monté : voir le chapitre VIII.1.3).
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/indemnisation .

# --- Exécution -----------------------------------------------------------------
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/indemnisation /app/indemnisation
# La sonde écoute sur toutes les interfaces : en conteneur, la boucle locale
# n'est joignable que du conteneur lui-même.
ENV INDEMNISATION_HTTP=:8090
EXPOSE 8090
USER nonroot:nonroot
ENTRYPOINT ["/app/indemnisation"]
