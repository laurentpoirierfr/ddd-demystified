#!/usr/bin/env bash
# VIII.10.1 : chiffrer et nommer. Un espion sur le nœud écoute le trafic
# entre les pods pendant que Mme Martin lit un contrat et déclare un
# sinistre : hors du maillage, puis dans le maillage ambient d'Istio.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../maillage.sh"
installer >/dev/null || exit 1
CAPTURE=$(mktemp)
trap 'sans_espion; "$ISTIO/maillage.sh" "$CONTEXTE" sortir; rm -f "$CAPTURE"' EXIT
conteneurs() {
  "${KA[@]}" get pods -l app.kubernetes.io/name="$1" -o jsonpath='{.items[0].spec.initContainers[*].name} {.items[0].spec.containers[*].name}'
}

echo "== Hors du maillage"
maillage sortir || exit 1
espion || exit 1
ligne "conteneurs d'un pod de Contrats" "$(conteneurs contrats-api)"
ecouter "$CAPTURE" parcours
echo "  sur le fil, entre les pods :"
vu_sur_le_fil "$CAPTURE"

echo
echo "== Dans le maillage ambient"
maillage entrer || exit 1
ligne "conteneurs d'un pod de Contrats" "$(conteneurs contrats-api)"
ecouter "$CAPTURE" parcours
echo "  sur le fil, entre les pods :"
vu_sur_le_fil "$CAPTURE"

echo
echo "== Ce qui tourne en plus, dans istio-system"
"${K[@]}" -n istio-system get pods --no-headers -o custom-columns=N:.metadata.name |
  sed 's/-[a-z0-9]\{5,10\}-[a-z0-9]\{5\}$//; s/-[a-z0-9]\{5\}$//' | sort | uniq -c |
  while read -r n nom; do ligne "$nom" "$n pod(s)"; done

echo
echo "== Les identités : un certificat par compte de service"
"$ISTIOCTL" --context "$CONTEXTE" ztunnel-config certificates 2>/dev/null |
  awk '$2 == "Leaf" && $1 ~ /\/ns\/(assurance|traefik)\// {print $1, $7, $6}' | sort -u > "$CAPTURE"
ligne "identités dans le maillage" "$(wc -l < "$CAPTURE")"
for sa in espace-assure contrats-api sinistres-api traefik; do
  read -r id debut fin < <(grep "/sa/$sa\$\|/sa/$sa " "$CAPTURE" | head -1)
  ligne "$sa" "$id"
done
read -r _ debut fin < <(grep "/sa/contrats-api " "$CAPTURE" | head -1)
ligne "durée de vie d'un certificat" "$(( ($(date -d "$fin" +%s) - $(date -d "$debut" +%s)) / 3600 )) heures"
