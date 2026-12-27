#!/usr/bin/env bash
# VIII.11.2 : les secrets dans le dépôt, scellés. Chaque Secret est chiffré
# par la clé publique du contrôleur de Sealed Secrets ; le dépôt ne garde
# que le chiffré, et Argo CD déploie tout, sans geste à la main.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=../gitops.sh
source "$ICI/../gitops.sh"
trap 'rendre_a_deployer' EXIT
rendre_a_deployer
"$GITOPS/installer.sh" "$CONTEXTE" >/dev/null || exit 1
NEUF=1 "$GITOPS/depot.sh" "$CONTEXTE" "Les manifestes du livre" >/dev/null || exit 1
SCELLES="$COPIE/overlays/gitops/secrets"

echo "== Sceller : la clé publique suffit"
ligne "Secrets scellés" "$("$GITOPS/sceller.sh" "$CONTEXTE" | grep -o '^[0-9]*')"
ligne "un fichier scellé" "$(git -C "$COPIE" ls-files -o --exclude-standard overlays/gitops/secrets | grep coffre-comptes)"
sed -n '/^apiVersion/,/^  encryptedData/p' "$SCELLES/coffre-comptes.yaml" | sed 's/^/  /'
sed -n '/^  encryptedData/,/^  template/{/^  encryptedData/d;/^  template/d;p}' "$SCELLES/coffre-comptes.yaml" |
  sed -E 's/^( +[A-Z_]+: )(.{24}).*/  \1\2…/'
# Aucun mot de passe ni secret du poste ne doit se retrouver en clair dans
# le dépôt : ceux des fichiers .env, et ceux des clients du realm.
fuites=0
while IFS='=' read -r cle valeur; do
  [[ $cle =~ MDP|PASSWORD|SECRET ]] || continue
  grep -rqF --exclude-dir=.git -e "$valeur" "$COPIE" && fuites=$((fuites + 1))
