#!/usr/bin/env bash
# Fait entrer les espaces de noms assurance et traefik dans le maillage
# ambient (chapitre VIII.10), avec les politiques d'autorisation par
# identité, ou les en sort (le waypoint compris). Le reste du livre tourne
# hors du maillage.
#   ./maillage.sh [CONTEXTE] [entrer|sortir]
set -euo pipefail
CONTEXTE=${1:-ddd-demystified}
GESTE=${2:-entrer}
ICI=$(cd "$(dirname "$0")" && pwd)
K=(kubectl --context="$CONTEXTE")
case $GESTE in
  entrer)
    "${K[@]}" apply -f "$ICI/maillage.yaml" -f "$ICI/autorisations.yaml" >/dev/null
    "${K[@]}" label namespace assurance traefik istio.io/dataplane-mode=ambient --overwrite >/dev/null ;;
  sortir)
    "${K[@]}" label namespace assurance traefik istio.io/dataplane-mode- >/dev/null
    "${K[@]}" delete -f "$ICI/waypoint.yaml" -f "$ICI/autorisations.yaml" -f "$ICI/maillage.yaml" \
      --ignore-not-found >/dev/null ;;
  *) echo "usage : $0 [CONTEXTE] [entrer|sortir]" >&2; exit 2 ;;
esac
