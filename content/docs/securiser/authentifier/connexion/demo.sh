#!/usr/bin/env bash
# Chapitre VII.2.1 : Keycloak et le realm « assurance » ; la connexion de
# Mme Martin dans un vrai navigateur (Chromium), page par page ; puis ce que
# contiennent les jetons, pour trois personnes.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
demarrer || exit 1
demarrer_securise
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null

echo "== Le realm assurance"
jq -r '"  rôles     : " + ([.roles.realm[].name] | join(", ")),
  "  clients   : " + ([.clients[].clientId] | join(", ")),
  "  personnes : " + ([.users[] | "\(.username) (\(.realmRoles | join(",")))"] | join(", "))' \
  "$RACINE/exemples/securite/keycloak/assurance-realm.json"
echo
navigateur "$ICI/connexion.js" || exit 1
cp "$BIN/sortie/connexion.png" "$ICI/"

echo
echo "== Ce que contiennent les jetons de Mme Martin"
ID=$(jeton martin banc-essai id_token)
ACCES=$(jeton martin)
revendications "$ID" | jq -r '"  jeton d'"'"'identité : typ \(.typ), aud \(.aud), \(.name) <\(.email)>, valable \(.exp - .iat) s"'
revendications "$ACCES" | jq -r '"  jeton d'"'"'accès    : typ \(.typ), aud \(.aud | join(",")), rôles \(.realm_access.roles | join(",")), valable \(.exp - .iat) s"'
echo
echo "== Le jeton d'accès, pour chaque population"
for p in martin lefebvre roussel; do
  revendications "$(jeton $p)" | jq -r '"  \(.preferred_username | . + " " * (9 - length)) rôles \(.realm_access.roles | map(select(. == "assure" or . == "gestionnaire" or . == "expert")) | join(","))"'
done
