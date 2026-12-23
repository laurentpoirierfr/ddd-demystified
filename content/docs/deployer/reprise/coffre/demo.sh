#!/usr/bin/env bash
# VIII.8.3 : restaurer le coffre des clés. Sa sauvegarde de la nuit rend
# les clés oubliées depuis, et perd celles créées depuis. Rejouer les oublis
# efface les premières ; rien ne rend les secondes.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../reprise.sh"
installer >/dev/null || exit 1
ouvrir || exit 1
sinistres_ouvrir || exit 1
LECTEUR=lecture-sauvegardes-coffre
trap '"${KA[@]}" delete pod "$LECTEUR" --ignore-not-found --wait=false >/dev/null; sinistres_fermer; fermer; rm -f "$SORTIE_RESTAURATION"' EXIT
T=$(jeton lefebvre)
coffre() { psql_dans coffre-0 coffre "$1"; }
cle() { [ "$(coffre "SELECT count(*) FROM cles WHERE sujet = '$1'")" = 1 ] && echo oui || echo non; }
souscrire() {
  appel "$T" POST "$API/v1/contrats" "$(souscription "$1" "$INCENDIE,$CATNAT")"
  [ "$CODE" = 201 ] && [ "$(couverture "$1")" = oui ]
}

echo "== Avant la nuit : le contrat de Mme Martin"
A=$(numero)
souscrire "$A" || exit 1
ligne "souscrire $A" "201 ; clé dans le coffre : $(cle "$A")"
ligne "lu par Sinistres" "$(lu_par_sinistres "$A")"

echo
echo "== La nuit : la sauvegarde du coffre"
sauvegarder sauvegarde-coffre | sed 's/^/  /'

echo
echo "== Le jour : Mme Martin demande l'oubli, un autre contrat est souscrit"
# Les deux gestes de la commande oubli (chapitre VII.5) : la base de
# Contrats d'abord, la clé ensuite.
vivante contrats "UPDATE contrats SET assure_nom = '', assure_courriel = '', bien_adresse = '' WHERE numero = '$A'" >/dev/null
coffre "DELETE FROM cles WHERE sujet = '$A'" >/dev/null
ligne "oubli de $A" "clé dans le coffre : $(cle "$A")"
ligne "lu par Sinistres" "$(lu_par_sinistres "$A")"
B=$(numero)
souscrire "$B" || exit 1
ligne "souscrire $B" "201 ; clé dans le coffre : $(cle "$B")"
ligne "lu par Sinistres" "$(lu_par_sinistres "$B")"

echo
echo "== Le coffre est perdu : restaurer la sauvegarde de la nuit"
# Un pod qui lit le volume des sauvegardes ; le fichier passe au coffre par
# kubectl, sans réseau entre les deux.
"${KA[@]}" run "$LECTEUR" --image=docker.io/library/postgres:18 --restart=Never \
  --overrides='{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":999,"runAsGroup":999,"seccompProfile":{"type":"RuntimeDefault"}},
    "containers":[{"name":"lecteur","image":"docker.io/library/postgres:18","command":["sleep","600"],
    "securityContext":{"allowPrivilegeEscalation":false,"readOnlyRootFilesystem":true,"capabilities":{"drop":["ALL"]}},
    "volumeMounts":[{"name":"s","mountPath":"/sauvegardes","readOnly":true}]}],
    "volumes":[{"name":"s","persistentVolumeClaim":{"claimName":"sauvegardes-coffre","readOnly":true}}]}}' >/dev/null
"${KA[@]}" wait --for=condition=ready "pod/$LECTEUR" --timeout=120s >/dev/null || exit 1
DUMP=$("${KA[@]}" exec "$LECTEUR" -- sh -c 'ls /sauvegardes | sort | tail -1')
ligne "sauvegarde" "$DUMP"
"${KA[@]}" exec "$LECTEUR" -- cat "/sauvegardes/$DUMP" |
  "${KA[@]}" exec -i coffre-0 -c postgres -- pg_restore -U postgres -d coffre --clean --if-exists --exit-on-error || exit 1
ligne "clé de $A" "$(cle "$A")"
ligne "lu par Sinistres" "$(lu_par_sinistres "$A")"
ligne "clé de $B" "$(cle "$B")"
ligne "lu par Sinistres" "$(lu_par_sinistres "$B")"

echo
echo "== Rejouer les oublis"
# Le registre des oublis : les contrats dont Contrats a effacé l'assuré.
OUBLIS=$(vivante contrats "SELECT numero FROM contrats WHERE assure_nom = ''")
ligne "contrats oubliés, selon Contrats" "$(wc -w <<<"$OUBLIS")"
n=0
for c in $OUBLIS; do
  [ "$(coffre "DELETE FROM cles WHERE sujet = '$c' RETURNING 1")" = 1 ] && n=$((n + 1))
done
ligne "clés oubliées à nouveau" "$n"
ligne "lu par Sinistres, $A" "$(lu_par_sinistres "$A")"
ligne "lu par Sinistres, $B" "$(lu_par_sinistres "$B")"
appel "$T" GET "$API/v1/contrats/$B"
ligne "lu par Contrats, $B" "$CODE, courriel « $(jq -r '.assure.courriel' <<<"$CORPS") »"
