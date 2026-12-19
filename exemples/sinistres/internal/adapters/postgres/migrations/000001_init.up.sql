-- Les couvertures : la vue que Sinistres garde des contrats. C'est un
-- modèle de lecture, tenu à jour par les événements de Contrats ; il est
-- rangé en document JSON, lu et écrit d'un bloc. La version porte le verrou
-- optimiste.
CREATE TABLE couvertures (
    contrat    text        PRIMARY KEY,
    document   jsonb       NOT NULL,
    version    integer     NOT NULL CHECK (version > 0),
    modifie_le timestamptz NOT NULL DEFAULT now()
);

-- La boîte de réception : un message déjà traité par un consommateur n'est
-- pas traité une seconde fois (idempotence).
CREATE TABLE processed_messages (
    consumer     text        NOT NULL,
    message_id   text        NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer, message_id)
);
