#!/bin/sh
# Le coffre des clés (chapitre VII.5), au premier démarrage de son instance.
# Hors des bases des contextes : une copie de la base de Sinistres ne
# contient pas les clés qui ouvrent ses données. Un compte par usage :
#   - coffre : propriétaire de la table ;
#   - coffre_contrats, coffre_sinistres : créent et lisent des clés ;
#   - coffre_oubli : lit et oublie (la commande oubli, jamais les services) ;
#   - coffre_sauvegarde : lit, pour les sauvegardes.
set -eu
psql -v ON_ERROR_STOP=1 --username postgres --no-password --quiet <<SQL
CREATE ROLE coffre LOGIN PASSWORD '$MDP_COFFRE';
CREATE ROLE coffre_contrats LOGIN PASSWORD '$MDP_COFFRE_CONTRATS';
CREATE ROLE coffre_sinistres LOGIN PASSWORD '$MDP_COFFRE_SINISTRES';
CREATE ROLE coffre_oubli LOGIN PASSWORD '$MDP_COFFRE_OUBLI';
CREATE ROLE coffre_sauvegarde LOGIN PASSWORD '$MDP_COFFRE_SAUVEGARDE';
CREATE DATABASE coffre OWNER coffre;
REVOKE ALL ON DATABASE coffre FROM PUBLIC;
GRANT CONNECT ON DATABASE coffre TO coffre_contrats, coffre_sinistres, coffre_oubli, coffre_sauvegarde;
\connect coffre
SET ROLE coffre;
CREATE TABLE cles (
    sujet   text        PRIMARY KEY,
    cle     bytea       NOT NULL CHECK (length(cle) = 32),
    cree_le timestamptz NOT NULL DEFAULT now()
);
GRANT SELECT, INSERT ON cles TO coffre_contrats, coffre_sinistres;
GRANT SELECT, DELETE ON cles TO coffre_oubli;
GRANT SELECT ON cles TO coffre_sauvegarde;
SQL
