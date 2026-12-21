#!/usr/bin/env bash
# Chapitre VII.2.2 : le BFF garde les jetons. Les gestes de VII.1.2 depuis
# Internet, rejoués sans session ; puis, dans Chromium, ce que détient le
# navigateur de Mme Martin, une page piégée sur un autre port, et la
# déconnexion.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
demarrer || exit 1
demarrer_securise
AUTRE='{"numero":"H-2077","assure":{"nom":"Paul Durand","courriel":"durand@example.com"},
  "bien":{"adresse":"3 place du Marché, Nantes","valeur_centimes":25000000},"effet":"2026-02-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":12000000}]}'
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
appel POST "$CONTRATS/v1/contrats" "$AUTRE" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done

echo "== Depuis Internet, sans session : les gestes du chapitre VII.1.2"
appel GET "$ESPACE/api/contrats"
echo "  lister les contrats           : $CODE"
appel GET "$ESPACE/api/espace/H-2077"
echo "  l'espace de M. Durand         : $CODE"
appel POST "$ESPACE/api/espace/H-1042/sinistres" \
  '{"nature":"degat-des-eaux","survenu_le":"2026-04-02","iban":"FR28 3000 4000 0312 3456 7890 15"}'
echo "  déclarer chez Mme Martin      : $CODE $(echo "$CORPS" | jq -r .detail)"
echo

# La page piégée : un formulaire qui se soumet seul, vers le BFF, depuis un
# autre port de la même machine (127.0.0.1:18199).
PIEGE_DIR=$(mktemp -d)
cat >"$PIEGE_DIR/piege.html" <<HTML
<form method="POST" enctype="text/plain" action="$ESPACE/api/espace/H-1042/sinistres">
<input name='{"nature":"vol","survenu_le":"2026-04-02","iban":"FR28 3000 4000 0312 3456 7890 15","x":"' value='"}'>
</form><script>document.forms[0].submit()</script>
HTML
python3 -m http.server 18199 --bind 127.0.0.1 -d "$PIEGE_DIR" >/dev/null 2>&1 &
PIDS[piege]=$!
for _ in $(seq 50); do curl -s -o /dev/null "http://127.0.0.1:18199/piege.html" && break; sleep 0.1; done
docker run --rm --network host -e HOME=/tmp -e ESPACE="$ESPACE" -e PIEGE=http://127.0.0.1:18199 \
  --volume "$ICI:/usr/src/app/demo:ro" "$NAVIGATEUR" node demo/session.js || exit 1
rm -rf "$PIEGE_DIR"

echo
echo "== Ce que le sidecar de Sinistres a vu passer"
vu_par_sidecar sinistres
