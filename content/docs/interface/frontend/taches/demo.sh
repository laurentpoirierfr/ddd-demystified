#!/usr/bin/env bash
# Chapitre VI.2.1 : l'application de l'espace assuré, organisée par tâche.
# Ce qu'elle appelle pendant un parcours (dans un vrai navigateur, piloté par
# Puppeteer), au regard de tout ce que Contrats et Sinistres offrent ; et ce
# qu'elle pèse (système des chapitres V.4 à VI.1).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
avant_c=$(wc -l < "$BIN/contrats-api.log")
avant_s=$(wc -l < "$BIN/sinistres-api.log")

navigateur "$(dirname "$0")/taches.js"
cp "$BIN/sortie/ecran.png" "$(dirname "$0")/ecran.png"

echo
echo "== Ce que Contrats et Sinistres ont reçu pendant ce parcours"
for s in contrats-api:$avant_c sinistres-api:$avant_s; do
  tail -n +$((${s#*:} + 1)) "$BIN/${s%%:*}.log" | jq -r 'select(.msg == "request") | "\(.method) \(.path)"' |
    sed -E 's/\?.*//' | sort | uniq -c | sed "s/^ */  ${s%%:*}  /"
done

echo
echo "== Les opérations qu'offrent leurs API (OpenAPI), et celles que l'espace assuré atteint"
for m in contrats sinistres; do
  printf '  %-10s %2d opérations : %s\n' "$m" "$(grep -c 'operationId:' "$RACINE/exemples/$m/api/openapi.yaml")" \
    "$(grep 'operationId:' "$RACINE/exemples/$m/api/openapi.yaml" | awk '{print $2}' | paste -sd' ')"
done

echo
echo "== L'application, par tâche (lignes, tests exclus)"
cd "$RACINE/exemples/espace-assure/frontend/src"
for f in espace/EspacePage.tsx espace/Garanties.tsx espace/Sinistres.tsx espace/suivi.ts espace/Declarer.tsx api.ts; do
  printf '  %-24s %4d\n' "$f" "$(wc -l < "$f")"
done
printf '  %-24s %4d\n' "le reste (routes, pages)" "$(cat App.tsx main.tsx navigation.ts router.tsx useApi.ts pages.tsx | wc -l)"
js=$(ls ../dist/assets/*.js)
echo "  JavaScript livré au navigateur : $(($(wc -c < "$js") / 1024)) Kio, $(($(gzip -9c "$js" | wc -c) / 1024)) Kio compressé"
