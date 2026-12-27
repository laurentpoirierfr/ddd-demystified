-- Le dépôt d'événements des sinistres (chapitre V.11) : les faits de chaque
-- dossier, dans l'ordre où ils ont eu lieu. Le dossier se lit en les
-- rejouant ; la table sinistres en devient une projection, écrite dans la
-- même transaction.
CREATE TABLE faits_sinistres (
    numero   text        NOT NULL,
    -- Le rang du fait dans la vie du dossier : 1 pour la déclaration. La clé
    -- primaire est le verrou optimiste : deux écritures qui ont lu le même
    -- dossier veulent le même rang, la seconde ne passe pas.
    sequence integer     NOT NULL CHECK (sequence > 0),
    type     text        NOT NULL,
    -- La forme du document : elle change quand le fait gagne ou perd un
    -- champ. Les anciennes formes restent en base, et se lisent
    -- (« upcasting »).
    forme    integer     NOT NULL CHECK (forme > 0),
    le       timestamptz NOT NULL,
    donnees  jsonb       NOT NULL,
    -- L'ordre d'écriture, tous dossiers confondus, pour rejouer une
    -- projection.
    position bigint      NOT NULL GENERATED ALWAYS AS IDENTITY UNIQUE,
    PRIMARY KEY (numero, sequence)
);

-- Un fait a eu lieu : il ne se corrige pas, il se compense par un autre.
-- Ni UPDATE, ni DELETE, ni TRUNCATE, comme le journal d'audit.
CREATE FUNCTION faits_immuables() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'TRUNCATE' THEN
        RAISE EXCEPTION 'faits_sinistres : les faits ne se vident pas'
            USING ERRCODE = 'restrict_violation';
    END IF;
    RAISE EXCEPTION 'faits_sinistres : un fait ne se modifie ni ne se supprime (%, rang %)', OLD.numero, OLD.sequence
        USING ERRCODE = 'restrict_violation';
END;
$$;
CREATE TRIGGER faits_immuables BEFORE UPDATE OR DELETE ON faits_sinistres
    FOR EACH ROW EXECUTE FUNCTION faits_immuables();
CREATE TRIGGER faits_immuables_vider BEFORE TRUNCATE ON faits_sinistres
    FOR EACH STATEMENT EXECUTE FUNCTION faits_immuables();

-- Les instantanés : le dossier tel qu'il était à un rang, pour ne rejouer
-- que les faits suivants. Un cache : les effacer ne perd rien.
CREATE TABLE instantanes_sinistres (
    numero   text    PRIMARY KEY,
    sequence integer NOT NULL,
    forme    integer NOT NULL,
    document jsonb   NOT NULL
);
