-- L'historique bitemporel des garanties (chapitre V.8) : une ligne par
-- version, jamais effacée. du et au bornent la période d'effet (au exclu,
-- nul : sans fin) ; saisie_le et remplacee_le, la période pendant laquelle
-- on l'a tenue pour vraie (remplacee_le exclu, nul : on la tient toujours
-- pour vraie). Les garanties de la version sont un document : on les lit et
-- on les écrit toujours ensemble.
--
-- btree_gist permet d'employer = sur du texte dans une contrainte
-- d'exclusion ; c'est une extension de confiance, qu'installe le
-- propriétaire de la base sans être superutilisateur.
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE versions_garanties (
    id           bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    numero       text        NOT NULL REFERENCES contrats (numero) ON DELETE CASCADE,
    du           date        NOT NULL,
    au           date        CHECK (au > du),
    garanties    jsonb       NOT NULL,
    suspendu     boolean     NOT NULL DEFAULT false,
    saisie_le    timestamptz NOT NULL,
    remplacee_le timestamptz CHECK (remplacee_le >= saisie_le),
    -- L'invariant bitemporel, gardé par la base : pour un contrat, deux
    -- versions tenues pour vraies au même instant ne s'appliquent jamais au
    -- même jour. Une borne nulle est l'infini.
    CONSTRAINT une_version_par_jour_et_par_instant EXCLUDE USING gist (
        numero WITH =,
        daterange(du, au) WITH &&,
        tstzrange(saisie_le, remplacee_le) WITH &&
    )
);

-- Les contrats déjà souscrits : une version, leurs garanties d'aujourd'hui
-- depuis la date d'effet, saisie le jour de la souscription.
INSERT INTO versions_garanties (numero, du, garanties, saisie_le)
SELECT c.numero, c.effet,
       COALESCE(jsonb_agg(jsonb_build_object(
           'nature', g.nature, 'plafond', g.plafond,
           'franchise_fixe', g.franchise_fixe, 'franchise_pourcent', g.franchise_pourcent,
           'franchise_min', g.franchise_min, 'franchise_max', g.franchise_max,
           'vetuste_pourcent', g.vetuste_pourcent) ORDER BY g.rang)
           FILTER (WHERE g.nature IS NOT NULL), '[]'),
       c.souscrit_le
FROM contrats c LEFT JOIN garanties g USING (numero)
GROUP BY c.numero, c.effet, c.souscrit_le;
