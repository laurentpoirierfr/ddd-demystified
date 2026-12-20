#!/usr/bin/env bash
# Chapitre V.7.1 : les règles du dossier de sinistre en given-when-then, puis
# trois erreurs glissées dans le code, et les scénarios qui les trouvent
# (exemples/sinistres).
#   ./demo.sh > resultats.txt
# Nécessite Go. Les erreurs sont glissées par go test -overlay, dans des
# copies temporaires : le dépôt n'est jamais modifié.
set -uo pipefail
cd "$(dirname "$0")/../../../../../exemples/sinistres"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
pkg=./internal/domain/sinistre

echo "== Les règles, écrites par les scénarios"
go test -count=1 -v -run '^TestRegles$' "$pkg" -args -spec 2>&1 | grep -v -E '^=== RUN|--- PASS|^PASS$|^ok '
echo
echo "== Combien, et en combien de temps"
go test -count=1 -v -run '^TestRegles$' "$pkg" 2>&1 | grep -c -- '    --- PASS' | sed 's/$/ scénarios réussis/'
go test -count=1 -cover -run '^TestRegles$' "$pkg" | sed -E 's/.*coverage: ([0-9.]+%).*/couverture du paquet sinistre : \1/'
go test -count=1 -run '^TestRegles$' "$pkg" | awk '{print "durée du paquet, compilation exclue : " $3}'

# mutant NOM FICHIER AVANT APRES : copie FICHIER avec une erreur, et joue les
# scénarios contre cette copie.
mutant() {
  local nom=$1 fichier=$2 avant=$3 apres=$4
  grep -qF -- "${avant//\\/}" "$fichier" || { echo "mutant $nom : texte introuvable dans $fichier"; exit 1; }
  local copie="$tmp/$nom.go"
  sed "s|$avant|${apres//&/\\&}|" "$fichier" > "$copie"
  printf '{"Replace":{"%s":"%s"}}' "$PWD/$fichier" "$copie" > "$tmp/$nom.json"
  echo
  echo "== Erreur : $nom"
  echo "   $fichier"
  echo "   - ${avant//\\/}"
  echo "   + $apres"
  local sortie
  sortie=$(go test -count=1 -overlay "$tmp/$nom.json" -run '^TestRegles$' "$pkg" 2>&1)
  echo "$sortie" | grep -c -- '    --- FAIL' | sed 's/$/ scénario(s) en échec/'
  echo "$sortie" | grep -v -E '_test\.go:[0-9]+: *$|^ *$' | grep -E '^ {4}(règle|  )' | sed -E 's/^ {12}//'
}

mutant "le plafond avant la franchise" internal/domain/valeur/franchise.go \
  'return dommages.AuDela(f.Sur(dommages)).AuPlus(plafond)' \
  'return dommages.AuPlus(plafond).AuDela(f.Sur(dommages))'
mutant "la demande en cours oubliée" internal/domain/sinistre/sinistre.go \
  'if r.Demande() != s.Demande() {' \
  'if r.Demande() == "" {'
mutant "l'escalade sans mémoire" internal/domain/sinistre/sinistre.go \
  'if s.etat == EnExpertise && !s.escalade {' \
  'if s.etat == EnExpertise {'
mutant "le délai de relance allongé" internal/domain/sinistre/sinistre.go \
  'DelaiRelanceExpert    = 10 \* 24 \* time.Hour' \
  'DelaiRelanceExpert    = 12 * 24 * time.Hour'
