#!/usr/bin/env bash
# Chapitre VII.6.2 : un compte par service sur NATS. Les attaques 3 et 4 de
# VII.6.1, contre un NATS qui n'accepte que Sinistres et Indemnisation,
# chacun limité à ses sujets.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
NATS_COMPTES=true
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../attaques.sh"
preparer_autorisation

echo "== 3. Écouter les commandes pour Indemnisation, sans compte"
ecouter
regler_un_dossier
entendu
echo
echo "== 4. Demander soi-même un virement, sans compte"
attaque_virement
echo
echo "== 4 bis. Le même, avec le compte d'Indemnisation (volé, ou Indemnisation compromis)"
NATS_IDENTITE="indemnisation:$NATS_MDP_INDEMNISATION" attaque_virement
echo
echo "== Les comptes, vus par le serveur"
curl -s "http://127.0.0.1:$NATS_MONITOR/connz?auth=1" | jq -r '.connections[] | "  \(.authorized_user // "anonyme") : \(.name)"' | sort | uniq -c
