#!/usr/bin/env bash
# VIII.2.2 : la configuration et les secrets. Les noms tirés du contenu, un
# changement de configuration qui redémarre les bons pods, et ce que vaut un
# Secret Kubernetes.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
construit() { "${K[@]}" kustomize --load-restrictor LoadRestrictionsNone "$1"; }
pods() { "${KA[@]}" get pods -l "app.kubernetes.io/name=$1" -o jsonpath='{.items[*].metadata.name}' | tr ' ' '\n' | sort | tr '\n' ' '; }

echo "== Ce que Kustomize produit pour minikube"
construit "$MANIFESTES/overlays/minikube" | awk '/^kind:/ {k = $2} END {}  /^kind:/ {n[k]++} END {for (k in n) printf "  %-11s %s\n", k, n[k]}' | sort
echo "  noms générés, tirés du contenu :"
construit "$MANIFESTES/overlays/minikube" | awk '/^kind:/ {k = $2} /^  name: / && (k == "ConfigMap" || k == "Secret") {printf "    %-10s %s\n", k, $2}' |
  grep -E ' (contrats|environnement|postgres)-'

echo
echo "== Les secrets ne sont pas dans le dépôt"
cd "$MANIFESTES" || exit 1
echo "  overlays/minikube/secrets : $(ls overlays/minikube/secrets/*.env | wc -l) fichiers .env, $(git ls-files overlays/minikube/secrets | grep -c '\.env$') suivi(s) par git"
echo "  clés du Secret contrats : $("${KA[@]}" get secret -o json | jq -r '[.items[] | select(.metadata.name | test("^contrats-[a-z0-9]+$")) | .data | keys[]] | join(", ")')"
cd - >/dev/null || exit 1

echo
echo "== Un Secret est encodé, pas chiffré"
nom=$("${KA[@]}" get secret -o name | grep '/postgres-')
valeur=$("${KA[@]}" get "$nom" -o jsonpath='{.data.POSTGRES_PASSWORD}')
echo "  ${nom#secret/}, POSTGRES_PASSWORD : ${#valeur} caractères en base64"
echo "  décodé par quiconque peut lire les Secret : $(base64 -d <<<"$valeur" | wc -c) caractères en clair"

echo
echo "== La configuration change"
avant_api=$(pods contrats-api) avant_sin=$(pods sinistres-api)
cm_avant=$("${KA[@]}" get deploy contrats-api -o json | jq -r '.spec.template.spec.containers[0].envFrom[0].configMapRef.name')
# Une variante d'essai, à côté de celle de minikube, qui ne change qu'une
# valeur ; supprimée à la fin.
var=$(mktemp -d "$MANIFESTES/overlays/essai.XXXX")
cat >"$var/kustomization.yaml" <<YAML
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources:
  - ../minikube
configMapGenerator:
  - name: contrats
    namespace: assurance
    behavior: merge
    literals:
      - LOG_LEVEL=debug
YAML
construit "$var" | "${K[@]}" apply --server-side --force-conflicts -f - >/dev/null
pret_en contrats-api && pret_en contrats-worker
cm_apres=$("${KA[@]}" get deploy contrats-api -o json | jq -r '.spec.template.spec.containers[0].envFrom[0].configMapRef.name')
echo "  LOG_LEVEL=debug pour Contrats : ConfigMap $cm_avant → $cm_apres"
[ "$avant_api" != "$(pods contrats-api)" ] && echo "  pods de contrats-api : remplacés" || echo "  pods de contrats-api : inchangés"
[ "$avant_sin" != "$(pods sinistres-api)" ] && echo "  pods de sinistres-api : remplacés" || echo "  pods de sinistres-api : inchangés"
pod=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o jsonpath='{.items[0].metadata.name}')
for _ in $(seq 50); do
  ligne=$("${KA[@]}" logs "$pod" -c api 2>/dev/null | jq -c 'select(.level == "DEBUG") | {level, msg}' 2>/dev/null | head -1)
  [ -n "$ligne" ] && break
  sleep 0.2
done
echo "  le journal de l'API : ${ligne:-aucune ligne DEBUG}"
construit "$MANIFESTES/overlays/minikube" | "${K[@]}" apply --server-side --force-conflicts -f - >/dev/null
pret_en contrats-api && pret_en contrats-worker
echo "  configuration d'origine remise : ConfigMap $("${KA[@]}" get deploy contrats-api -o json | jq -r '.spec.template.spec.containers[0].envFrom[0].configMapRef.name')"
rm -rf "$var"

echo
echo "== Entrer dans le conteneur"
"${KA[@]}" exec deploy/contrats-api -c api -- sh -c true 2>&1 | sed -n 's/.*\(exec: "sh".*\)/  \1/p' || true
