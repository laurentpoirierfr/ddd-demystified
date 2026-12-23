#!/bin/sh
# Les bases et les comptes, au premier démarrage de PostgreSQL (chapitre
# VIII.3). Chaque contexte a deux comptes :
#   - le propriétaire (contrats) : il possède la base, et passe les
#     migrations ;
#   - le service (contrats_service) : il lit et écrit les données, et ne
#     possède rien ; il ne peut ni créer, ni modifier, ni supprimer une
#     table, ni désarmer un déclencheur.
# Les mots de passe viennent du Secret postgres-comptes.
set -eu
sql() { psql -v ON_ERROR_STOP=1 --username postgres --no-password --quiet "$@"; }

# contexte BASE MDP_PROPRIÉTAIRE MDP_SERVICE DROITS
contexte() {
  sql <<SQL
CREATE ROLE $1 LOGIN PASSWORD '$2';
CREATE ROLE ${1}_service LOGIN PASSWORD '$3';
CREATE DATABASE $1 OWNER $1;
REVOKE ALL ON DATABASE $1 FROM PUBLIC;
GRANT CONNECT ON DATABASE $1 TO ${1}_service;
\connect $1
-- Toute table que le propriétaire crée (par une migration) donne ces
-- droits au service, et pas davantage.
ALTER DEFAULT PRIVILEGES FOR ROLE $1 IN SCHEMA public GRANT $4 ON TABLES TO ${1}_service;
ALTER DEFAULT PRIVILEGES FOR ROLE $1 IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO ${1}_service;
SQL
}
contexte contrats "$MDP_CONTRATS" "$MDP_CONTRATS_SERVICE" "SELECT, INSERT, UPDATE, DELETE"
contexte sinistres "$MDP_SINISTRES" "$MDP_SINISTRES_SERVICE" "SELECT, INSERT, UPDATE, DELETE"
# Le service du menu ne fait que lire : les changements passent par les
# migrations (chapitre VII.7).
contexte menu "$MDP_MENU" "$MDP_MENU_SERVICE" "SELECT"

# Les sauvegardes de base (chapitre VIII.8) : un compte qui ne peut que
# répliquer, c'est-à-dire copier les fichiers de l'instance, sans lire une
# table par une requête. pg_hba.conf ne laisse passer la réplication que
# pour lui, avec son mot de passe.
sql <<SQL
CREATE ROLE sauvegarde LOGIN REPLICATION PASSWORD '$MDP_SAUVEGARDE';
SQL
echo "host replication sauvegarde all scram-sha-256" >>"$PGDATA/pg_hba.conf"

# Indemnisation (le simulateur d'un service extérieur) et Keycloak gèrent
# leur schéma eux-mêmes : un seul compte, propriétaire de sa base.
for b in indemnisation keycloak; do
  mdp=$(eval echo "\$MDP_$(echo "$b" | tr a-z A-Z)")
  sql <<SQL
CREATE ROLE $b LOGIN PASSWORD '$mdp';
CREATE DATABASE $b OWNER $b;
REVOKE ALL ON DATABASE $b FROM PUBLIC;
SQL
done
