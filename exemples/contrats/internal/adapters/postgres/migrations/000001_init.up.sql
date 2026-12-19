-- L'agrégat Contrat : le contrat et ses garanties, deux tables, un agrégat.
-- La version porte le verrou optimiste.
CREATE TABLE contrats (
    numero         text        PRIMARY KEY,
    assure_nom     text        NOT NULL,
    assure_courriel text       NOT NULL,
    bien_adresse   text        NOT NULL,
    bien_valeur    bigint      NOT NULL CHECK (bien_valeur >= 0), -- centimes
    effet          date        NOT NULL,
    fin            date,
    resilie        boolean     NOT NULL DEFAULT false,
    version        integer     NOT NULL CHECK (version > 0),
    souscrit_le    timestamptz NOT NULL,
    modifie_le     timestamptz NOT NULL
);

-- Les contrats d'un assuré : l'espace assuré les liste par courriel.
CREATE INDEX contrats_courriel_idx ON contrats (assure_courriel, numero);

CREATE TABLE garanties (
    numero             text    NOT NULL REFERENCES contrats (numero) ON DELETE CASCADE,
    rang               integer NOT NULL,
    nature             text    NOT NULL,
    franchise_fixe     bigint  NOT NULL DEFAULT 0,
    franchise_pourcent integer NOT NULL DEFAULT 0,
    franchise_min      bigint  NOT NULL DEFAULT 0,
    franchise_max      bigint  NOT NULL DEFAULT 0,
    plafond            bigint  NOT NULL CHECK (plafond >= 0),
    PRIMARY KEY (numero, nature)
);

-- La boîte de réception : un message déjà traité par un consommateur n'est
-- pas traité une seconde fois (idempotence).
CREATE TABLE processed_messages (
    consumer     text        NOT NULL,
    message_id   text        NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, message_id)
);

-- Les courriers envoyés par le worker à l'assuré.
CREATE TABLE courriers (
    id           uuid        PRIMARY KEY,
    numero       text        NOT NULL,
    sorte        text        NOT NULL,
    destinataire text        NOT NULL,
    cree_le      timestamptz NOT NULL
);

CREATE INDEX courriers_numero_idx ON courriers (numero);
