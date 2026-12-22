#!/usr/bin/env bash
# VIII.2.3 : l'entrée du cluster. Une adresse pour le navigateur et pour les
# pods, les routes de Traefik, l'API des partenaires derrière ForwardAuth,
# et Mme Martin dans son espace.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
installer >/dev/null && remettre_a_zero || exit 1
ouvrir || exit 1
trap fermer EXIT
# dans_un_pod COMMANDE : une commande dans un pod jetable du cluster, avec
# les outils de busybox. Pas curl : curl, comme les navigateurs, envoie
# lui-même les noms en .localhost sur la boucle locale, sans demander au DNS.
dans_un_pod() {
  "${KA[@]}" run "essai-$RANDOM" --rm -i --restart=Never --quiet --image=docker.io/library/busybox:1.37 \
    --command -- sh -c "$1" 2>/dev/null
}
SOUSCRIPTION='{"numero":"H-1042","assure":{"nom":"Claire Martin","courriel":"martin@example.com"},
  "bien":{"adresse":"12 rue des Lilas, Lyon","valeur_centimes":30000000},"effet":"2026-01-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":14000000},
    {"nature":"degat-des-eaux","franchise":{"fixe_centimes":30000},"plafond_centimes":200000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":14000000}]}'

echo "== Une adresse, deux chemins"
echo "  sur le poste : keycloak.localhost → $(curl -s -o /dev/null -w '%{remote_ip}' "$KEYCLOAK/") (la boucle locale), où port-forward ouvre Traefik"
echo "  dans un pod  : keycloak.localhost → $(dans_un_pod 'nslookup keycloak.localhost' | awk '/^Address: / {a = $2} END {print a}'), le service de Traefik ($("${K[@]}" -n traefik get svc traefik -o jsonpath='{.spec.clusterIP}'))"
echo "  émetteur vu du poste : $(curl -s "$ISSUER/.well-known/openid-configuration" | jq -r .issuer)"
echo "  émetteur vu d'un pod : $(dans_un_pod 'wget -qO- http://keycloak.localhost:18200/realms/assurance/.well-known/openid-configuration' | jq -r .issuer | head -1)"

echo
echo "== Les routes de Traefik"
"${KA[@]}" get ingress -o json | jq -r '.items[] | .metadata as $m | .spec.rules[] | .host as $h | .http.paths[] |
  "  \($h)\(if .path == "/" then "" else .path end) → \(.backend.service.name)\(if $m.annotations["traefik.ingress.kubernetes.io/router.middlewares"] then ", après verifier-jeton" else "" end)"'
echo "  un autre nom : $(curl -s -o /dev/null -w '%{http_code}' http://autre.localhost:18200/)"

echo
echo "== L'API des partenaires, derrière ForwardAuth"
appel "" GET "$API/v1/contrats"
echo "  sans jeton                          : $CODE $(tr -d '\n' <<<"$CORPS")"
appel "$(jeton durand intranet)" GET "$API/v1/contrats"
echo "  jeton de l'intranet, pas pour Contrats : $CODE $(tr -d '\n' <<<"$CORPS")"
LEFEBVRE=$(jeton lefebvre)
appel "$LEFEBVRE" POST "$API/v1/contrats" "$SOUSCRIPTION"
echo "  M. Lefebvre souscrit H-1042         : $CODE"
appel "$LEFEBVRE" GET "$API/v1/contrats"
echo "  M. Lefebvre liste les contrats      : $CODE, $(jq -r '[.contrats[].numero] | join(", ")' <<<"$CORPS")"

echo
echo "== Mme Martin, dans son espace"
navigateur "$ICI/parcours.js" || exit 1
cp "$SORTIE/martin.png" "$ICI/martin.png" && rm -rf "$SORTIE"
