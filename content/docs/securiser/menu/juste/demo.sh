#!/usr/bin/env bash
# Chapitre VII.7.3 : garder le menu juste. L'historique que remplissent les
# migrations, un changement fait à la main, une route retirée de
# l'application que le test repère, et un rôle retiré dans Keycloak.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman (le test du menu démarre son
# propre PostgreSQL par Testcontainers).
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../menu.sh"
export DOCKER_HOST=${DOCKER_HOST:-unix://$XDG_RUNTIME_DIR/podman/podman.sock} TESTCONTAINERS_RYUK_DISABLED=true
preparer_autorisation

echo "== L'historique, tel que les migrations l'ont rempli"
sql menu "SELECT 'migration ' || migration, table_, operation, count(*) || ' ligne(s)' FROM historique
  GROUP BY 1, 2, 3 ORDER BY 1, 2" | column -t -s '|' | sed 's/^/  /'
echo
echo "== Un changement à la main, hors migration"
sql menu "UPDATE entrees SET libelle = 'Mes polices' WHERE application = 'espace' AND chemin = '/contrats'" >/dev/null
sql menu "SELECT seq, par, coalesce('migration ' || migration, 'hors migration'), operation, (avant->>'libelle') || ' → ' || (apres->>'libelle')
  FROM historique ORDER BY seq DESC LIMIT 1" | column -t -s '|' | sed 's/^/  /'
for q in "UPDATE historique SET par = 'personne'" "DELETE FROM historique" "TRUNCATE historique"; do
  echo "  $(col "$q" 38) → $(sql menu "$q" 2>&1 | grep -o 'ERROR: .*' | sed 's/ (.*//')"
done
echo
echo "== Une route retirée de l'application, le menu encore dessus"
ROUTES=$RACINE/exemples/espace-assure/frontend/src/routes.json
jq -c 'map(select(.chemin != "/devis"))' "$ROUTES" >"$BIN/routes.json"
echo "  routes.json, sans /devis : $(jq -r 'map(.chemin) | join(" ")' "$BIN/routes.json")"
cd "$RACINE/exemples/menu" || exit 1
ROUTES_JSON=$BIN/routes.json go test -count=1 -run TestMenuMeneAuxRoutes ./internal/postgres/ 2>&1 |
  grep -E "ne mène|^(ok|FAIL)\s" | sed -E 's/^\s+postgres_test.go:[0-9]+: /  /; s/^(ok|FAIL)\s+\S+.*/  \1/'
echo "  avec le vrai routes.json :"
go test -count=1 -run TestMenuMeneAuxRoutes ./internal/postgres/ 2>&1 | grep -E "^(ok|FAIL)\s" | sed -E 's/^(ok|FAIL)\s+\S+.*/  \1/'
echo
echo "== Un rôle retiré : le menu suit le jeton, comme les services"
AVANT=$(jeton martin)
docker exec "$KC" /opt/keycloak/bin/kcadm.sh config credentials --server http://localhost:8080 \
  --realm master --user admin --password admin >/dev/null 2>&1
docker exec "$KC" /opt/keycloak/bin/kcadm.sh remove-roles -r assurance --uusername martin --rolename assure
echo "  le rôle assure est retiré à Mme Martin dans Keycloak"
APRES=$(jeton martin)
JETONS[martin]=$AVANT
en martin GET "$SIDECAR_CONTRATS/v1/contrats"
echo "  ancien jeton : menu $(menu_de x "$AVANT") ; Contrats $CODE"
JETONS[martin]=$APRES
en martin GET "$SIDECAR_CONTRATS/v1/contrats"
echo "  nouveau      : menu $(menu_de x "$APRES") ; Contrats $CODE"
echo "  un jeton reste valable $(revendications "$AVANT" | jq '.exp - .iat') s après sa délivrance"
echo
echo "== Le menu est propre à la personne : aucun cache partagé ne le garde"
curl -s -D - -o /dev/null -H "Authorization: Bearer $APRES" "$MENU/v1/menu/espace" | grep -iE '^(cache-control|vary):' | tr -d '\r' | sed 's/^/  /'
arreter
