# Sourcé par les démonstrations du chapitre V.10 : une copie jetable des
# exemples, pour y changer le code comme le ferait un développeur, sans
# toucher au dépôt. Définit COPIE, CONTRATS, SINISTRES, et les fonctions
# changer (sed sur un fichier de la copie), retablir (le fichier d'origine)
# et essai (go test filtré).
set -uo pipefail
RACINE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../.." && pwd)"
COPIE="$(mktemp -d)"
trap 'rm -rf "$COPIE"' EXIT
cp "$RACINE/go.work" "$COPIE/"
rsync -a --exclude node_modules --exclude dist --exclude .cache "$RACINE/exemples" "$COPIE/"
CONTRATS="$COPIE/exemples/contrats"
SINISTRES="$COPIE/exemples/sinistres"

# changer FICHIER EXPRESSION : applique une substitution sed (-E) et montre
# les lignes changées.
changer() {
  local f="$1"; shift
  sed -i -E "$1" "$COPIE/exemples/$f"
  diff -u "$RACINE/exemples/$f" "$COPIE/exemples/$f" | grep -E '^[-+][^-+]' | sed 's/^/    /'
}

# retablir FICHIER... : remet les fichiers d'origine.
retablir() {
  for f in "$@"; do cp "$RACINE/exemples/$f" "$COPIE/exemples/$f"; done
}

# essai MODULE PAQUET MOTIF : go test -v, sans le bruit (en-têtes, durées).
essai() {
  (cd "$COPIE/exemples/$1" && go test -count=1 -v -run "$3" "$2" 2>&1) \
    | grep -v -E "^(=== RUN|ok |FAIL	|\?   )" \
    | sed -E "s/^ +[a-z_]+_test.go:[0-9]+: /  /; s/ \([0-9.]+s\)//"
}

# resultat MODULE PAQUET MOTIF : ok ou FAIL, les tests échoués et leurs erreurs.
resultat() {
  (cd "$COPIE/exemples/$1" && go test -count=1 -run "$3" "$2" 2>&1) \
    | grep -E "^(ok|FAIL	|--- FAIL)|_test.go:[0-9]+: " \
    | sed -E "s/\t[0-9.]+s$//; s#github.com/laurentpoirierfr/ddd-demystified/exemples/##; s/ \([0-9.]+s\)//; s/^ +[a-z_]+_test.go:[0-9]+: /    /"
}
