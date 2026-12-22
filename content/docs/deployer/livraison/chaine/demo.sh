#!/usr/bin/env bash
# VIII.6.1 : ce que la chaîne vérifie, rejoué sur le poste. govulncheck avec
# le Go du poste, puis avec celui que fixe go.work ; les images construites
# depuis des bases épinglées, leur binaire et leurs paquets analysés.
set -uo pipefail
ICI=$(cd "$(dirname "$0")" && pwd)
source "$ICI/../../cluster.sh"
SERVICES=(contrats sinistres espace-assure indemnisation menu)
# vulns MODULE : le résultat de govulncheck, en une ligne.
vulns() {
  local r
  r=$(cd "$RACINE/exemples/$1" && govulncheck ./... 2>&1 | grep -E 'affected by|No vulnerabilities' | tail -1)
  case $r in
    *"No vulnerabilities"*) echo "aucune" ;;
    *) echo "$r" | sed -E 's/.*affected by ([0-9]+) vulnerabilit(y|ies) from the Go standard library.*/\1, dans la bibliothèque standard/; s/.*affected by ([0-9]+) vulnerabilit.*/\1/' ;;
  esac
}

echo "== govulncheck, avec le Go du poste"
ligne "go version" "$(GOTOOLCHAIN=local go version | cut -d' ' -f3)"
for m in "${SERVICES[@]}"; do ligne "$m" "$(GOTOOLCHAIN=local vulns "$m")"; done

echo
echo "== govulncheck, avec la chaîne d'outils de go.work"
ligne "toolchain (go.work)" "$(sed -n 's/^toolchain //p' "$RACINE/go.work")"
ligne "go version" "$(cd "$RACINE" && go version | cut -d' ' -f3)"
for m in "${SERVICES[@]}"; do ligne "$m" "$(vulns "$m")"; done

echo
echo "== Les images, depuis des bases épinglées"
grep -h '^FROM' "$RACINE"/exemples/*/Dockerfile | sed -E 's/^FROM ([^ ]+).*/\1/' | sort -u |
  sed -E 's/@sha256:(.{12}).*/ @ sha256:\1…/; s/^/  /'
construire_tout || exit 1
D=$(mktemp -d)
for n in "${ORDRE[@]}"; do
  fichier "$REGISTRE/$n:$VERSION" /app/app "$D/app" >/dev/null
  b=$(GOWORK=off govulncheck -mode=binary "$D/app" 2>&1 | grep -c 'No vulnerabilities')
  t=$(analyser "$REGISTRE/$n:$VERSION" "$D" | jq '[.Results[]?.Vulnerabilities[]? | select(.Severity == "HIGH" or .Severity == "CRITICAL") | select(.FixedVersion)] | length')
  ligne "$n" "$(go version "$D/app" | cut -d' ' -f2), govulncheck : $([ "$b" = 1 ] && echo aucune || echo à voir), Trivy : $t"
done
rm -rf "$D"
