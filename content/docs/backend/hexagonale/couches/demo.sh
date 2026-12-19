#!/usr/bin/env bash
# Chapitre V.1.1 : les couches du service Contrats et leur règle de dépendance (exemples/contrats).
#   ./demo.sh > resultats.txt
# Nécessite Go. Aucun conteneur.
set -uo pipefail
ici=$(cd "$(dirname "$0")" && pwd)
cd "$ici/../../../../../exemples/contrats"
M=github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/

echo "== les paquets, ce qu'ils importent du module, et leurs bibliothèques tierces"
go list -f '{{.ImportPath}}|{{join .Imports ","}}|{{len .GoFiles}}' ./... | python3 "$ici/couches.py" "$M"

echo
echo "== lignes de Go par couche (hors tests et code généré)"
for c in domain app adapters platform; do
  n=$(find internal/$c -name '*.go' ! -name '*_test.go' ! -name '*.gen.go' -exec cat {} + | wc -l)
  printf '%-10s %5d\n' "$c" "$n"
done
printf '%-10s %5d\n' "cmd" "$(find cmd -name '*.go' ! -name '*_test.go' -exec cat {} + | wc -l)"

echo
echo "== go test ./internal (la règle de dépendance)"
go test -count=1 -v ./internal 2>&1 | grep -E "^(--- |PASS|FAIL|ok)" | sed -E "s/ \([0-9.]+s\)//; s/\t[0-9.]+s$//"

echo
echo "== un domaine qui importe le pilote PostgreSQL"
viole=internal/domain/contrat/viole.go
trap 'rm -f "$viole"' EXIT
cat > "$viole" <<'GO'
package contrat

import "github.com/jackc/pgx/v5"

// Lire depuis le domaine : la tentation à laquelle la règle résiste.
var _ = pgx.Identifier{"contrats"}
GO
go test -count=1 ./internal 2>&1 | grep -E "architecture_test|^(FAIL|ok)" | sed -E "s/\t[0-9.]+s$//; s/^ +//"
rm -f "$viole"
