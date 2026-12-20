#!/usr/bin/env bash
# Chapitre VI.3.3 : les refus du métier, de Sinistres à l'écran. Le problème
# (RFC 9457) que Sinistres renvoie, tel que le BFF le relaie ; puis le
# formulaire de déclaration dans un vrai navigateur (Puppeteer) : chaque
# refus sous le champ qu'il nomme (système des chapitres V.4 à VI.2).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done

echo "== Un IBAN dont la clé est fausse : la réponse du BFF"
appel POST "$ESPACE/api/espace/H-1042/sinistres" '{"nature":"degat-des-eaux","survenu_le":"2026-04-02","iban":"FR76 3000 6000 0112 3456 7890 198"}'
echo "$CODE"
echo "$CORPS" | jq .
echo
echo "== Un sinistre survenu dans le futur : le type et le champ"
appel POST "$ESPACE/api/espace/H-1042/sinistres" '{"nature":"degat-des-eaux","survenu_le":"2099-01-01","iban":"FR76 3000 6000 0112 3456 7890 189"}'
echo "$CODE $(echo "$CORPS" | jq -c '{type, errors: [.errors[] | .location]}')"
echo
echo "== Une saisie que le contrat du BFF refuse lui-même (nature inconnue) : le même format"
appel POST "$ESPACE/api/espace/H-1042/sinistres" '{"nature":"tempete","survenu_le":"2026-04-02","iban":"FR76 3000 6000 0112 3456 7890 189"}'
echo "$CODE $(echo "$CORPS" | jq -c '{title, errors: [.errors[] | {location, message}]}')"
echo
navigateur "$(dirname "$0")/refus.js"
cp "$BIN/sortie/refus.png" "$(dirname "$0")/refus.png"
