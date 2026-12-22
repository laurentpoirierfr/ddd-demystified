#!/usr/bin/env bash
# Le DNS du cluster (chapitre VIII.2.3) : les noms en .localhost mènent à
# Traefik. Le navigateur résout keycloak.localhost vers le poste, où
# « kubectl port-forward » ouvre Traefik sur le port 18200 ; un pod le
# résout, grâce à cette règle, vers le service de Traefik, sur le même port.
# Une seule adresse, http://keycloak.localhost:18200, vaut donc pour les deux :
# c'est celle de l'émetteur des jetons.
#   ./coredns.sh [CONTEXTE]   (ddd-demystified par défaut)
set -euo pipefail
CONTEXTE=${1:-ddd-demystified}
REGLE='    rewrite name regex ^([^.]+)\.localhost\.$ traefik.traefik.svc.cluster.local. answer auto'
corefile=$(kubectl --context="$CONTEXTE" -n kube-system get configmap coredns -o jsonpath='{.data.Corefile}')
if grep -qF 'localhost\.$ traefik' <<<"$corefile"; then
  echo "règle déjà en place"
  exit 0
fi
# La règle va juste avant le plugin kubernetes, qui répondrait sinon.
nouveau=$(awk -v regle="$REGLE" '/^    kubernetes / && !fait {print regle; fait = 1} {print}' <<<"$corefile")
kubectl --context="$CONTEXTE" -n kube-system create configmap coredns --from-literal=Corefile="$nouveau" \
  --dry-run=client -o yaml | kubectl --context="$CONTEXTE" replace -f - >/dev/null
kubectl --context="$CONTEXTE" -n kube-system rollout restart deployment coredns >/dev/null
kubectl --context="$CONTEXTE" -n kube-system rollout status deployment coredns --timeout=120s >/dev/null
echo "règle ajoutée : *.localhost → traefik.traefik.svc.cluster.local"
