#!/usr/bin/env bash
# VIII.11.3 : des images signées. Les images du livre passent par le
# registre du cluster, signées par cosign ; le dépôt les désigne par leur
# digest, et Kyverno refuse dans assurance toute image du registre qui
# n'est pas signée par la clé du livre.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=../gitops.sh
source "$ICI/../gitops.sh"
# Au retour, le kubelet oublie les images tirées depuis le registre (voir
# oublier_registre), avant que deployer.sh ne revienne aux images locales.
trap '"${AA[@]}" delete application assurance --ignore-not-found >/dev/null; oublier_registre; rendre_a_deployer' EXIT
rendre_a_deployer
"$GITOPS/installer.sh" "$CONTEXTE" >/dev/null || exit 1
"$GITOPS/registre.sh" "$CONTEXTE" >/dev/null || exit 1
NEUF=1 "$GITOPS/depot.sh" "$CONTEXTE" "Les manifestes du livre" >/dev/null || exit 1
"$GITOPS/sceller.sh" "$CONTEXTE" >/dev/null || exit 1
# Le registre du cluster ; les images (ORDRE) et leur version (VERSION) sont
# celles de images.sh, que cluster.sh source.
DU_CLUSTER=registre.registre.svc.cluster.local:5000
VARIANTE="$COPIE/overlays/gitops/kustomization.yaml"

# image_par_digest NOM REFERENCE : la variante du dépôt désigne l'image NOM
# du livre par la référence donnée (registre et digest, ou tag).
image_par_digest() {
  local nom=$1 ref=$2
  python3 -I - "$VARIANTE" "$nom" "$ref" <<'EOF'
import sys, re
chemin, nom, ref = sys.argv[1:]
texte = open(chemin).read()
if "\nimages:\n" not in texte:
    texte += "images:\n"
bloc = f"  - name: localhost/ddd/{nom}\n"
if "@" in ref:
    image, digest = ref.split("@")
    entree = bloc + f"    newName: {image}\n    digest: {digest}\n"
else:
    image, tag = ref.rsplit(":", 1)
    entree = bloc + f"    newName: {image}\n    newTag: {tag}\n"
texte = re.sub(re.escape(bloc) + r"(    .*\n)*", "", texte) + entree
open(chemin, "w").write(texte)
EOF
}

pods_menu() { "${KA[@]}" get pods -l app.kubernetes.io/name=menu --field-selector=status.phase=Running --no-headers | wc -l; }

# signature NOM DIGEST : vérifie, depuis le poste, la signature d'une image
# du registre avec la clé publique du livre.
signature() {
  local pf r
  "${K[@]}" -n registre port-forward svc/registre 18400:5000 >/dev/null 2>&1 &
  pf=$!
  for _ in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:18400/v2/ && break; sleep 0.2; done
  if "$CACHE/bin/cosign" verify --key "$CACHE/cosign/cosign.pub" --insecure-ignore-tlog \
    --allow-http-registry --allow-insecure-registry "127.0.0.1:18400/ddd/$1@$2" >/dev/null 2>&1; then
    r="vérifiée avec la clé publique"
  else
    r="invalide"
  fi
  kill "$pf" 2>/dev/null
  echo "$r"
}
CACHE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified

echo "== Les images du livre, poussées et signées"
declare -A SIGNEES
for i in "${ORDRE[@]}"; do
  SIGNEES[$i]=$("$GITOPS/publier.sh" "$i:$VERSION" "$CONTEXTE") || exit 1
