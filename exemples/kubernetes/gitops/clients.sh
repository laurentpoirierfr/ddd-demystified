#!/usr/bin/env bash
# Les secrets des clients du realm du livre, au format KC_CLIENT_<CLIENT>=…
# (chapitre VIII.11) : le contenu du Secret keycloak-clients, que Keycloak
# lit pour résoudre les renvois du realm publié dans le dépôt.
set -euo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
jq -r '.clients[] | select(.secret) | "KC_CLIENT_\(.clientId | ascii_upcase | gsub("-"; "_"))=\(.secret)"' \
  "$ICI/../../securite/keycloak/assurance-realm.json"
