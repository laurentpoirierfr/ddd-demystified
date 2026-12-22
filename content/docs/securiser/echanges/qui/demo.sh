#!/usr/bin/env bash
# Chapitre VII.6.1 : qui parle à qui ? Le système du chapitre VII.5, et
# quatre attaques de quelqu'un qui atteint le réseau des services : l'API
# sans son sidecar, le topic contrats, les commandes pour Indemnisation.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../attaques.sh"
preparer_autorisation

echo "== 1. Appeler l'API Contrats sans son sidecar"
attaque_directe
echo
echo "== 2. Publier un contrat dans le journal contrats"
attaque_contrat
echo
echo "== 3. Écouter les commandes pour Indemnisation"
ecouter
regler_un_dossier
entendu
echo
echo "== 4. Demander soi-même un virement"
attaque_virement
