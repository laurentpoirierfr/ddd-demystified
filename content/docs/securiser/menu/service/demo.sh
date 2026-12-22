#!/usr/bin/env bash
# Chapitre VII.7.2 : le service du menu. Sa table, le menu qu'il rend à
# chaque profil, les jetons qu'il refuse, et le même menu demandé au BFF,
# puis dans un navigateur, pour l'anonyme et pour Mme Martin.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../menu.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
preparer_autorisation

echo "== La table du menu (base menu)"
sql menu "SELECT e.ordre, e.chemin, e.libelle, string_agg(v.profil, ',' ORDER BY v.profil) AS profils
  FROM entrees e JOIN visibilite v USING (application, chemin)
  WHERE e.application = 'espace' GROUP BY 1, 2, 3 ORDER BY 1" | column -t -s '|' | sed 's/^/  /'
echo
echo "== Le menu que rend le service, profil par profil"
printf '  %-9s %s\n' "anonyme" "$(menu_de "")"
for p in martin lefebvre roussel; do
  printf '  %-9s %s\n' "$p" "$(menu_de "$p")"
done
echo
echo "== Les jetons qu'il refuse"
MARTIN=$(jeton martin)
echo "  $(col "le jeton de l'intranet (aud sans menu)" 40) $(menu_de x "$(jeton martin intranet)")"
echo "  $(col "celui de Mme Martin, rôle gestionnaire" 40) $(menu_de x "$(falsifier "$MARTIN" gestionnaire)")"
CORPS=$(curl -s -w '\n%{http_code}' -H "Authorization: Basic bWFydGluOm1hcnRpbg==" "$MENU/v1/menu/espace")
echo "  $(col "un mot de passe (Basic)" 40) ${CORPS##*$'\n'} $(echo "${CORPS%$'\n'*}" | jq -r .detail)"
echo "  le journal du service :"
jq -r 'select(.msg == "token refused") | "    " + (.err | sub("^jeton invalide : "; "") | .[0:90])' "$BIN/menu.log"
echo
echo "== Par le BFF, sans session"
curl -s "$ESPACE/api/menu/espace" | jq -r '"  GET  /api/menu/espace → \(.profils | join(",")) : \([.entrees[].libelle] | join(" · "))"'
echo "  POST /api/menu/espace → $(curl -s -o /dev/null -w '%{http_code}' -X POST "$ESPACE/api/menu/espace")"
echo
navigateur "$ICI/menu.js" || exit 1
cp "$BIN/sortie/"anonyme.png "$BIN/sortie/"martin.png "$ICI/"
arreter
