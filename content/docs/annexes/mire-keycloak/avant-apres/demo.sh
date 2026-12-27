#!/usr/bin/env bash
# Annexe D : la mire de connexion du realm « assurance », avant et après le
# thème de l'espace assuré (exemples/securite/themes/assurance). Keycloak
# seul, avec le thème monté dans le conteneur ; le thème choisi dans le
# realm par l'API d'administration ; les captures dans un vrai navigateur.
#   ./demo.sh > resultats.txt
# Nécessite curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
THEME=$RACINE/exemples/securite/themes/assurance

# Keycloak, comme au chapitre VII.2, avec un volume de plus : le thème, en
# lecture seule, dans le dossier où Keycloak cherche les thèmes.
docker rm -f "$KC" >/dev/null 2>&1
docker run -d --name "$KC" -p 18180:8080 \
  -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=admin \
  --volume "$RACINE/exemples/securite/keycloak:/opt/keycloak/data/import:ro,Z" \
  --volume "$THEME:/opt/keycloak/themes/assurance:ro,Z" \
  quay.io/keycloak/keycloak:26.8.4 start-dev --import-realm >/dev/null
for _ in $(seq 300); do
  [ "$(curl -s -o /dev/null -w '%{http_code}' "$ISSUER/.well-known/openid-configuration")" = 200 ] && break
  sleep 0.5
done

ADMIN=$(curl -s "$KEYCLOAK/realms/master/protocol/openid-connect/token" \
  -d grant_type=password -d client_id=admin-cli -d username=admin -d password=admin | jq -r .access_token)
admin() { curl -s -H "Authorization: Bearer $ADMIN" -H 'Content-Type: application/json' "$@"; }
realm() {
  admin "$KEYCLOAK/admin/realms/assurance" | jq -r '"  loginTheme \(.loginTheme // "(aucun : keycloak.v2, le défaut)") ; langues \(if .internationalizationEnabled then (.supportedLocales | join(",")) + ", par défaut " + .defaultLocale else "(non activées)" end)"'
}

echo "== Le thème dans le conteneur"
docker exec "$KC" sh -c 'cd /opt/keycloak/themes/assurance && find . -type f | sort' | sed 's/^/  /'
admin "$KEYCLOAK/admin/serverinfo" | jq -r '"  thèmes de connexion connus : " + ([.themes.login[].name] | sort | join(", "))'

echo
echo "== Avant : le realm assurance tel qu'importé"
realm
navigateur "$ICI/mire.js" avant sombre || exit 1

echo
echo "== Le realm choisit le thème, et le français"
admin -X PUT "$KEYCLOAK/admin/realms/assurance" -o /dev/null -w '  PUT /admin/realms/assurance → %{http_code}\n' \
  -d '{"loginTheme":"assurance","internationalizationEnabled":true,"supportedLocales":["fr"],"defaultLocale":"fr"}'
realm

echo
echo "== Après"
navigateur "$ICI/mire.js" apres sombre clair || exit 1

cp "$BIN"/sortie/*.png "$ICI/"
