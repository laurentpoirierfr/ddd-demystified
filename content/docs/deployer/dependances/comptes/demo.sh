#!/usr/bin/env bash
# VIII.3.2 : un compte par contexte. Ce que le compte de chaque service peut
# faire, et surtout ce qu'il ne peut pas ; les sauvegardes du coffre.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
# essai INSTANCE COMPTE CLÉ BASE LIBELLÉ SQL : le premier message de psql,
# ou « permis ».
essai() {
  local r
  r=$(en_tant_que "$1" "$2" "$3" "$4" <<<"$6" | grep -E '^(psql: )?(ERROR|FATAL|error)' | head -1 |
    sed -E 's/^psql: error: connection to server at "127.0.0.1", port 5432 failed: //; s/^(ERROR|FATAL): +//')
  ligne "$5" "${r:-permis}"
}

echo "== Qui a passé les migrations"
pod=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o jsonpath='{.items[0].metadata.name}')
"${KA[@]}" logs "$pod" -c migrer | jq -r '"  conteneur migrer : \(.msg), version \(.schema_version)"' | tail -1
"${KA[@]}" exec postgres-0 -- psql -U postgres -At -d contrats -c \
  "SELECT '  propriétaire des tables de contrats : ' || string_agg(DISTINCT tableowner, ', ') FROM pg_tables WHERE schemaname = 'public'"

echo
echo "== Le compte de l'API Contrats (contrats_service)"
C=(postgres contrats_service MDP_CONTRATS_SERVICE contrats)
essai "${C[@]}" "lire les contrats" "SELECT count(*) FROM contrats;"
essai "${C[@]}" "inscrire dans l'audit" "BEGIN; INSERT INTO audit SELECT seq + 1000, le, acteur_id, acteur, roles, geste, objet, decision, motif, quoi, version, precedente, empreinte FROM audit LIMIT 1; ROLLBACK;"
essai "${C[@]}" "réécrire l'audit" "UPDATE audit SET motif = 'effacé';"
essai "${C[@]}" "désarmer le déclencheur" "ALTER TABLE audit DISABLE TRIGGER audit_immuable;"
essai "${C[@]}" "créer une table" "CREATE TABLE essai (a int);"
essai "${C[@]}" "changer la version du schéma" "UPDATE schema_migrations SET version = 1;"
essai postgres contrats_service MDP_CONTRATS_SERVICE sinistres "ouvrir la base de Sinistres" "SELECT 1;"

echo
echo "== Le compte du menu (menu_service)"
M=(postgres menu_service MDP_MENU_SERVICE menu)
essai "${M[@]}" "lire les entrées" "SELECT count(*) FROM entrees;"
essai "${M[@]}" "ajouter une entrée" "INSERT INTO entrees (application, chemin, libelle, ordre) VALUES ('espace', '/x', 'x', 99);"
essai "${M[@]}" "lire l'historique" "SELECT count(*) FROM historique;"

echo
echo "== Le coffre, une instance à part"
essai postgres contrats_service MDP_CONTRATS_SERVICE contrats "les clés, dans la base de Contrats" "SELECT count(*) FROM cles;"
essai coffre coffre_contrats MDP_COFFRE_CONTRATS coffre "Contrats lit une clé" "SELECT count(*) FROM cles;"
essai coffre coffre_contrats MDP_COFFRE_CONTRATS coffre "Contrats oublie une clé" "DELETE FROM cles;"
essai coffre coffre_oubli MDP_COFFRE_OUBLI coffre "la commande oubli oublie une clé" "BEGIN; DELETE FROM cles; ROLLBACK;"
essai coffre coffre_sauvegarde MDP_COFFRE_SAUVEGARDE coffre "la sauvegarde change une clé" "UPDATE cles SET cree_le = now();"

echo
echo "== Les sauvegardes du coffre"
# Une sauvegarde de onze jours, déposée à la main pour l'essai.
"${KA[@]}" run essai-vieille --rm -i --restart=Never --quiet --image=docker.io/library/busybox:1.37 --overrides='{
  "spec": {"securityContext": {"runAsUser": 999, "runAsGroup": 999},
    "volumes": [{"name": "s", "persistentVolumeClaim": {"claimName": "sauvegardes-coffre"}}],
    "containers": [{"name": "essai-vieille", "image": "docker.io/library/busybox:1.37",
      "command": ["sh", "-c", "touch -d \"$(date -d @$(( $(date +%s) - 11 * 86400 )) \"+%Y-%m-%d %H:%M:%S\")\" /s/coffre-ancienne.dump"],
      "volumeMounts": [{"name": "s", "mountPath": "/s"}]}]}}' >/dev/null 2>&1
"${KA[@]}" delete job sauvegarde-essai --ignore-not-found >/dev/null
"${KA[@]}" create job sauvegarde-essai --from=cronjob/sauvegarde-coffre >/dev/null
"${KA[@]}" wait --for=condition=complete job/sauvegarde-essai --timeout=180s >/dev/null
echo "  rétention : $("${KA[@]}" get cronjob sauvegarde-coffre -o jsonpath='{.spec.jobTemplate.spec.template.spec.containers[0].env[0].value}') jours, chaque jour à 2 h 30"
"${KA[@]}" logs job/sauvegarde-essai | sed -E 's/coffre-[0-9]{8}T[0-9]{6}Z/coffre-AAAAMMJJTHHMMSSZ/; s/^/  /'
"${KA[@]}" delete job sauvegarde-essai >/dev/null
