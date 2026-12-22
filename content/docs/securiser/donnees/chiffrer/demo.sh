#!/usr/bin/env bash
# Chapitre VII.5.2 : sceller les données personnelles. Les mêmes gestes
# qu'en VII.5.1, avec le coffre : ce qu'en garde chaque lieu, ce que lit
# chaque service, et ce que voit qui n'a que la base de Sinistres.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
COFFRE=true
. "$(dirname "$0")/../../tracer/scenario.sh"
. "$(dirname "$0")/../inventaire.sh"
# court : une valeur scellée, coupée pour tenir sur une ligne.
court() { sed -E 's/(coffre:v1:.{12})[A-Za-z0-9+\/]+/\1…/g'; }

echo "== Les données personnelles de Mme Martin, lieu par lieu, avec le coffre"
inventaire
echo
echo "== Le fait publié contrat.souscrit.v1 de H-1042, dans le journal contrats"
rpk topic consume contrats -o start -o :end -f '%v\n' 2>/dev/null | jq -c 'select(.contrat == "H-1042" and .assure) | {contrat, assure, bien, effet}' | court | sed 's/^/  /'
echo
echo "== La base de Sinistres : la couverture et le dossier, tels qu'écrits"
sql sinistres "SELECT contrat, document->>'courriel', document->>'adresse' FROM couvertures WHERE contrat = 'H-1042'" | court | sed 's/^/  couverture : /'
sql sinistres "SELECT numero, document->>'iban' FROM sinistres" | court | sed 's/^/  dossier    : /'
echo
echo "== Ce que lisent les services, eux, avec la clé du contrat"
en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-1042"
echo "  couverture H-1042 ($CODE) : $(echo "$CORPS" | jq -r '"\(.courriel), \(.adresse)"')"
en martin GET "$S/$D"
echo "  dossier $D, lu par Mme Martin ($CODE) : $(echo "$CORPS" | jq -r '"\(.etat), IBAN \(.iban)"')"
echo
echo "== La base de Sinistres seule, sans le coffre (une sauvegarde volée)"
docker exec "$PG" pg_dump -U postgres sinistres >"$BIN/sinistres.sql"
echo "  $(wc -l <"$BIN/sinistres.sql") lignes ; IBAN complets : $(iban <"$BIN/sinistres.sql") ; courriels de Mme Martin : $(grep -c martin@example.com "$BIN/sinistres.sql")"
echo "  clés dans la base coffre : $(sql coffre "SELECT count(*) FROM cles") ($(sql coffre "SELECT string_agg(sujet, ', ' ORDER BY sujet) FROM cles"))"
