#!/usr/bin/env bash
# Chapitre I.3.3 : les outils des démonstrations du livre, et leurs versions
# sur la machine de l'auteur. Un outil absent est signalé, pas installé.
#   ./demo.sh > resultats.txt
set -uo pipefail
version() {
	local nom=$1; shift
	if command -v "$1" >/dev/null 2>&1; then
		printf '%-12s %s\n' "$nom" "$("$@" 2>&1 | head -1)"
	else
		printf '%-12s %s\n' "$nom" "absent"
	fi
}
version Go         go version
version Podman     podman --version
version kubectl    kubectl version --client
version minikube   minikube version --short
version Helm       helm version --short
version Hugo       sh -c 'hugo version | cut -d- -f1'
version Node.js    node --version
