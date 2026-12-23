#!/usr/bin/env bash
# VIII.8.1 : une erreur humaine, réparée par une restauration à un instant
# donné. Un DELETE sans la bonne condition efface la garantie dommages
# électriques de tous les contrats ; le système continue de servir. L'instance restaurée à côté,
# à l'instant d'avant, rend les lignes perdues, et seulement elles.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../reprise.sh"
installer >/dev/null || exit 1
ouvrir || exit 1
trap 'jeter; fermer; rm -f "$SORTIE_RESTAURATION"' EXIT
T=$(jeton lefebvre)
DE=dommages-electriques
de() { vivante contrats "SELECT count(*) FROM garanties WHERE nature = '$DE'"; }

echo "== La nuit : une sauvegarde de base"
sauvegarder sauvegarde-postgres | sed 's/^/  /'
ligne "journaux archivés" "$(vivante postgres "SELECT archived_count FROM pg_stat_archiver") segments, échecs : $(vivante postgres "SELECT failed_count FROM pg_stat_archiver")"

echo
echo "== Le matin : une correction à la main, sans la bonne condition"
ligne "garanties dommages électriques" "$(de), sur $(vivante contrats "SELECT count(*) FROM contrats") contrats"
AVANT=$(vivante contrats "SELECT now()")
sleep 1
# Voulu : la garantie d'un seul contrat. Écrit : celle de tous.
ligne "DELETE, sans le numéro du contrat" "$(vivante contrats "DELETE FROM garanties WHERE nature = '$DE' RETURNING 1" | wc -l) lignes"
ligne "garanties dommages électriques" "$(de)"
N=$(numero)
appel "$T" POST "$API/v1/contrats" "$(souscription "$N" "$INCENDIE,$CATNAT,$ELECTRIQUES")"
ligne "souscrire $N, ensuite" "$CODE, avec la garantie"

echo
echo "== Restaurer à côté, à l'instant d'avant"
archiver || exit 1
restaurer "$AVANT" || exit 1
ligne "durée de la restauration" "$RESTAURATION s"
ligne "dans l'instance restaurée" "$(restauree contrats "SELECT count(*) FROM garanties WHERE nature = '$DE'")"
ligne "$N, dans cette instance" "$([ "$(restauree contrats "SELECT count(*) FROM contrats WHERE numero = '$N'")" = 0 ] && echo absent || echo présent)"

echo
echo "== Reprendre les lignes perdues, et seulement elles"
# Les lignes de l'instance restaurée dont le contrat existe encore, et
# qui manquent à l'instance qui tourne.
{
  echo "CREATE TEMP TABLE perdues (LIKE garanties);"
  echo "COPY perdues FROM STDIN;"
  restauree contrats "COPY (SELECT * FROM garanties WHERE nature = '$DE') TO STDOUT"
  echo '\.'
  echo "INSERT INTO garanties SELECT p.* FROM perdues p JOIN contrats c USING (numero)"
  echo "  ON CONFLICT (numero, nature) DO NOTHING;"
} | "${KA[@]}" exec -i postgres-0 -c postgres -- psql -U postgres -q -d contrats -v ON_ERROR_STOP=1 | sed 's/^/  /'
ligne "garanties dommages électriques" "$(de)"
ligne "$N" "$(vivante contrats "SELECT count(*) FROM garanties WHERE numero = '$N'") garanties, gardées"
appel "$T" GET "$API/v1/contrats/$N"
ligne "lu par l'API" "$CODE, $(jq -r '[.garanties[].nature] | join(", ")' <<<"$CORPS")"
