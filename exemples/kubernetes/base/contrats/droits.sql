-- Après les migrations de Contrats : le journal d'audit ne se lit et ne
-- s'écrit qu'en ajoutant (chapitre VII.4) ; la table des migrations n'est
-- qu'au propriétaire.
REVOKE UPDATE, DELETE, TRUNCATE ON audit FROM contrats_service;
REVOKE INSERT, UPDATE, DELETE, TRUNCATE ON schema_migrations FROM contrats_service;
-- L'archive des documents remis (chapitre V.13) : ajouter et lire,
-- rien d'autre. La purge, au terme de la conservation, est l'affaire du
-- propriétaire. La garde laisse passer une image d'avant l'archive.
DO $$
BEGIN
    IF to_regclass('archives') IS NOT NULL THEN
        REVOKE UPDATE, DELETE, TRUNCATE ON archives FROM contrats_service;
    END IF;
END $$;
