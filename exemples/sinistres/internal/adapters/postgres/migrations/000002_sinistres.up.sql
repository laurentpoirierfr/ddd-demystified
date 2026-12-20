-- Les sinistres : le dossier et l'état de sa saga, rangés en document JSON
-- comme les couvertures, avec une version pour le verrou optimiste. L'état
-- et le contrat sont aussi en colonnes, pour les retrouver sans lire le
-- document.
CREATE SEQUENCE sinistres_numero;

CREATE TABLE sinistres (
    numero     text        PRIMARY KEY,
    contrat    text        NOT NULL,
    etat       text        NOT NULL,
    document   jsonb       NOT NULL,
    version    integer     NOT NULL CHECK (version > 0),
    modifie_le timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sinistres_contrat ON sinistres (contrat);

-- Les échéances : les rendez-vous de la saga (relancer l'expert à J+10,
-- renvoyer une demande de règlement sans réponse). Une échéance n'est
-- jamais supprimée ni annulée : à son terme, le sinistre dit si elle a
-- encore un sens, et elle est marquée traitée.
CREATE TABLE echeances (
    id         bigserial   PRIMARY KEY,
    sinistre   text        NOT NULL REFERENCES sinistres (numero),
    type       text        NOT NULL,
    due_le     timestamptz NOT NULL,
    ref        text        NOT NULL DEFAULT '',
    traitee_le timestamptz
);
-- L'échéancier ne lit que les échéances en attente, par date.
CREATE INDEX echeances_en_attente ON echeances (due_le) WHERE traitee_le IS NULL;

-- L'outbox : les commandes pour Indemnisation, écrites dans la même
-- transaction que le sinistre, puis relayées vers NATS JetStream par le
-- forwarder de Watermill. La table suit le schéma « file » de watermill-sql
-- (PostgreSQLQueueSchema, topic « outbox ») ; elle est créée ici, par les
-- migrations, et non par Watermill au démarrage.
CREATE TABLE watermill_outbox (
    "offset"     SERIAL PRIMARY KEY,
    "uuid"       VARCHAR(36) NOT NULL,
    "payload"    JSON DEFAULT NULL,
    "metadata"   JSON DEFAULT NULL,
    "acked"      BOOLEAN NOT NULL DEFAULT FALSE,
    "created_at" TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);
