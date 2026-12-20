#!/usr/bin/env bash
# Chapitre VI.4.3 : où tester quoi. Dans une copie jetable du dépôt, six
# bogues réalistes, injectés un par un ; pour chacun, les quatre niveaux de
# tests de l'espace assuré : le domaine de Sinistres (chapitre V.7), le BFF
# avec ses tests de contrat (VI.1, VI.3), les composants (VI.4.1) et les
# parcours devant le système complet (VI.4.2).
#   ./demo.sh > resultats.txt
# Nécessite Go, jq, rsync, Python 3, et Docker ou Podman. Dure une dizaine de
# minutes ; les durées varient d'un passage à l'autre.
set -uo pipefail
RACINE=$(cd "$(dirname "$0")/../../../../.." && pwd)
C=$(mktemp -d)
trap 'rm -rf "$C"' EXIT
rsync -a --exclude .git --exclude /public --exclude /resources --exclude 'exemples/*/bin' "$RACINE/" "$C/"
export GOWORK=off
FRONT=$C/exemples/espace-assure/frontend
node() {
  command docker run --rm --userns=keep-id -e HOME=/tmp --volume "$FRONT:/app" --workdir /app \
    docker.io/library/node:24-alpine "$@" 2> >(grep -v "Emulate Docker CLI" >&2)
}
# Les parcours : le système de la copie, démarré pour l'occasion.
cat > "$C/parcours.sh" <<'FIN'
. "$1/content/docs/backend/integration/systeme.sh"
# Le système du passage précédent libère ses ports en quelques secondes.
for _ in $(seq 60); do
  libre=1
  for p in 18141 18142 18143 18144 18145 "$PG_PORT" "$RP_PORT" "$NATS_PORT"; do
    (exec 3<>"/dev/tcp/127.0.0.1/$p") 2>/dev/null && libre=0
  done
  [ "$libre" = 1 ] && break
  sleep 1
done
demarrer >/dev/null 2>&1 || exit 2
demarrer_indemnisation >/dev/null 2>&1
demarrer_bff espace-assure 127.0.0.1:18145 >/dev/null 2>&1
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
parcours 2>&1 | sed -E 's/\x1b\[[0-9;]*m//g' > "$1/parcours.log"
exit 0
FIN

# Chaque niveau rend « nombre de tests réussis / nombre de tests » et sa durée.
duree() { echo "$(( ($(date +%s%N) - $1) / 100000000 ))" | sed -E 's/(.)$/.\1/; s/^\./0./'; }
gotests() { (cd "$1" && go test -count=1 -json "${@:2}" 2>/dev/null) |
  jq -rs '[.[] | select(.Test and (.Action=="pass" or .Action=="fail"))] | "\([.[] | select(.Action=="pass")] | length)/\(length)"'; }
domaine() { gotests "$C/exemples/sinistres" ./internal/domain/...; }
bff() { gotests "$C/exemples/espace-assure" ./...; }
composants() { node npx vitest run 2>&1 | sed -E 's/\x1b\[[0-9;]*m//g' |
  awk '/^ +Tests +[0-9]/ { p = 0; f = 0; for (i = 1; i <= NF; i++) { if ($(i+1) ~ /^passed/) p = $i; if ($(i+1) ~ /^failed/) f = $i } print p "/" p + f }'; }
parcours() {
  node npm run build >/dev/null 2>&1 || { echo "compile"; return; }
  : > "$C/parcours.log"
  bash "$C/parcours.sh" "$C" || { echo "systeme"; return; }
  awk '/ passed /{p=$1} / failed$/{f=$1} END { print p+0 "/" p+f }' "$C/parcours.log"
}

# remplacer FICHIER ANCIEN NOUVEAU, dans la copie.
remplacer() {
  grep -qF -- "$2" "$C/$1" || { echo "échec : « $2 » introuvable dans $1" >&2; exit 1; }
  python3 -c 'import sys; p,a,b=sys.argv[1:]; s=open(p).read(); open(p,"w").write(s.replace(a,b))' "$C/$1" "$2" "$3"
}
verdict() {
  local r=$1
  if [ "$r" = compile ]; then echo "ATTRAPÉ (ne compile pas)"
  elif [ "$r" = systeme ] || [ "${r##*/}" = 0 ]; then echo "ERREUR : le niveau n'a pas pu tourner ($r)"
  elif [ "${r%%/*}" = "${r##*/}" ]; then echo "passe"
  else echo "ATTRAPÉ (${r} tests réussis)"; fi
}

echo "== Sans bogue : chaque niveau, ses tests et sa durée (compilation comprise)"
for niveau in domaine bff composants parcours; do
  t=$(date +%s%N); r=$($niveau); printf '  %-12s %7s tests réussis   %5s s\n' "$niveau" "$r" "$(duree "$t")"
done

BOGUES=(
  "une clé neuve après une erreur|exemples/espace-assure/frontend/src/espace/Declarer.tsx|      // La clé est gardée : renvoyer la même saisie ne crée pas de doublon.|      setCle(crypto.randomUUID())"
  "les refus restent en bas du formulaire|exemples/espace-assure/frontend/src/espace/Declarer.tsx|if (champ && champ in form)|if (champ && champ in form && champ === 'aucun')"
  "le suivi s'arrête après un rechargement|exemples/espace-assure/frontend/src/espace/suivi.ts|delai = Math.min(delai * 2, DERNIER)|delai = Math.min(delai * 2, DERNIER); return"
  "le BFF perd le motif d'un refus|exemples/espace-assure/internal/compose/compose.go|Etat: s.Etat, Motif: s.Motif,|Etat: s.Etat,"
  "le BFF renomme un champ, sans régénérer|exemples/espace-assure/internal/compose/compose.go|Indemnite int64     \`json:\"indemnite_centimes\"\`|Indemnite int64     \`json:\"indemnite\"\`"
  "Sinistres oublie la franchise|exemples/sinistres/internal/domain/sinistre/sinistre.go|valeur.Indemnite(dommages, s.garantie.Franchise, s.garantie.Plafond)|valeur.Indemnite(dommages, valeur.Franchise{}, s.garantie.Plafond)"
)
echo
echo "== Six bogues, injectés un par un : qui les attrape ?"
for b in "${BOGUES[@]}"; do
  IFS='|' read -r titre fichier avant apres <<< "$b"
  cp "$C/$fichier" "$C/$fichier.orig"
  remplacer "$fichier" "$avant" "$apres"
  echo "  $titre"
  for niveau in domaine bff composants parcours; do
    printf '      %-12s %s\n' "$niveau" "$(verdict "$($niveau)")"
  done
  mv "$C/$fichier.orig" "$C/$fichier"
done
