#!/usr/bin/env bash
# VIII.4.3 : le pod et ses secrets. Ce que Pod Security refuse, ce qu'un pod
# peut demander à l'API de Kubernetes, et ce que l'on lit dans etcd.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
BUSYBOX=docker.io/library/busybox:1.37

echo "== Pod Security : le niveau restricted"
ligne "niveau de l'espace de noms" "$("${K[@]}" get ns assurance -o jsonpath='{.metadata.labels.pod-security\.kubernetes\.io/enforce}')"
ligne "pods en écart" "$("${K[@]}" label --dry-run=server --overwrite ns assurance \
  pod-security.kubernetes.io/enforce=restricted 2>&1 | grep -c 'violate')"
# Un pod ordinaire : busybox, en root, sans rien déclarer.
r=$("${KA[@]}" run root --restart=Never --image="$BUSYBOX" -- sleep 60 2>&1)
echo "  un pod busybox ordinaire :"
echo "$r" | sed -E 's/.*violates PodSecurity "([^"]*)": /    refusé, \1 :\n/; s/\), /)\n/g' | sed 's/^\([a-z]\)/    \1/'

echo
echo "== Le compte de service"
# jetons : les pods en marche, et ceux à qui Kubernetes a monté un jeton de
# l'API (le volume kube-api-access).
jetons() {
  "${KA[@]}" get pods --field-selector=status.phase=Running -o json |
    jq -r '"\(.items | length) pods, \([.items[] | select([.spec.volumes[]?.name] | any(startswith("kube-api-access")))] | length) avec un jeton"'
}
ligne "automountServiceAccountToken" "$("${KA[@]}" get serviceaccount default -o jsonpath='{.automountServiceAccountToken}')"
ligne "avant redémarrage" "$(jetons)"
# Le réglage vaut pour les pods créés ensuite : on les recrée.
for d in $("${KA[@]}" get deployments,statefulsets -o name); do "${KA[@]}" rollout restart "$d" >/dev/null; done
for d in $("${KA[@]}" get deployments,statefulsets -o name); do "${KA[@]}" rollout status "$d" --timeout=300s >/dev/null; done
# Les anciens pods, le temps qu'ils s'arrêtent.
for _ in $(seq 120); do
  [ "$("${KA[@]}" get pods -o json | jq '[.items[] | select(.metadata.deletionTimestamp)] | length')" = 0 ] && break
  sleep 1
done
ligne "après redémarrage" "$(jetons)"
ligne "default lit les Secrets" "$("${K[@]}" auth can-i get secrets -n assurance --as=system:serviceaccount:assurance:default)"
ligne "default liste les pods" "$("${K[@]}" auth can-i list pods -n assurance --as=system:serviceaccount:assurance:default)"

echo
echo "== Dans etcd"
etcd() {
  "${K[@]}" -n kube-system exec "etcd-$PROFIL" -- etcdctl --cacert=/var/lib/minikube/certs/etcd/ca.crt \
    --cert=/var/lib/minikube/certs/etcd/server.crt --key=/var/lib/minikube/certs/etcd/server.key \
    get "$1" --print-value-only
}
S=$(secret_de espace-assure)
VALKEY=$("${KA[@]}" get secret -o name | grep '/valkey-' | cut -d/ -f2)
MDP=$("${KA[@]}" get secret "$VALKEY" -o jsonpath='{.data.VALKEY_PASSWORD}' | base64 -d)
ligne "le Secret valkey, en tête" "$(etcd "/registry/secrets/assurance/$VALKEY" | head -c 27 | tr -d '\0')…"
ligne "son mot de passe, en clair" "$(etcd "/registry/secrets/assurance/$VALKEY" | grep -a -c -F -e "$MDP") fois"
CM=$("${KA[@]}" get configmap -o name | grep '/environnement-' | cut -d/ -f2)
VAL=$("${KA[@]}" get configmap "$CM" -o jsonpath='{.data.AUTH_ISSUER}')
ligne "AUTH_ISSUER, dans la ConfigMap" "$(etcd "/registry/configmaps/assurance/$CM" | grep -a -c -F -e "$VAL") fois en clair"
ligne "Secrets chiffrés, tous espaces" "$(for s in $("${K[@]}" get secrets -A -o jsonpath='{range .items[*]}{.metadata.namespace}/{.metadata.name}{"\n"}{end}'); do
  etcd "/registry/secrets/$s" | head -c 18 | tr -d '\0'; echo; done | grep -c '^k8s:enc:secretbox') sur $("${K[@]}" get secrets -A --no-headers | wc -l)"
ligne "la clé, sur le nœud" "$(minikube -p "$PROFIL" ssh -- "sudo stat -c '%A %U' /var/lib/minikube/certs/chiffrement.yaml" | tr -d '\r')"
