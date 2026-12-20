-- Le journal des sinistres et le tableau de bord (chapitre V.6).

-- L'outbox du journal : les événements des sinistres, écrits dans la même
-- transaction que le dossier, puis relayés vers le topic Redpanda
-- « sinistres » (schéma « file » de watermill-sql, topic « journal »).
CREATE TABLE watermill_journal (
    "offset"     SERIAL PRIMARY KEY,
    "uuid"       VARCHAR(36) NOT NULL,
    "payload"    JSON DEFAULT NULL,
    "metadata"   JSON DEFAULT NULL,
    "acked"      BOOLEAN NOT NULL DEFAULT FALSE,
    "created_at" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Le modèle de lecture du tableau de bord. Il n'est écrit que par la
-- projection, à partir du journal ; on peut le vider et le reconstruire.
-- Une ligne par dossier, en colonnes typées, avec le rang du dernier
-- événement appliqué.
CREATE TABLE tableau_dossiers (
    numero             text        PRIMARY KEY,
    contrat            text        NOT NULL,
    nature             text        NOT NULL,
    etat               text        NOT NULL,
    declare_le         timestamptz NOT NULL,
    indemnite_centimes bigint      NOT NULL,
    escalade           boolean     NOT NULL,
    derniere_action    timestamptz NOT NULL,
    sequence           integer     NOT NULL
);
-- Les dossiers confiés à un gestionnaire senior et toujours ouverts : peu
-- nombreux, lus du plus ancien au plus récent.
CREATE INDEX tableau_escalades ON tableau_dossiers (declare_le, numero)
    WHERE escalade AND etat IN ('en_expertise', 'reglement_demande', 'coordonnees_a_rectifier');

-- Les compteurs, tenus à jour à chaque événement : lire le tableau ne
-- compte rien, il lit quelques dizaines de lignes.
CREATE TABLE tableau_compteurs (
    nature              text   NOT NULL,
    etat                text   NOT NULL,
    nombre              bigint NOT NULL,
    indemnites_centimes bigint NOT NULL,
    PRIMARY KEY (nature, etat)
);

-- Jusqu'où la projection a lu : la date du dernier événement appliqué.
CREATE TABLE tableau_position (
    id          boolean     PRIMARY KEY DEFAULT true CHECK (id),
    a_jour_au   timestamptz,
    evenements  bigint      NOT NULL DEFAULT 0
);
INSERT INTO tableau_position DEFAULT VALUES;

-- Une seconde projection, ajoutée plus tard (V.6.3) : le délai entre la
-- déclaration et le rapport de l'expert. Elle se construit en relisant le
-- journal depuis le début.
CREATE TABLE delais_expertise (
    numero       text        PRIMARY KEY,
    declare_le   timestamptz NOT NULL,
    expertise_le timestamptz NOT NULL
);
