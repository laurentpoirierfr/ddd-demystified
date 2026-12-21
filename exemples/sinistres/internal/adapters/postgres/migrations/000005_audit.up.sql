-- Le journal d'audit (chapitre VII.4) : qui a décidé quoi, quand, sur quoi.
-- Une ligne par geste, permis ou refusé, chaînée à la précédente par son
-- empreinte SHA-256 (voir internal/audit).
CREATE TABLE audit (
    seq        BIGINT PRIMARY KEY,
    le         TIMESTAMPTZ NOT NULL,
    acteur_id  TEXT NOT NULL,
    acteur     TEXT NOT NULL,
    roles      TEXT[] NOT NULL,
    geste      TEXT NOT NULL,
    objet      TEXT NOT NULL,
    decision   TEXT NOT NULL,
    motif      TEXT NOT NULL,
    quoi       TEXT NOT NULL,
    version    INTEGER NOT NULL,
    precedente BYTEA NOT NULL,
    empreinte  BYTEA NOT NULL
);
CREATE INDEX audit_objet ON audit (objet, seq);

-- La tête du journal : une seule ligne, verrouillée par chaque écriture.
-- Deux transactions qui inscrivent en même temps passent l'une après
-- l'autre, et la seconde enchaîne sur l'entrée de la première.
CREATE TABLE audit_tete (
    seule     BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (seule),
    seq       BIGINT NOT NULL,
    empreinte BYTEA NOT NULL
);
INSERT INTO audit_tete (seq, empreinte) VALUES (0, decode(repeat('00', 32), 'hex'));

-- Le journal ne se réécrit pas : ni UPDATE, ni DELETE, ni TRUNCATE.
CREATE FUNCTION audit_immuable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'le journal d''audit ne se réécrit pas (% refusé)', TG_OP;
END $$;
CREATE TRIGGER audit_immuable BEFORE UPDATE OR DELETE ON audit
    FOR EACH ROW EXECUTE FUNCTION audit_immuable();
CREATE TRIGGER audit_immuable_vider BEFORE TRUNCATE ON audit
    FOR EACH STATEMENT EXECUTE FUNCTION audit_immuable();
