#!/usr/bin/env bash
# Chapitre VII.4.3 : un journal qu'on ne réécrit pas sans le voir. Le
# journal de Contrats après les gestes de VII.4.1 : la chaîne, le
# déclencheur, puis un administrateur de la base qui efface la décision de
# Mme Garnier, d'abord maladroitement, puis en recalculant toute la chaîne.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, Python 3, et Docker ou Podman.
. "$(dirname "$0")/../scenario.sh"
ICI=$(cd "$(dirname "$0")" && pwd)
ANCRE=$BIN/ancre-contrats
# psql_erreur BASE SQL : la seule erreur de PostgreSQL, s'il y en a une.
psql_erreur() { docker exec "$PG" psql -U postgres -d "$1" -Atqc "$2" 2>&1 | grep -v '^CONTEXT' | sed 's/^ERROR: */refusé : /;s/^/  /'; }
GARNIER=$(sql contrats "SELECT seq FROM audit WHERE acteur = 'garnier'")

echo "== Le journal de Contrats, tel que les gestes l'ont écrit"
journal_audit contrats -publier "$ANCRE" | sed 's/^/  /'
echo "  (la tête est publiée hors de la base : le rang et l'empreinte, $(wc -c <"$ANCRE") octets)"
echo
echo "== Réécrire une entrée : le déclencheur refuse"
psql_erreur contrats "UPDATE audit SET acteur = 'lefebvre' WHERE seq = $GARNIER"
psql_erreur contrats "DELETE FROM audit WHERE seq = $GARNIER"
psql_erreur contrats "TRUNCATE audit"
echo
echo "== Un administrateur désarme le déclencheur, et met l'entrée $GARNIER au nom de M. Lefebvre"
sql contrats "BEGIN; ALTER TABLE audit DISABLE TRIGGER audit_immuable;
  UPDATE audit SET acteur = 'lefebvre', roles = '{gestionnaire}' WHERE seq = $GARNIER;
  ALTER TABLE audit ENABLE TRIGGER audit_immuable; COMMIT;" >/dev/null
journal_audit contrats -objet H-1042 | grep modifier-plafond | sed 's/^/  /'
journal_audit contrats -verifier | sed 's/^/  /'
echo
echo "== Il recalcule toute la chaîne après l'entrée $GARNIER, et la tête"
{ echo "SET reecrire.seq = '$GARNIER';"; cat "$ICI/reecrire.sql"; } |
  docker exec -i "$PG" psql -U postgres -d contrats -q -v ON_ERROR_STOP=1 -v seq="$GARNIER" -f - >/dev/null || exit 1
journal_audit contrats -verifier | sed 's/^/  /'
echo "  confrontée à la tête publiée avant la réécriture :"
journal_audit contrats -ancre "$ANCRE" | grep '^ancre' | sed 's/^/  /'
exit 0
