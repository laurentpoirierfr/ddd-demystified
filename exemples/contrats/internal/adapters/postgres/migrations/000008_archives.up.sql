-- L'archive des documents remis (chapitre V.13) : chaque document tel
-- quel, nommé par son empreinte SHA-256, avec le sceau de la compagnie.
-- Rien ne s'y modifie ; rien ne s'en retire avant la fin de sa
-- conservation.
CREATE TABLE archives (
    empreinte        text        PRIMARY KEY CHECK (empreinte ~ '^[0-9a-f]{64}$'),
    genre            text        NOT NULL,
    objet            text        NOT NULL,
    contenu          bytea       NOT NULL,
    kid              text        NOT NULL,
    signe_le         timestamptz NOT NULL,
    signature        bytea       NOT NULL,
    archive_le       timestamptz NOT NULL,
    conserver_jusqua date        NOT NULL
);

CREATE INDEX archives_objet ON archives (objet, archive_le);

CREATE FUNCTION archives_garder() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.conserver_jusqua < current_date THEN
            RETURN OLD;
        END IF;
    END IF;
    RAISE EXCEPTION 'archives : % refusé, un document archivé ne change pas et se garde jusqu''à la fin de sa conservation', TG_OP
        USING ERRCODE = 'restrict_violation';
END $$;

CREATE TRIGGER archives_garder BEFORE UPDATE OR DELETE ON archives
    FOR EACH ROW EXECUTE FUNCTION archives_garder();

CREATE TRIGGER archives_garder_vider BEFORE TRUNCATE ON archives
    FOR EACH STATEMENT EXECUTE FUNCTION archives_garder();
