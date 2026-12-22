#!/usr/bin/env bash
# VIII.3.3 : les sessions partagées. Deux copies du BFF, Mme Martin
# connectée, une copie supprimée ; ce que Valkey garde ; Valkey redémarré.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
ouvrir || exit 1
trap fermer EXIT
VK=$(sed -n 's/^VALKEY_PASSWORD=//p' "$MANIFESTES/overlays/minikube/secrets/valkey.env")
valkey() { "${KA[@]}" exec deploy/valkey -- valkey-cli --no-auth-warning -a "$VK" "$@"; }
pods_bff() { "${KA[@]}" get pods -l app.kubernetes.io/name=espace-assure --field-selector=status.phase=Running -o jsonpath='{.items[*].metadata.name}'; }
moi() { curl -s -b "$COOKIE" "$ESPACE/api/moi" | jq -c .; }

# connexion : Mme Martin se connecte dans le navigateur (curl ne garde pas
# les cookies Secure de Keycloak sur http) ; la démonstration reprend son
# cookie de session.
connexion() { COOKIE=$(navigateur "$(dirname "$0")/connexion.js" && rm -rf "$SORTIE"); }
COOKIE=
echo "== Deux copies du BFF"
echo "  pods : $(pods_bff | wc -w)"
valkey FLUSHDB >/dev/null
depuis=$(date -u +%Y-%m-%dT%H:%M:%SZ)
connexion
echo "  Mme Martin connectée : $(moi)"
qui=$(for p in $(pods_bff); do "${KA[@]}" logs "$p" --since-time="$depuis" 2>/dev/null | grep -q '"msg":"signed in"' && echo "$p"; done | head -1)
for _ in $(seq 20); do moi >/dev/null; done
echo "  lectures de /api/moi, par copie : $(for p in $(pods_bff); do "${KA[@]}" logs "$p" --since-time="$depuis" 2>/dev/null | grep -c '"path":"/api/moi"'; done | paste -sd+ | sed 's/+/ et /') appels"

echo
echo "== La copie qui a ouvert la session disparaît"
"${KA[@]}" delete pod "$qui" --wait=true >/dev/null
echo "  supprimé : la copie qui a reçu le retour de Keycloak"
echo "  Mme Martin : $(moi)"
CORPS=$(curl -s -b "$COOKIE" "$ESPACE/api/contrats")
echo "  ses contrats : $(jq -r '[.contrats[]?.numero] | join(", ")' <<<"$CORPS")"
pret_en espace-assure

echo
echo "== Ce que Valkey garde"
cles=$(valkey --scan)
echo "  clés : $(wc -l <<<"$cles")"
cle=$(grep '^session:' <<<"$cles" | head -1)
echo "  la clé : ${cle:0:16}… ($(( ${#cle} - 8 )) caractères hexadécimaux après « session: »)"
echo "  l'identifiant du cookie dans la clé : $(grep -q "${COOKIE#*=}" <<<"$cle" && echo oui || echo non)"
valeur=$(valkey --raw GET "$cle" | base64 -w0)
echo "  la valeur : $(base64 -d <<<"$valeur" | wc -c) octets, un jeton JWT lisible : $(base64 -d <<<"$valeur" | grep -qa 'eyJ' && echo oui || echo non)"
echo "  durée de vie restante : $(( $(valkey TTL "$cle") / 3600 )) h"

echo
echo "== Valkey redémarre"
"${KA[@]}" delete pod -l app.kubernetes.io/name=valkey --wait=true >/dev/null
"${KA[@]}" rollout status deployment/valkey --timeout=120s >/dev/null
for _ in $(seq 50); do [ "$(curl -s -o /dev/null -w '%{http_code}' -b "$COOKIE" "$ESPACE/api/moi")" = 200 ] && break; sleep 0.5; done
echo "  Mme Martin : $(moi)"
connexion
echo "  après une nouvelle connexion : $(moi)"