done < <(cat "$SECRETS_POSTE"/*.env; "$GITOPS/clients.sh")
ligne "secrets du poste lus en clair" "$fuites"
clients() { jq -r '[.clients[] | select(.secret) | .secret | if startswith("${") then "renvois" else "en clair" end] | group_by(.) | map("\(length) \(.[0])") | join(", ")' "$1"; }
ligne "clients, realm du livre" "$(clients "$MANIFESTES/../securite/keycloak/assurance-realm.json")"
ligne "clients, realm du dépôt" "$(clients "$COPIE/overlays/gitops/assurance-realm.json")"
ligne "un renvoi" "$(jq -r '.clients[] | select(.clientId == "contrats") | .secret' "$COPIE/overlays/gitops/assurance-realm.json")"
c=$(commit "Les secrets scelles")
ligne "commit" "$c"

echo
echo "== Argo CD déploie tout, sans geste à la main"
"${K[@]}" apply -f "$GITOPS/application.yaml" >/dev/null
attendre_etat "^Synced.*commit $c" 300 >/dev/null
pret || exit 1
ligne "Argo CD" "$(sain)"
ligne "en mauvaise santé" "$(degrades)"
ligne "SealedSecrets" "$("${KA[@]}" get sealedsecrets --no-headers | wc -l)"
ligne "Secrets déchiffrés" "$("${KA[@]}" get secrets -o jsonpath='{range .items[*]}{.metadata.ownerReferences[0].kind}{"\n"}{end}' | grep -c '^SealedSecret$')"
ligne "propriétaire de coffre-comptes" "$("${KA[@]}" get secret coffre-comptes -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}')"
ligne "le menu" "$(ouvrir >/dev/null && curl -s -o /dev/null -w '%{http_code}' "$ESPACE/api/menu/espace"; fermer)"

echo
echo "== Un fichier scellé ne se recopie pas sous un autre nom"
sed 's/^  name: coffre-comptes$/  name: coffre-copie/' "$SCELLES/coffre-comptes.yaml" | "${KA[@]}" apply -f - >/dev/null
for _ in $(seq 30); do
  m=$("${KA[@]}" get sealedsecret coffre-copie -o jsonpath='{.status.conditions[0].message}' 2>/dev/null)
  [ -n "$m" ] && break
  sleep 1
done
ligne "coffre-copie" "$(trie_cles "$m")"
ligne "Secret coffre-copie" "$("${KA[@]}" get secret coffre-copie --no-headers 2>&1 | sed 's/^Error from server (NotFound): //')"
"${KA[@]}" delete sealedsecret coffre-copie >/dev/null

echo
echo "== La clé privée : dans le cluster, et nulle part ailleurs"
ligne "clés du contrôleur" "$("${K[@]}" -n kube-system get secrets -l sealedsecrets.bitnami.com/sealed-secrets-key --no-headers | wc -l)"
aide() { "${K[@]}" -n kube-system exec deploy/sealed-secrets-controller -- controller --help 2>&1 |
  sed -n "s/.*--$1 .*(default \(.*\))\$/\1/p"; }
ligne "taille de la clé, par défaut" "$(aide key-size) bits"
ligne "nouvelle clé, par défaut" "toutes les $(aide key-renew-period)"

echo
echo "== Le cluster perd sa clé"
CLES=(-n kube-system -l sealedsecrets.bitnami.com/sealed-secrets-key)
SAUVEGARDE=$(mktemp)
chmod 600 "$SAUVEGARDE"
trap 'rm -f "$SAUVEGARDE"; rendre_a_deployer' EXIT
# La sauvegarde de la clé, à garder hors du cluster (ici, le temps de la page).
"${K[@]}" get secrets "${CLES[@]}" -o json |
  jq 'del(.items[].metadata.resourceVersion, .items[].metadata.uid, .items[].metadata.creationTimestamp)' >"$SAUVEGARDE"
controleur() { "${K[@]}" -n kube-system rollout restart deploy/sealed-secrets-controller >/dev/null &&
  "${K[@]}" -n kube-system rollout status deploy/sealed-secrets-controller --timeout=120s >/dev/null; }
message() {
  local m
  for _ in $(seq 60); do
    m=$("${KA[@]}" get sealedsecret coffre-comptes -o jsonpath='{.status.conditions[0].status} {.status.conditions[0].message}')
    [[ $m == "$1"* ]] && break
    sleep 1
  done
  trie_cles "${m% }"
}
"${K[@]}" delete secrets "${CLES[@]}" >/dev/null
controleur
"${KA[@]}" delete secret coffre-comptes >/dev/null
ligne "nouvelle clé" "$("${K[@]}" get secrets "${CLES[@]}" --no-headers | wc -l)"
ligne "coffre-comptes" "$(message False)"
illisibles() { "${KA[@]}" get sealedsecrets -o jsonpath='{range .items[*]}{.status.conditions[0].status}{"\n"}{end}' | grep -c '^False$'; }
total=$("${KA[@]}" get sealedsecrets --no-headers | wc -l)
for _ in $(seq 60); do [ "$(illisibles)" = "$total" ] && break; sleep 1; done
ligne "SealedSecrets illisibles" "$(illisibles) sur $total"
ligne "Secret coffre-comptes" "$("${KA[@]}" get secret coffre-comptes --no-headers 2>&1 | sed 's/^Error from server (NotFound): //')"

echo
echo "== La clé restaurée depuis sa sauvegarde"
"${K[@]}" delete secrets "${CLES[@]}" >/dev/null
"${K[@]}" create -f "$SAUVEGARDE" >/dev/null
controleur
ligne "coffre-comptes" "$(message True)"
ligne "Secret coffre-comptes" "$("${KA[@]}" get secret coffre-comptes -o jsonpath='{.metadata.ownerReferences[0].kind}/{.metadata.ownerReferences[0].name}')"
