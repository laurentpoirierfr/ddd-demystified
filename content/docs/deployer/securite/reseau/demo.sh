#!/usr/bin/env bash
# VIII.4.1 : qui parle à qui. Les mêmes essais, sans puis avec les
# politiques réseau : depuis le menu (un pod que l'on suppose compromis),
# depuis le BFF, puis depuis un pod qui se fait passer pour l'API Contrats.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
BUSYBOX=docker.io/library/busybox:1.37
IP=$("${KA[@]}" get pods -l app.kubernetes.io/name=contrats-api -o jsonpath='{.items[0].status.podIP}')
# L'appel que l'API Contrats croirait venir de son sidecar : de faux en-têtes.
FAUX="http 'H-1042, faux en-têtes, port 8080' http://$IP:8080/v1/contrats/H-1042 X-Forwarded-User:intrus X-Forwarded-Preferred-Username:intrus X-Forwarded-Groups:gestionnaire"
DEPUIS_MENU="$SONDES
port 'PostgreSQL' postgres 5432
port 'le coffre' coffre 5432
port 'les sessions (Valkey)' valkey 6379
port 'NATS' nats 4222
port 'Redpanda' redpanda 9092
$FAUX
port 'Internet' 1.1.1.1 443"

echo "== Sans politique réseau : depuis le menu"
"${KA[@]}" delete networkpolicy --all >/dev/null
sleep 3
depuis menu "$BUSYBOX" "$DEPUIS_MENU" | tableau

"$MANIFESTES/deployer.sh" >/dev/null
sleep 3
echo
echo "== Avec les politiques : depuis le menu"
echo "  politiques dans l'espace de noms : $("${KA[@]}" get networkpolicy --no-headers | wc -l)"
depuis menu "$BUSYBOX" "$DEPUIS_MENU" | tableau

echo
echo "== Avec les politiques : depuis le BFF"
depuis espace-assure "$BUSYBOX" "$SONDES
port 'Contrats, par son sidecar' contrats-api 80
port 'Contrats, port 8080' $IP 8080
port 'les sessions (Valkey)' valkey 6379
port 'Keycloak, par Traefik' keycloak.localhost 18200
port 'PostgreSQL' postgres 5432" | tableau

echo
echo "== Une étiquette n'est pas une identité"
# Un pod sans étiquette, puis le même avec celle de l'API Contrats : qui peut
# créer un pod dans l'espace de noms choisit ses droits réseau.
for etiquette in "" "contrats-api"; do
  "${KA[@]}" run imposteur --restart=Never --quiet --image="$BUSYBOX" \
    ${etiquette:+--labels=app.kubernetes.io/name=$etiquette} --overrides='{"spec": {
      "securityContext": {"runAsNonRoot": true, "runAsUser": 65532, "seccompProfile": {"type": "RuntimeDefault"}},
      "containers": [{"name": "imposteur", "image": "'"$BUSYBOX"'", "command": ["sh", "-c", "sleep 3600"],
        "securityContext": {"allowPrivilegeEscalation": false, "capabilities": {"drop": ["ALL"]}}}]}}' >/dev/null
  "${KA[@]}" wait --for=condition=Ready pod/imposteur --timeout=60s >/dev/null
  echo "  étiquette : ${etiquette:-aucune}"
  "${KA[@]}" exec imposteur -- sh -c "$SONDES
port 'le coffre' coffre 5432
port 'Redpanda' redpanda 9092" | tableau
  "${KA[@]}" delete pod imposteur --now >/dev/null
done
