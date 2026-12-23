#!/usr/bin/env bash
# Restaure l'instance PostgreSQL des contextes à un instant donné, à côté de
# celle qui tourne (chapitre VIII.8) :
#
#   restaurer.sh CONTEXTE "2026-12-23 10:41:07+00"
#   restaurer.sh CONTEXTE dernier     (tout ce que les archives contiennent)
#
# ARCHIVES_AVANT (secondes depuis 1970), facultatif : ne lire que les
# journaux archivés avant cet instant, comme si le disque avait été perdu
# alors (chapitre VIII.8.2).
#
# Un pod postgres-restauree part de la dernière sauvegarde de base prise
# avant l'instant, rejoue les journaux archivés jusqu'à lui, puis s'ouvre en
# écriture. L'instance qui tourne n'est pas touchée : on en tire ce qu'il
# faut (une table, une base), puis on supprime le pod :
#
#   kubectl -n assurance delete pod postgres-restauree
#
# Le pod lit le volume des archives sans l'écrire, et n'archive rien : la
# restauration ouvre une nouvelle ligne temporelle (timeline), qui ne doit
# pas se mêler aux journaux de l'instance qui tourne.
set -euo pipefail
CONTEXTE=${1:?usage : restaurer.sh CONTEXTE INSTANT}
CIBLE=${2:?usage : restaurer.sh CONTEXTE INSTANT}
K=(kubectl --context="$CONTEXTE" -n assurance)

"${K[@]}" delete pod postgres-restauree --ignore-not-found --wait=true >/dev/null
"${K[@]}" apply -f - >/dev/null <<YAML
apiVersion: v1
kind: Pod
metadata:
  name: postgres-restauree
  labels:
    app.kubernetes.io/name: postgres-restauree
spec:
  restartPolicy: Never
  securityContext:
    runAsNonRoot: true
    runAsUser: 999
    runAsGroup: 999
    fsGroup: 999
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: postgres
      image: docker.io/library/postgres:18
      env:
        - {name: PGDATA, value: /restauration/donnees}
        - {name: CIBLE, value: "$CIBLE"}
        - {name: ARCHIVES_AVANT, value: "${ARCHIVES_AVANT:-}"}
      command:
        - sh
        - -euc
        - |
          # La dernière sauvegarde de base prise avant l'instant visé : les
          # noms des dossiers sont des dates UTC, qui se trient comme du texte.
          if [ "\$CIBLE" = dernier ]; then
            base=\$(ls /archives/base | sort | tail -1)
            cible=
          else
            cible="recovery_target_time = '\$CIBLE'"
            avant=\$(date -u -d "\$CIBLE" +%Y%m%dT%H%M%SZ)
            base=\$(ls /archives/base | sort | awk -v c="\$avant" '\$0 <= c' | tail -1)
          fi
          [ -n "\$base" ] || { echo "aucune sauvegarde de base avant \$CIBLE" >&2; exit 1; }
          echo "sauvegarde de base : \$base"
          mkdir -p "\$PGDATA" && chmod 700 "\$PGDATA"
          tar -xzf "/archives/base/\$base/base.tar.gz" -C "\$PGDATA"
          touch "\$PGDATA/recovery.signal"
          lire='cp /archives/wal/%f %p'
          if [ -n "\$ARCHIVES_AVANT" ]; then
            lire="test \\\$(stat -c %%Y /archives/wal/%f) -lt \$ARCHIVES_AVANT && \$lire"
          fi
          cat >>"\$PGDATA/postgresql.auto.conf" <<CONF
          restore_command = '\$lire'
          \$cible
          recovery_target_action = 'promote'
          archive_mode = off
          CONF
          exec postgres
      volumeMounts:
        - {name: archives, mountPath: /archives, readOnly: true}
        - {name: donnees, mountPath: /restauration}
      securityContext:
        allowPrivilegeEscalation: false
        capabilities:
          drop: [ALL]
      resources:
        requests: {cpu: 100m, memory: 256Mi}
        limits: {memory: 1Gi}
  volumes:
    - name: archives
      persistentVolumeClaim: {claimName: archives-postgres, readOnly: true}
    - name: donnees
      emptyDir: {}
YAML

# Prête quand la restauration est finie et l'instance ouverte en écriture.
for _ in $(seq 300); do
  if [ "$("${K[@]}" exec postgres-restauree -- psql -U postgres -Atc 'SELECT pg_is_in_recovery()' 2>/dev/null)" = f ]; then
    "${K[@]}" logs postgres-restauree | grep -E 'sauvegarde de base|recovery stopping|last completed transaction|redo done' |
      sed -E 's/^.*(LOG|DETAIL): +//'
    exit 0
  fi
  if [ "$("${K[@]}" get pod postgres-restauree -o jsonpath='{.status.phase}')" = Failed ]; then
    "${K[@]}" logs postgres-restauree | tail -5 >&2
    exit 1
  fi
  sleep 1
done
echo "restauration trop longue" >&2
exit 1
