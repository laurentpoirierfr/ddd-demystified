#!/usr/bin/env bash
# VIII.8.2 : la perte de l'instance, mesurée. Des souscriptions arrivent
# sans arrêt ; à un instant, le disque de PostgreSQL est perdu. On restaure
# tout ce que les archives contiennent, et on compte ce qui manque : les
# souscriptions confirmées au client, mais dont le journal n'était pas
# encore archivé.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../reprise.sh"
installer >/dev/null || exit 1
ouvrir || exit 1
SOUSCRITS=$(mktemp)
trap 'jeter; fermer; rm -f "$SORTIE_RESTAURATION" "$SOUSCRITS" "$SOUSCRITS.fin"' EXIT
T=$(jeton lefebvre)

echo "== La nuit : une sauvegarde de base"
sauvegarder sauvegarde-postgres | sed 's/^/  /'

echo
echo "== Le jour : des souscriptions, sans arrêt"
# Une souscription après l'autre ; chaque ligne : l'heure (ms), le numéro,
# le code rendu au client.
(while [ ! -e "$SOUSCRITS.fin" ]; do
  n=$(numero)
  c=$(curl -s -o /dev/null -m 5 -w '%{http_code}' -H "Authorization: Bearer $T" -H 'Content-Type: application/json' \
    -X POST -d "$(souscription "$n" "$INCENDIE,$CATNAT")" "$API/v1/contrats")
  echo "$(date +%s%3N) $n $c"
done >>"$SOUSCRITS") &
CHARGE=$!
sleep 150
# L'instant de la perte : ce qui n'est pas archivé est perdu avec le disque.
PERTE=$(date +%s%3N)
ARCHIVE=$(vivante postgres "SELECT (extract(epoch FROM last_archived_time) * 1000)::bigint FROM pg_stat_archiver")
touch "$SOUSCRITS.fin"
wait "$CHARGE"
awk '$1 <= '"$PERTE" "$SOUSCRITS" >"$SOUSCRITS.avant"
mv "$SOUSCRITS.avant" "$SOUSCRITS"
ligne "souscriptions confirmées (201)" "$(awk '$3 == 201' "$SOUSCRITS" | wc -l), en 150 s"
ligne "dernier journal archivé" "$(( (PERTE - ARCHIVE) / 1000 )) s avant la perte"

echo
echo "== Le disque est perdu : restaurer tout ce que les archives contiennent"
# Les journaux archivés après la perte n'existeraient pas : le disque
# n'est plus là pour les donner.
export ARCHIVES_AVANT=$((PERTE / 1000))
restaurer dernier || exit 1
ligne "durée de la restauration" "$RESTAURATION s"
awk '$3 == 201 {print $2}' "$SOUSCRITS" | sort >"$SOUSCRITS.confirmes"
restauree contrats "SELECT numero FROM contrats" | sort >"$SOUSCRITS.restaures"
comm -23 "$SOUSCRITS.confirmes" "$SOUSCRITS.restaures" >"$SOUSCRITS.perdus"
ligne "confirmées et restaurées" "$(comm -12 "$SOUSCRITS.confirmes" "$SOUSCRITS.restaures" | wc -l)"
ligne "confirmées et perdues" "$(wc -l <"$SOUSCRITS.perdus")"
if [ -s "$SOUSCRITS.perdus" ]; then
  premiere=$(grep -m1 -Ff "$SOUSCRITS.perdus" "$SOUSCRITS" | cut -d' ' -f1)
  ligne "perdues depuis" "$(( (PERTE - premiere) / 1000 )) s avant la perte"
fi

echo
echo "== Ce que le reste du système en sait"
# Le journal contrats est chez Redpanda, pas sur ce disque.
rpk_admin "rpk topic consume contrats -o :end -f json" |
  jq -r 'select(any(.headers[]; .key == "ce_type" and (.value | startswith("contrat.souscrit")))) | .key' |
  sort -u >"$SOUSCRITS.journal"
ligne "perdues, dans le journal contrats" "$(comm -12 "$SOUSCRITS.perdus" "$SOUSCRITS.journal" | wc -l)"
ligne "perdues, connues de Sinistres" "$(comm -12 "$SOUSCRITS.perdus" <(vivante sinistres "SELECT contrat FROM couvertures" | sort) | wc -l), dans l'instance perdue"
ligne "perdues, dans Sinistres restauré" "$(comm -12 "$SOUSCRITS.perdus" <(restauree sinistres "SELECT contrat FROM couvertures" | sort) | wc -l)"
rm -f "$SOUSCRITS".{confirmes,restaures,perdus,journal}
