#!/usr/bin/env bash
# VIII.10.2 : une identité plutôt qu'une étiquette. L'imposteur du chapitre
# VIII.4 revient : hors du maillage, dans le maillage sans politique
# d'autorisation, puis avec les politiques par identité. Les services, eux,
# mènent un sinistre jusqu'au règlement.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../maillage.sh"
installer >/dev/null || exit 1
PFS=
trap 'sans_imposteur; [ -n "$PFS" ] && kill "$PFS" 2>/dev/null; "$ISTIO/maillage.sh" "$CONTEXTE" sortir' EXIT
ip_contrats() { "${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o jsonpath='{.items[0].status.podIP}'; }

# essais : les trois imposteurs de la démonstration, et leurs sondes.
essais() {
  local ip
  ip=$(ip_contrats)
  echo "  un pod avec l'étiquette du menu :"
  imposteur menu || return 1
  sonde_imposteur "  H-1042 par le port 8080" "contrat_8080 $ip"
  sans_imposteur
  echo "  un pod avec l'étiquette de l'API Contrats :"
  imposteur contrats-api || return 1
  sonde_imposteur "  le coffre" coffre
  sonde_imposteur "  Redpanda" redpanda
  sans_imposteur
}

echo "== Hors du maillage : les politiques réseau du chapitre VIII.4"
maillage sortir || exit 1
essais

echo
echo "== Dans le maillage, sans politique d'autorisation"
maillage entrer || exit 1
"${K[@]}" delete -f "$ISTIO/autorisations.yaml" >/dev/null
stable || exit 1
essais

echo
echo "== Avec les politiques d'autorisation par identité"
"${K[@]}" apply -f "$ISTIO/autorisations.yaml" >/dev/null
stable || exit 1
ligne "politiques d'autorisation" "$("${KA[@]}" get authorizationpolicies --no-headers | wc -l)"
DEBUT=$(date -u +%Y-%m-%dT%H:%M:%SZ)
essais
echo "  ce que ztunnel a refusé, et à qui :"
"${K[@]}" -n istio-system logs ds/ztunnel --since-time="$DEBUT" |
  grep 'policy rejection' | grep 'src.workload="imposteur"' |
  sed -n 's/.*src.identity="\([^"]*\)".*dst.hbone_addr=[^ ]*:\([0-9]*\) .*dst.workload="\([^"]*\)".*/\1 → \3:\2/p' |
  sed 's/-[a-z0-9]\{8,10\}-[a-z0-9]\{5\}:/:/; s/-0:/:/' | sort -u | sed 's/^/    /'
echo "  le même pod, sous le compte de service de l'API Contrats :"
imposteur contrats-api contrats-api || exit 1
sonde_imposteur "  le coffre" coffre
sonde_imposteur "  Redpanda" redpanda
sonde_imposteur "  H-1042 par le port 8080" "contrat_8080 $(ip_contrats)"
sans_imposteur

echo
echo "== Les services, eux, passent : un sinistre jusqu'au règlement"
# Comme au chapitre VIII.4.2 : l'API Sinistres par son port 8080, depuis le
# poste (port-forward, un geste d'administrateur qui passe par l'API de
# Kubernetes) ; l'identité, que le sidecar aurait posée, est donnée à la main.
"${KA[@]}" port-forward deploy/sinistres-api 18301:8080 >/dev/null 2>&1 &
PFS=$!
sleep 3
S=http://127.0.0.1:18301
en() { local u=$1 m=$2 g=$3; shift 3; curl -s -H "X-Forwarded-User: $u" -H "X-Forwarded-Preferred-Username: $u" \
  -H "X-Forwarded-Email: $m" -H "X-Forwarded-Groups: $g" -H 'Content-Type: application/json' "$@"; }
N=$(en martin martin@example.com assure "$S/v1/sinistres" -d '{"contrat":"H-1042","nature":"incendie","survenu_le":"2026-12-20","iban":"FR7630006000011234567890189"}' | jq -r .numero)
ligne "déclaré par Mme Martin" "$N"
en lefebvre l@assurance.example gestionnaire "$S/v1/sinistres/$N/mission" -d '{"expert":"roussel"}' >/dev/null
r=$(en roussel r@assurance.example expert "$S/v1/sinistres/$N/expertise" -d '{"dommages_centimes":345000}')
ligne "expertisé" "$(jq -r '"\(.etat), indemnité \(.indemnite_centimes / 100) €"' <<<"$r")"
e=
for _ in $(seq 60); do
  e=$(en lefebvre l@assurance.example gestionnaire "$S/v1/sinistres/$N" | jq -r .etat)
  [ "$e" = regle ] && break
  sleep 1
done
ligne "après Indemnisation, par NATS" "$e"
