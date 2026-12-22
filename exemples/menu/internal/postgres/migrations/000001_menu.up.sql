-- Le menu des applications (chapitre VII.7) : les entrées, et les profils
-- qui voient chacune. Changer le menu, c'est écrire une migration : elle se
-- relit comme du code, et la table historique garde chaque changement.

CREATE TABLE entrees (
    application text    NOT NULL,
    chemin      text    NOT NULL,
    libelle     text    NOT NULL CHECK (libelle <> ''),
    ordre       integer NOT NULL,
    externe     boolean NOT NULL DEFAULT false,
    PRIMARY KEY (application, chemin),
    -- Un chemin de l'application commence par /, une adresse externe par https://.
    CHECK ((NOT externe AND chemin LIKE '/%') OR (externe AND chemin LIKE 'https://%'))
);

CREATE TABLE visibilite (
    application text NOT NULL,
    chemin      text NOT NULL,
    profil      text NOT NULL CHECK (profil IN
        ('anonyme', 'authentifie', 'assure', 'gestionnaire', 'gestionnaire-senior', 'expert')),
    PRIMARY KEY (application, chemin, profil),
    FOREIGN KEY (application, chemin) REFERENCES entrees ON DELETE CASCADE ON UPDATE CASCADE
);

-- L'historique : chaque ajout, changement ou retrait d'une entrée ou d'une
-- visibilité, avec la migration qui l'a fait (vide : hors migration) et le
-- compte PostgreSQL. Il ne se réécrit pas (chapitre VII.4).
CREATE TABLE historique (
    seq       bigserial   PRIMARY KEY,
    le        timestamptz NOT NULL DEFAULT now(),
    par       text        NOT NULL DEFAULT current_user,
    migration bigint,
    table_    text        NOT NULL,
    operation text        NOT NULL,
    avant     jsonb,
    apres     jsonb
);

CREATE FUNCTION menu_journaliser() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    v bigint;
BEGIN
    -- golang-migrate inscrit la version qu'il applique, marquée « dirty »
    -- jusqu'à la fin : c'est elle qui fait le changement. Hors migration
    -- (une correction à la main), rien : la colonne reste vide.
    SELECT version INTO v FROM schema_migrations WHERE dirty;
    INSERT INTO historique (migration, table_, operation, avant, apres)
    VALUES (v, TG_TABLE_NAME, TG_OP,
            CASE WHEN TG_OP <> 'INSERT' THEN to_jsonb(OLD) END,
            CASE WHEN TG_OP <> 'DELETE' THEN to_jsonb(NEW) END);
    RETURN NULL;
END $$;

CREATE TRIGGER entrees_historique AFTER INSERT OR UPDATE OR DELETE ON entrees
    FOR EACH ROW EXECUTE FUNCTION menu_journaliser();
CREATE TRIGGER visibilite_historique AFTER INSERT OR UPDATE OR DELETE ON visibilite
    FOR EACH ROW EXECUTE FUNCTION menu_journaliser();

CREATE FUNCTION menu_historique_immuable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'l''historique du menu ne se réécrit pas (% refusé)', TG_OP;
END $$;

CREATE TRIGGER historique_immuable BEFORE UPDATE OR DELETE ON historique
    FOR EACH ROW EXECUTE FUNCTION menu_historique_immuable();
CREATE TRIGGER historique_sans_truncate BEFORE TRUNCATE ON historique
    FOR EACH STATEMENT EXECUTE FUNCTION menu_historique_immuable();
