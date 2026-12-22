# inventaire : où se trouvent les données personnelles de Mme Martin, après
# les gestes du scénario (chapitre VII.5). Sourcé après systeme.sh ; compte,
# lieu par lieu, les lignes qui contiennent son nom, son courriel, son
# adresse, ou l'un de ses deux IBAN en entier.
MARTIN=("Claire Martin" "martin@example.com" "rue des Lilas" "IBAN")
# iban : les deux IBAN de Mme Martin, avec ou sans espaces.
iban() { grep -c -E '3000 ?4000 ?0312 ?3456 ?7890 ?143|3000 ?6000 ?0112 ?3456 ?7890 ?189'; }
# compte LIEU < TEXTE : une ligne du tableau.
compte() {
  local texte n l
  texte=$(cat)
  l=$(printf '  %-38s' "$1")
  for n in "${MARTIN[@]:0:3}"; do l+=$(printf '%10s' "$(grep -c -F "$n" <<<"$texte")"); done
  l+=$(printf '%10s' "$(iban <<<"$texte")")
  echo "$l"
}
inventaire() {
  printf '  %-38s%10s%10s%10s%10s\n' "lieu (lignes trouvées)" nom courriel adresse IBAN
  local base table
  for base in contrats sinistres indemnisation; do
    # Une ligne par enregistrement : pg_dump en mode COPY, table par table.
    docker exec "$PG" pg_dump -U postgres -a "$base" >"$BIN/dump-$base.sql"
    for table in $(awk '/^COPY /{ sub(/^public\./, "", $2); print $2 }' "$BIN/dump-$base.sql"); do
      texte=$(awk -v t="COPY public.$table " 'index($0, t) == 1 { dans = 1; next } /^\\\.$/ { dans = 0 } dans' "$BIN/dump-$base.sql")
      [ -n "$(compte x <<<"$texte" | tr -d ' x0')" ] || continue
      compte "base $base, table $table" <<<"$texte"
    done
  done
  for topic in $(rpk topic list 2>/dev/null | awk 'NR > 1 && $1 !~ /^(_|dlq)/ { print $1 }'); do
    rpk topic consume "$topic" -o start -o :end -f '%v\n' 2>/dev/null | compte "Redpanda, topic $topic"
  done
  docker exec "$NATS" sh -c 'find / -path "*jetstream*" -name "*.blk" -exec cat {} + 2>/dev/null' | tr -c '[:print:]\n' '\n' |
    compte "NATS, fichiers des streams"
  cat "$BIN"/*.log 2>/dev/null | compte "journaux des services"
  for c in $(docker ps --format '{{.Names}}' | grep sidecar); do docker logs "$c" 2>&1; done | compte "journaux des sidecars"
}
