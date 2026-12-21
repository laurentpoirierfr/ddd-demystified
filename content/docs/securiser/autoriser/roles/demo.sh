#!/usr/bin/env bash
# Chapitre VII.3.1 : les rôles ne suffisent pas. La politique d'accès de
# Sinistres, geste par geste, pour chaque personne du realm, face à ce que
# diraient les seuls rôles du jeton. Sans conteneur : un test Go.
#   ./demo.sh > resultats.txt
# Nécessite Go.
RACINE=$(cd "$(dirname "$0")/../../../../.." && pwd)
cd "$RACINE/exemples/sinistres" || exit 1
echo "== Le dossier S-000001 : contrat de Mme Martin, confié à M. Roussel"
go test -count=1 -v -run 'TestPolitique$' ./internal/domain/acces/ -matrice |
  grep -v '^=== RUN\|^--- PASS\|^PASS\|^ok'
