# Les gestes communs du chapitre VIII.8 (la reprise après sinistre) ; à
# sourcer. L'instance PostgreSQL des contextes archive ses journaux et prend
# une sauvegarde de base par nuit ; restaurer.sh la remet à un instant donné,
# à côté de celle qui tourne.
# shellcheck shell=bash
source "$(dirname "${BASH_SOURCE[0]}")/../evolution/evolution.sh"
RESTAURER="$MANIFESTES/restaurer.sh"
SORTIE_RESTAURATION=$(mktemp)

# psql_dans POD BASE REQUÊTE : une requête, par le superutilisateur.
psql_dans() { "${KA[@]}" exec "$1" -c postgres -- psql -U postgres -At -q -d "$2" -c "$3" 2>&1; }
vivante() { psql_dans postgres-0 "$1" "$2"; }
restauree() { "${KA[@]}" exec postgres-restauree -- psql -U postgres -At -q -d "$1" -c "$2" 2>&1; }

# sauvegarder CRONJOB : la sauvegarde de la nuit, lancée tout de suite.
sauvegarder() {
  local job="$1-$(date +%s)"
  "${KA[@]}" create job --from="cronjob/$1" "$job" >/dev/null &&
    "${KA[@]}" wait --for=condition=complete "job/$job" --timeout=300s >/dev/null &&
    "${KA[@]}" logs "job/$job" | grep -v '^NOTICE' && "${KA[@]}" delete job "$job" >/dev/null
}

# archiver : force la fin du segment de journal en cours, et attend qu'il
# soit dans les archives (sans cela, au plus archive_timeout, 60 s).
archiver() {
  local seg
  seg=$(vivante postgres "SELECT pg_walfile_name(pg_switch_wal())")
  for _ in $(seq 120); do
    [ "$(vivante postgres "SELECT last_archived_wal >= '$seg' FROM pg_stat_archiver")" = t ] && return 0
    sleep 0.5
  done
  return 1
}

# restaurer INSTANT : restaurer.sh, avec sa durée (RESTAURATION, en s).
restaurer() {
  local t0=$SECONDS
  "$RESTAURER" "$CONTEXTE" "$1" >"$SORTIE_RESTAURATION" || { cat "$SORTIE_RESTAURATION"; return 1; }
  sed 's/^/  /' "$SORTIE_RESTAURATION"
  RESTAURATION=$((SECONDS - t0))
}
jeter() { "${KA[@]}" delete pod postgres-restauree --ignore-not-found --wait=true >/dev/null; }

# lu_par_sinistres CONTRAT : le courriel de l'assuré, tel que Sinistres le
# lit dans sa couverture, avec la clé du coffre.
lu_par_sinistres() {
  en lefebvre@assurance.example gestionnaire GET "/v1/couvertures/$1"
  echo "$CODE, courriel « $(jq -r '.courriel' <<<"$CORPS") »"
}
