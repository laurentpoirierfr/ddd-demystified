#!/usr/bin/env bash
# VIII.11.1 : le cluster suit le dépôt. Argo CD déploie le système depuis le
# dépôt de la forge : d'abord sans les secrets, que le dépôt n'a pas ; puis
# un changement par git, un changement à la main, un mauvais commit.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=../gitops.sh
source "$ICI/../gitops.sh"
trap 'rendre_a_deployer' EXIT
rendre_a_deployer
"$GITOPS/installer.sh" "$CONTEXTE" >/dev/null || exit 1
NEUF=1 "$GITOPS/depot.sh" "$CONTEXTE" "Les manifestes du livre" >/dev/null || exit 1
pods_menu() { "${KA[@]}" get pods -l app.kubernetes.io/name=menu --field-selector=status.phase=Running --no-headers | wc -l; }
menu_repond() {
  ouvrir >/dev/null || return 1
  curl -s -o /dev/null -w '%{http_code}' "$ESPACE/api/menu/espace"
  fermer
}

echo "== Le dépôt, sans les secrets"
ligne "le dépôt de la forge" "$(git -C "$COPIE" ls-files | wc -l) fichiers, commit $(git -C "$COPIE" rev-parse --short HEAD)"
ligne "Secrets dans le dépôt" "$(git -C "$COPIE" grep -lE '^kind: (Sealed)?Secret$' | wc -l)"
"${K[@]}" apply -f "$GITOPS/application.yaml" >/dev/null
ligne "Argo CD" "$(attendre_etat '^Synced' 180)"
sleep 30
ligne "pods sans leur configuration" "$("${KA[@]}" get pods --no-headers | grep -c 'CreateContainerConfigError')"
ligne "pourquoi" "$("${KA[@]}" get events --field-selector reason=Failed -o jsonpath='{range .items[*]}{.message}{"\n"}{end}' |
  grep -o 'secret "[a-z-]*" not found' | sort -u | head -1)"

echo
echo "== Les Secrets, créés à la main hors de git"
secrets_a_la_main
pret || exit 1
ligne "Secrets créés" "$((${#SECRETS_SYSTEME[@]} + 2))"
ligne "Argo CD" "$(sain)"
ligne "en mauvaise santé" "$(degrades)"
ligne "le menu" "$(menu_repond)"

echo
echo "== Un changement par git : trois pods de menu"
sed -i 's/^  replicas: 2$/  replicas: 3/' "$COPIE/base/menu/menu.yaml"
debut=$(date +%s)
c=$(commit "Trois pods de menu")
ligne "commit" "$c"
rafraichir
ligne "Argo CD" "$(attendre_etat "^Synced.*commit $c" 180)"
for _ in $(seq 120); do [ "$(pods_menu)" = 3 ] && break; sleep 1; done
ligne "pods de menu" "$(pods_menu), $(( $(date +%s) - debut )) s après le push"

echo
echo "== Un changement à la main : kubectl scale --replicas=1"
debut=$(date +%s%N)
ligne "aussitôt" "$("${KA[@]}" scale deploy/menu --replicas=1 -o jsonpath='{.spec.replicas}') pod(s) demandé(s)"
for _ in $(seq 600); do [ "$("${KA[@]}" get deploy menu -o jsonpath='{.spec.replicas}')" = 3 ] && break; sleep 0.2; done
ms=$((($(date +%s%N) - debut) / 1000000))
ligne "Argo CD le défait" "$("${KA[@]}" get deploy menu -o jsonpath='{.spec.replicas}') pods demandés, après $((ms / 1000)),$((ms % 1000 / 100)) s"

echo
echo "== Un mauvais commit : une image qui n'existe pas"
sed -i '/name: localhost\/ddd\/menu$/{n;s/newTag: .*/newTag: 9.9.9/}' "$COPIE/base/kustomization.yaml"
c=$(commit "Le menu en 9.9.9")
ligne "commit" "$c"
rafraichir
ligne "Argo CD" "$(attendre_etat "^Synced.*commit $c" 180)"
nouveau() { "${KA[@]}" get pods -l app.kubernetes.io/name=menu --no-headers | awk '$3 !~ /Running/ {print $3}' | head -1; }
for _ in $(seq 180); do [[ $(nouveau) == *BackOff ]] && break; sleep 1; done
ligne "le nouveau pod de menu" "$(nouveau)"
ligne "les anciens pods" "$(pods_menu) en service"
ligne "le menu" "$(menu_repond)"
c=$(forge_git revert --no-edit HEAD >/dev/null && forge_git push -q origin main && git -C "$COPIE" rev-parse --short HEAD)
ligne "git revert" "$c"
rafraichir
attendre_etat "^Synced.*commit $c" 180 >/dev/null
pret || exit 1
ligne "Argo CD" "$(sain)"

echo
echo "== L'historique : le dépôt dit qui a changé quoi"
git -C "$COPIE" log --format='%h %s' -4 | sed 's/^/  /'
