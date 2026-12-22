#!/usr/bin/env bash
# Chapitre VII.5.3 : effacer ce qu'on ne peut pas réécrire. Les gestes de
# VII.5.2, avec le coffre, puis l'oubli de Mme Martin : la base de Contrats
# réécrite, la clé de H-1042 détruite. Ce qu'il en reste, lieu par lieu.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
COFFRE=true
. "$(dirname "$0")/../../tracer/scenario.sh"
. "$(dirname "$0")/../inventaire.sh"
court() { sed -E 's/(coffre:v1:.{12})[A-Za-z0-9+\/]+/\1…/g'; }
messages() { rpk topic consume contrats -o start -o :end -f '%v\n' 2>/dev/null | jq -c 'select(.contrat == "H-1042")' | wc -l; }
AVANT=$(messages)

echo "== L'oubli de Mme Martin, assurée du contrat H-1042"
oubli H-1042 | sed 's/^/  /'
echo
echo "== Les données personnelles de Mme Martin, lieu par lieu, après l'oubli"
inventaire
echo
echo "== Le journal contrats n'a pas été réécrit"
echo "  messages de H-1042 : $AVANT avant l'oubli, $(messages) après"
rpk topic consume contrats -o start -o :end -f '%v\n' 2>/dev/null | jq -c 'select(.contrat == "H-1042" and .assure) | {contrat, assure}' | court | sed 's/^/  /'
echo
echo "== Ce que lisent les services : le contrat et le dossier, sans la personne"
en lefebvre GET "$C/H-1042"
echo "  contrat H-1042 ($CODE) : assuré « $(echo "$CORPS" | jq -r '.assure.nom') », $(echo "$CORPS" | jq -r '.garanties | length') garanties, version $(echo "$CORPS" | jq -r '.version')"
en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-1042"
echo "  couverture H-1042 ($CODE) : courriel « $(echo "$CORPS" | jq -r '.courriel') », adresse « $(echo "$CORPS" | jq -r '.adresse') », $(echo "$CORPS" | jq -r '.garanties | length') garanties"
en lefebvre GET "$S/$D"
echo "  dossier $D ($CODE) : $(echo "$CORPS" | jq -r '"\(.etat), indemnité \(.indemnite_centimes / 100) €, IBAN « \(.iban) », \(.historique | length) faits"')"
en martin GET "$S/$D"
echo "  le même, demandé par Mme Martin : $CODE"
echo
echo "== Le journal d'audit de Sinistres, toujours intact"
journal_audit sinistres -verifier | sed 's/^/  /'
journal_audit sinistres -objet "$D" | grep ' martin ' | sed 's/^/  /'
