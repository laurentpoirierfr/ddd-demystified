-- Après les migrations de Sinistres : le journal d'audit ne se lit et ne
-- s'écrit qu'en ajoutant (chapitre VII.4) ; la table des migrations n'est
-- qu'au propriétaire.
REVOKE UPDATE, DELETE, TRUNCATE ON audit FROM sinistres_service;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON schema_migrations FROM sinistres_service;
