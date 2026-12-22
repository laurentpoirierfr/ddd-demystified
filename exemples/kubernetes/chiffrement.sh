#!/usr/bin/env bash
# Chiffre les Secrets dans etcd (chapitre VIII.4), sur le cluster minikube du
# livre. Sans lui, l'API de Kubernetes range chaque Secret en clair dans
# etcd : qui lit le disque ou une sauvegarde d'etcd lit les mots de passe.
#
# Le fournisseur secretbox (XSalsa20 et Poly1305) chiffre chaque Secret avec
# une clé locale, rangée sur le nœud à côté des certificats du cluster. C'est
# mieux que rien, pas plus : la clé est sur la même machine qu'etcd. En
# production, un fournisseur KMS garde la clé dans un service à part (KMS du
# fournisseur de cloud, Vault), et l'API de Kubernetes ne la voit jamais.
#
# Le script modifie le manifeste statique de l'API server : kubelet le
# relance seul. Il est idempotent. Un « minikube start » qui régénère le
# manifeste retire l'option : relancer alors le script.
set -euo pipefail

PROFIL=${PROFIL:-ddd-demystified}
K=(kubectl --context="$PROFIL")
CONF=/var/lib/minikube/certs/chiffrement.yaml
MANIFESTE=/etc/kubernetes/manifests/kube-apiserver.yaml
noeud() { minikube -p "$PROFIL" ssh -- "$@"; }

if noeud "sudo grep -q encryption-provider-config $MANIFESTE" 2>/dev/null; then
  echo "déjà chiffré"
  exit 0
fi

# La clé : 32 octets aléatoires, créés sur le nœud ; ils n'en sortent pas.
noeud "sudo test -f $CONF || { umask 077; K=\$(head -c 32 /dev/urandom | base64); sudo tee $CONF >/dev/null <<EOF
apiVersion: apiserver.config.k8s.io/v1
kind: EncryptionConfiguration
resources:
  - resources: [secrets]
    providers:
      - secretbox:
          keys:
            - name: cle-1
              secret: \$K
      # Pour relire les Secrets écrits avant le chiffrement.
      - identity: {}
EOF
}"
noeud "sudo cp $MANIFESTE /etc/kubernetes/kube-apiserver.yaml.avant-chiffrement"
noeud "sudo sed -i 's|^    - kube-apiserver$|    - kube-apiserver\n    - --encryption-provider-config=$CONF|' $MANIFESTE"

# kubelet voit le manifeste changé et relance l'API server.
sleep 10
for _ in $(seq 60); do
  "${K[@]}" get --raw /readyz >/dev/null 2>&1 && break
  sleep 2
done
"${K[@]}" get --raw /readyz >/dev/null

# Les Secrets déjà écrits restent en clair tant qu'ils ne sont pas réécrits :
# les relire et les réécrire tous les fait passer par le chiffrement.
"${K[@]}" get secrets --all-namespaces -o json | "${K[@]}" replace -f - >/dev/null
echo "Secrets chiffrés : $("${K[@]}" get secrets --all-namespaces --no-headers | wc -l)"
