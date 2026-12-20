#!/usr/bin/env bash
# Chapitre VI.4.2 : les parcours de bout en bout de l'espace assuré, écrits
# avec Playwright (exemples/espace-assure/frontend/e2e), joués dans Chromium
# devant le système complet des chapitres V.4 à VI.3.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, et Docker ou Podman. Les durées varient d'un passage à
# l'autre.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_indemnisation
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done

echo "== Les parcours, devant le vrai système"
parcours 2>&1 | sed -E 's/\x1b\[[0-9;]*m//g' | grep -E '✓|✘|passed|failed|Error|expect' | sed -E 's/^ +/  /'