done
ligne "images signées" "${#SIGNEES[@]}"
ligne "le menu" "${SIGNEES[menu]}"
ligne "sa signature" "$(signature menu "${SIGNEES[menu]#*@}")"

echo
echo "== Le dépôt désigne chaque image par son digest"
for i in "${ORDRE[@]}"; do image_par_digest "$i" "${SIGNEES[$i]}"; done
sed -n '/^images:/,/^  - name: localhost\/ddd\/contrats-worker/p' "$VARIANTE" | sed '$d' | sed 's/^/  /'
c=$(commit "Les images signees, par digest")
ligne "commit" "$c"
"${K[@]}" apply -f "$GITOPS/application.yaml" >/dev/null
attendre_etat "^Synced.*commit $c" 300 >/dev/null || { etat; exit 1; }
pret || exit 1
ligne "Argo CD" "$(sain)"
ligne "pods sur une image du registre" "$("${KA[@]}" get pods -o jsonpath='{range .items[*]}{.spec.containers[0].image}{"\n"}{end}' | grep -c "^$DU_CLUSTER/")"
ligne "le menu" "$(ouvrir >/dev/null && curl -s -o /dev/null -w '%{http_code}' "$ESPACE/api/menu/espace"; fermer)"

echo
echo "== Une image retouchée, sans signature"
printf 'FROM localhost/ddd/menu:%s\nLABEL retouche=oui\n' "$VERSION" |
  podman build -q -t "localhost/ddd/menu:$VERSION-retouche" -f - >/dev/null
r=$(SIGNER=non "$GITOPS/publier.sh" "menu:$VERSION-retouche" "$CONTEXTE")
image_par_digest menu "$r"
c=$(commit "Le menu retouche")
ligne "commit" "$c"
rafraichir
# Argo CD compare le dépôt au cluster par une application à blanc côté
# serveur : Kyverno refuse dès cette comparaison, rien n'est appliqué.
refus_argo() {
  "${AA[@]}" get application assurance -o json | jq -r '.status.conditions[]?.message' |
    sed -n 's/.*for resource \([^:]*\): .*denied the request: Policy \(.*\)/\1 : \2/p' | sed 's/; verification details.*//'
}
ligne "Argo CD" "$(attendre_etat "^Unknown.*commit $c" 300)"
for _ in $(seq 120); do [ -n "$(refus_argo)" ] && break; sleep 1; done
ligne "refusé" "$(refus_argo)"
image_du_menu() {
  if [ "$("${KA[@]}" get deploy menu -o jsonpath='{.spec.template.spec.containers[0].image}')" = "${SIGNEES[menu]}" ]; then
    echo "la signée, $(pods_menu) pods en service"
  else
    echo "une autre"
  fi
}
ligne "le menu dans le cluster" "$(image_du_menu)"
c=$(forge_git revert --no-edit HEAD >/dev/null && forge_git push -q origin main && git -C "$COPIE" rev-parse --short HEAD)
ligne "git revert" "$c"
rafraichir
ligne "Argo CD" "$(attendre_etat "^Synced, Healthy, commit $c" 300)"

echo
echo "== La bonne image, désignée par son tag"
image_par_digest menu "$DU_CLUSTER/ddd/menu:$VERSION"
c=$(commit "Le menu par son tag")
ligne "commit" "$c"
rafraichir
ligne "Argo CD" "$(attendre_etat "^Unknown.*commit $c" 300)"
for _ in $(seq 120); do [[ $(refus_argo) == *digest* ]] && break; sleep 1; done
ligne "refusé" "$(refus_argo)"
ligne "le menu dans le cluster" "$(image_du_menu)"
c=$(forge_git revert --no-edit HEAD >/dev/null && forge_git push -q origin main && git -C "$COPIE" rev-parse --short HEAD)
ligne "git revert" "$c"
rafraichir
ligne "Argo CD" "$(attendre_etat "^Synced, Healthy, commit $c" 300)"

echo
echo "== Ce que la politique ne voit pas"
# essai IMAGE : le pod serait-il admis ? (création à blanc, côté serveur)
essai() {
  local sc='"securityContext":{"allowPrivilegeEscalation":false,"capabilities":{"drop":["ALL"]}}'
  "${KA[@]}" run essai-politique --restart=Never --dry-run=server -o name --image="$1" --overrides='{"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":1000,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"essai","image":"'"$1"'",'"$sc"'}]}}' 2>&1 |
    sed -e 's/^pod\/essai-politique.*/admis/' -e 's/.*denied the request: //' -e 's/; verification details.*//'
}
ligne "le menu signé, par digest" "$(essai "${SIGNEES[menu]}")"
ligne "le menu retouché, par digest" "$(essai "$r")"
ligne "le menu chargé sur le nœud" "$(essai "localhost/ddd/menu:$VERSION")"
