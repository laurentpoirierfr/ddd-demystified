# Outils des démonstrations du chapitre VIII.11 (à sourcer) : déployer
# depuis git, avec Argo CD et la forge du cluster.
# shellcheck shell=bash
# shellcheck source=../charge/charge.sh
source "$(dirname "${BASH_SOURCE[0]}")/../charge/charge.sh"
GITOPS="$MANIFESTES/gitops"
SECRETS_POSTE="$MANIFESTES/overlays/minikube/secrets"
COPIE=${XDG_CACHE_HOME:-$HOME/.cache}/ddd-demystified/deploiement
AA=(kubectl --context="$CONTEXTE" -n argocd)

# Les Secrets du système et leur fichier sur le poste, comme les génère la
# variante minikube.
SECRETS_SYSTEME=(postgres postgres-comptes coffre coffre-comptes coffre-sauvegarde postgres-sauvegarde
  contrats-proprietaire sinistres-proprietaire menu-proprietaire valkey nats-comptes redpanda-comptes
  keycloak contrats contrats-sidecar sinistres sinistres-sidecar indemnisation menu espace-assure passerelle)

# secrets_a_la_main : les Secrets, sous leurs noms simples, créés depuis les
# fichiers du poste (kubectl create secret), hors de git.
secrets_a_la_main() {
  local n
  for n in "${SECRETS_SYSTEME[@]}"; do
    "${KA[@]}" create secret generic "$n" --from-env-file="$SECRETS_POSTE/$n.env" \
      --dry-run=client -o yaml | "${KA[@]}" apply -f - >/dev/null
  done
  "${KA[@]}" create secret generic pgbouncer-comptes --from-file=userlist.txt="$SECRETS_POSTE/pgbouncer-comptes.txt" \
    --dry-run=client -o yaml | "${KA[@]}" apply -f - >/dev/null
  "$GITOPS/clients.sh" | "${KA[@]}" create secret generic keycloak-clients --from-env-file=/dev/stdin \
    --dry-run=client -o yaml | "${KA[@]}" apply -f - >/dev/null
}

# etat : synchronisation, santé et commit de l'application assurance.
etat() {
  "${AA[@]}" get application assurance -o jsonpath='{.status.sync.status}, {.status.health.status}, commit {.status.sync.revision}' |
    sed 's/commit \([0-9a-f]\{7\}\)[0-9a-f]*/commit \1/'
}

# degrades : les objets que Argo CD juge en mauvaise santé (sorte/nom).
degrades() {
  "${AA[@]}" get application assurance -o json |
    jq -r '[.status.resources[] | select(.health.status == "Degraded") | "\(.kind)/\(.name)"] | if length == 0 then "aucun" else join(", ") end'
}

# sain [SECONDES] : attend que l'application soit synchronisée et en bonne
# santé ; Argo CD recalcule la santé à son rythme, après les objets.
sain() { attendre_etat '^Synced, Healthy' "${1:-300}"; }

# trie_cles : range la liste des clés d'un message de Sealed Secrets,
# « (A, B, C) », que le contrôleur donne dans un ordre qui varie.
trie_cles() {
  local m=$1 l
  [[ $m =~ \((.*)\) ]] || { echo "$m"; return; }
  l=$(tr ',' '\n' <<<"${BASH_REMATCH[1]}" | sed 's/^ *//' | sort | paste -sd, - | sed 's/,/, /g')
  echo "${m%%(*}($l)"
}

# rafraichir : demande à Argo CD de relire le dépôt sans attendre son
# intervalle (trois minutes).
rafraichir() {
  "${AA[@]}" annotate application assurance argocd.argoproj.io/refresh=normal --overwrite >/dev/null
}

# attendre_etat MOTIF [SECONDES] : attend que l'état corresponde au motif.
attendre_etat() {
  local e
  for _ in $(seq "${2:-300}"); do
    e=$(etat)
    [[ $e =~ $1 ]] && { echo "$e"; return 0; }
    sleep 1
  done
  echo "$e (attendu : $1)"
  return 1
}

# forge_git ARGS… : git dans la copie du dépôt de déploiement, la forge
# jointe par un port-forward le temps de la commande.
forge_git() {
  local pf r=0
  # shellcheck source=/dev/null
  source "$SECRETS_POSTE/forge.env"
  "${K[@]}" -n forge port-forward svc/gitea 18300:3000 >/dev/null 2>&1 &
  pf=$!
  for _ in $(seq 50); do curl -s -o /dev/null http://127.0.0.1:18300/api/healthz && break; sleep 0.2; done
  git -C "$COPIE" -c "http.extraHeader=Authorization: Basic $(printf '%s:%s' "$FORGE_UTILISATEUR" "$FORGE_MDP" | base64 -w0)" \
    -c user.name=Livre -c user.email=livre@forge.invalid "$@" || r=$?
  kill "$pf" 2>/dev/null
  return $r
}

# commit MESSAGE : commite tout ce qui a changé dans la copie, et pousse ;
# affiche le commit.
commit() {
  git -C "$COPIE" add -A
  git -C "$COPIE" -c user.name=Livre -c user.email=livre@forge.invalid commit -q -m "$1"
  forge_git push -q origin main
  git -C "$COPIE" rev-parse --short HEAD
}

# rendre_a_deployer : l'application retirée sans toucher aux objets (elle
# n'a pas de finaliseur), puis deployer.sh, comme dans le reste du livre ; les Secrets
# aux noms simples s'en vont.
rendre_a_deployer() {
  local j
  "${AA[@]}" delete application assurance --ignore-not-found >/dev/null
  # Argo CD pose un finaliseur sur ses hooks ; l'application partie, plus
  # personne ne l'ôterait, et deployer.sh attendrait sans fin la
  # suppression du Job des comptes de Redpanda.
  for j in $("${KA[@]}" get jobs -o name); do
    "${KA[@]}" patch "$j" --type=json -p '[{"op":"remove","path":"/metadata/finalizers"}]' >/dev/null 2>&1 || true
  done
  installer >/dev/null
  "${KA[@]}" delete secret "${SECRETS_SYSTEME[@]}" pgbouncer-comptes keycloak-clients --ignore-not-found >/dev/null
  "${KA[@]}" delete sealedsecrets --all >/dev/null 2>&1 || true
}

# oublier_registre : le kubelet (ici Kubernetes 1.37) note chaque image
# qu'il a tirée et sous quel nom. Une image du livre tirée depuis le registre
# du cluster (page VIII.11.3) n'est plus « préchargée » : sous son nom
# localhost/ddd/…, il voudrait la tirer à nouveau, et échouerait. Retour à
# deployer.sh : ces notes sont effacées, et le kubelet redémarré.
oublier_registre() {
  minikube -p "$PROFIL" ssh -- "sudo sh -c 'grep -l registre.registre.svc.cluster.local /var/lib/kubelet/image_manager/pulled/* 2>/dev/null | xargs -r rm -f' && sudo systemctl restart kubelet" >/dev/null
  "${K[@]}" wait --for=condition=Ready node --all --timeout=120s >/dev/null
}

# pret : attend que chaque Deployment et StatefulSet du système soit prêt.
pret() {
  local d
  for d in $("${KA[@]}" get deploy,statefulset -o name); do
    "${KA[@]}" rollout status "$d" --timeout=300s >/dev/null || { echo "pas prêt : $d" >&2; return 1; }
  done
}
