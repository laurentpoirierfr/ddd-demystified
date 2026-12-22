#!/usr/bin/env bash
# Chapitre VII.7.1 : un menu masqué ne protège rien. Pour chaque profil, ce
# que montre son menu, puis ce que répondent les services aux gestes que le
# menu ne lui montre pas : c'est leur réponse qui compte.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
. "$(dirname "$0")/../menu.sh"
preparer_autorisation

# essai PERSONNE GESTE MÉTHODE URL [CORPS] : le geste, et la réponse du
# service derrière son sidecar (les contrats listés, quand il y en a).
essai() {
  local qui=$1 geste=$2
  shift 2
  en "$qui" "$@"
  local detail
  detail=$(echo "$CORPS" | jq -r 'if .contrats then ([.contrats[].numero] | join(", ")) elif .detail then .detail else "" end' 2>/dev/null)
  echo "  $(col "${qui:-anonyme}" 9) $(col "$geste" 44) → $CODE $detail"
}

echo "== Ce que montre le menu"
printf '  %-9s %s\n' "anonyme" "$(menu_de "")"
for p in martin lefebvre roussel; do printf '  %-9s %s\n' "$p" "$(menu_de "$p")"; done
echo
echo "== Une page cachée s'ouvre : l'application n'est qu'un écran"
echo "  $(col anonyme 9) $(col "GET /contrats/H-1042 (la page)" 44) → $(curl -s -o /dev/null -w '%{http_code}' "$ESPACE/contrats/H-1042")"
echo "  $(col anonyme 9) $(col "GET /api/espace/H-1042 (les données)" 44) → $(curl -s -o /dev/null -w '%{http_code}' "$ESPACE/api/espace/H-1042")"
echo
echo "== Ce que répondent les services, menu ou pas"
essai martin "lister les contrats" GET "$SIDECAR_CONTRATS/v1/contrats"
essai martin "lister ceux de M. Durand" GET "$SIDECAR_CONTRATS/v1/contrats?courriel=durand@example.com"
essai martin "lire H-2077, le contrat de M. Durand" GET "$SIDECAR_CONTRATS/v1/contrats/H-2077"
essai martin "relever un plafond de H-1042" PUT "$SIDECAR_CONTRATS/v1/contrats/H-1042/garanties/incendie/plafond" '{"plafond_centimes":10000000}'
essai lefebvre "lister les contrats (pas dans son menu)" GET "$SIDECAR_CONTRATS/v1/contrats"
essai roussel "lister les contrats" GET "$SIDECAR_CONTRATS/v1/contrats"
arreter
