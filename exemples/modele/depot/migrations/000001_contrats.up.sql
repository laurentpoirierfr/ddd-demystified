-- Le contrat et ses garanties : un agrégat, deux tables.
CREATE TABLE contrat (
    numero      text PRIMARY KEY,
    assure      text NOT NULL,
    adresse     text NOT NULL,
    valeur_bien bigint NOT NULL CHECK (valeur_bien >= 0), -- en centimes
    debut       date NOT NULL,
    fin         date,
    resilie     boolean NOT NULL DEFAULT false
);

CREATE TABLE garantie (
    numero             text NOT NULL REFERENCES contrat ON DELETE CASCADE,
    rang               integer NOT NULL,
    nature             text NOT NULL,
    franchise_fixe     bigint NOT NULL DEFAULT 0,
    franchise_pourcent integer NOT NULL DEFAULT 0,
    franchise_min      bigint NOT NULL DEFAULT 0,
    franchise_max      bigint NOT NULL DEFAULT 0,
    plafond            bigint NOT NULL,
    PRIMARY KEY (numero, nature)
);
