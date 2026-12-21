#!/usr/bin/env bash
# Chapitre VII.4.2 : le journal d'audit. Après les mêmes gestes qu'en
# VII.4.1, ce qu'en retiennent les journaux de Contrats et de Sinistres.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../scenario.sh"

echo "== Le journal d'audit de Contrats"
journal_audit contrats
echo
echo "== Le journal d'audit de Sinistres"
# Les lectures permises ne sont pas consignées (M. Lefebvre lit le dossier
# pour le suivre) ; les refusées le sont.
journal_audit sinistres
echo
echo "== Qui a porté le plafond incendie de H-1042 à 200 000 €, et sur quelle base ?"
sql contrats "SELECT acteur, array_to_string(roles, ', '), decision, coalesce(nullif(motif, ''), quoi)
  FROM audit WHERE geste = 'modifier-plafond' AND quoi LIKE '%200 000%' ORDER BY seq" |
  awk -F'|' '{ printf "  %-9s [%s] %s : %s\n", $1, $2, $3, $4 }'
echo
echo "== Ce que le journal ne garde pas : ni les jetons, ni l'IBAN en clair"
sql sinistres "SELECT count(*) FROM audit WHERE quoi ~ 'FR76 3000' OR quoi ~ 'eyJ'" | sed 's/^/  entrées avec un IBAN complet ou un jeton : /'
