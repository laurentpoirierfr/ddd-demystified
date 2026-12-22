#!/usr/bin/env bash
# Chapitre VII.6.3 : signer les faits, valider à l'entrée. Contrats signe
# ses événements, Sinistres n'applique que ceux dont la signature est
# bonne ; NATS n'accepte que les comptes des services. Les quatre attaques
# de VII.6.1, et une cinquième : un vrai événement copié et modifié.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
SIGNATURE=true
NATS_COMPTES=true
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../attaques.sh"
preparer_autorisation

echo "== Un vrai événement de Contrats, signé"
vrai_evenement H-1042 |
  jq -r '.headers[] | select(.key | test("ce_type|ce_subject|ce_signature")) | "  \(.key) : \(.value)"' | sort |
  sed -E 's/(ed25519:[0-9a-f]{8}:.{16}).*/\1…/'
echo
echo "== 2. Publier un contrat dans le journal contrats"
attaque_contrat
echo
echo "== 5. Copier un vrai événement, et le modifier"
attaque_copie
echo
echo "== La DLQ des couvertures : ce que Sinistres a refusé"
dlq
echo
echo "== Le bilan des attaques de VII.6.1"
echo "  1. appeler l'API sans son sidecar"
attaque_directe | head -1 | sed 's/: 200/: 200, toujours (le réseau : chapitre VIII.4)/'
echo "  3. écouter les commandes pour Indemnisation"
ecouter
regler_un_dossier
entendu
echo "  4. demander soi-même un virement"
attaque_virement
