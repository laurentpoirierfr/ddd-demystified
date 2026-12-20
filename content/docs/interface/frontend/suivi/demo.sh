#!/usr/bin/env bash
# Chapitre VI.2.2 : l'espace assuré dans un vrai navigateur (Chromium sans
# interface, piloté par Puppeteer), pendant que la saga du chapitre V.5 fait
# avancer un dossier sans l'assuré (système des chapitres V.4 à VI.1).
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, et Docker ou Podman. Dure un peu plus d'une minute ; les
# durées varient d'un passage à l'autre.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_indemnisation
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
navigateur "$(dirname "$0")/suivi.js"
