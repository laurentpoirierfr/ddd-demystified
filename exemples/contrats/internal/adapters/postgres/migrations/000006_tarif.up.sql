-- La tarification (chapitre V.9) : les grilles de tarif, versionnées et
-- datées, et les devis, qui gardent la version qui les a calculés.
--
-- Une grille s'applique aux contrats qui prennent effet à partir de depuis ;
-- publiee_le dit quand elle est entrée en vigueur dans le système. Une
-- erreur se corrige par une nouvelle version, au même depuis : la grille
-- publiée, elle, ne bouge plus, et les devis qui la citent se refont à
-- l'identique.
CREATE TABLE grilles (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    nom        text        NOT NULL,
    version    integer     NOT NULL CHECK (version > 0),
    depuis     date        NOT NULL,
    publiee_le timestamptz NOT NULL,
    motif      text        NOT NULL,
    parametres jsonb       NOT NULL,
    UNIQUE (nom, depuis, version)
);

-- Une grille publiée ne se modifie ni ne s'efface : la base le refuse,
-- quel que soit l'auteur de la requête.
CREATE FUNCTION grille_immuable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'grille % publiée : elle ne se modifie pas, publiez une nouvelle version', OLD.id
        USING ERRCODE = 'restrict_violation';
END;
$$;

CREATE TRIGGER grilles_immuables BEFORE UPDATE OR DELETE ON grilles
    FOR EACH ROW EXECUTE FUNCTION grille_immuable();

-- Les devis : le risque déclaré (sans rien qui désigne une personne), la
-- grille qui l'a calculé, la prime et son calcul ligne à ligne.
CREATE TABLE devis (
    id         uuid        PRIMARY KEY,
    risque     jsonb       NOT NULL,
    effet      date        NOT NULL,
    grille_id  bigint      NOT NULL REFERENCES grilles (id),
    prime      bigint      NOT NULL CHECK (prime >= 0), -- centimes
    lignes     jsonb       NOT NULL,
    calcule_le timestamptz NOT NULL,
    expire_le  timestamptz NOT NULL
);
