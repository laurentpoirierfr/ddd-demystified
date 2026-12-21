#!/usr/bin/env bash
# Chapitre VII.4.1 : qui a décidé ? Après les gestes du chapitre VII.3, ce
# que gardent les traces qui existaient déjà : le fait publié, l'historique
# du dossier, le journal de l'API, celui du sidecar.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../scenario.sh"

echo "== Le fait publié : contrat.plafond-modifie.v1, dans le journal contrats"
# Les deux derniers : Mme Garnier relève le plafond, M. Lefebvre le ramène.
# (Sans l'identifiant et la date du message, qui changent à chaque passage.)
rpk topic consume contrats -n 4 -f '%h{%k=%v }\t%v\n' 2>/dev/null | tail -2 |
  while IFS=$'\t' read -r metadata data; do
    echo "  metadata : $(echo "$metadata" | tr ' ' '\n' | grep '^ce_\(type\|source\|subject\)=' | sort | paste -sd ' ')"
    echo "  data     : $(echo "$data" | jq -c 'del(.le)')"
  done
echo
echo "== L'historique du dossier $D"
en lefebvre GET "$S/$D"
echo "$CORPS" | jq -r '.historique[] | "  " + .quoi'
echo
echo "== Le journal de l'API Contrats : les requêtes sur le plafond"
jq -r 'select(.msg == "request" and (.path | test("plafond"))) | "  \(.method) \(.path) \(.status)"' "$BIN/contrats-api.log"
echo "  champs d'une ligne : $(jq -r 'select(.msg == "request") | keys | join(", ")' "$BIN/contrats-api.log" | head -1)"
echo
echo "== Le journal du sidecar de Contrats"
vu_par_sidecar contrats | grep plafond
echo
echo "== Le journal du sidecar de Sinistres"
# Sans les lectures de M. Lefebvre, qui attend que le dossier avance
# (leur nombre varie d'un passage à l'autre).
vu_par_sidecar sinistres | grep -v 'couvertures\|GET  /v1/sinistres/{numero} *200  lefebvre'

