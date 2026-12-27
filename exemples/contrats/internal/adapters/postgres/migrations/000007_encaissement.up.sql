-- L'encaissement des cotisations (chapitre V.12) : l'échéancier de chaque
-- contrat, les appels de ses échéances, les prélèvements présentés au
-- prestataire de paiement, et les lignes de ses relevés déjà appliquées.
CREATE TABLE echeanciers (
    contrat         text        PRIMARY KEY,
    prime_centimes  bigint      NOT NULL CHECK (prime_centimes > 0),
    fois            integer     NOT NULL CHECK (fois IN (1, 4, 12)),
    debut           date        NOT NULL,
    rum             text        NOT NULL,
    iban            text        NOT NULL
);

-- Un appel par échéance : la clé (contrat, echeance) rend l'émission
-- rejouable, un appel déjà créé ne l'est pas deux fois.
CREATE TABLE appels (
    ref              text        PRIMARY KEY,
    contrat          text        NOT NULL REFERENCES echeanciers (contrat),
    echeance         date        NOT NULL,
    montant_centimes bigint      NOT NULL,
    rum              text        NOT NULL,
    iban             text        NOT NULL,
    etat             text        NOT NULL,
    presentations    integer     NOT NULL DEFAULT 0,
    presenter_le     date        NOT NULL,
    motif            text        NOT NULL DEFAULT '',
    mise_en_demeure  date,
    version          integer     NOT NULL DEFAULT 1,
    UNIQUE (contrat, echeance)
);
-- Le traitement du jour ne lit que les appels à présenter, par date.
CREATE INDEX appels_a_presenter ON appels (presenter_le) WHERE etat = 'a_presenter';
CREATE INDEX appels_impayes ON appels (mise_en_demeure) WHERE etat = 'impaye';

-- Les prélèvements : notés avant de partir chez le prestataire, puis
-- marqués de sa référence quand il les a acceptés. Un prélèvement sans
-- référence est à renvoyer, avec le même identifiant.
CREATE TABLE prelevements (
    id               text        PRIMARY KEY,
    appel            text        NOT NULL REFERENCES appels (ref),
    montant_centimes bigint      NOT NULL,
    rum              text        NOT NULL,
    iban             text        NOT NULL,
    note_le          timestamptz NOT NULL,
    chez_prestataire text,
    envoye_le        timestamptz
);
CREATE INDEX prelevements_a_envoyer ON prelevements (note_le) WHERE chez_prestataire IS NULL;

-- Les lignes de relevé déjà vues, et ce qu'on en a fait : un relevé reçu
-- deux fois ne s'applique qu'une fois, et les lignes à examiner restent.
CREATE TABLE lignes_releve (
    id               text        PRIMARY KEY,
    prelevement      text        NOT NULL,
    montant_centimes bigint      NOT NULL,
    paye             boolean     NOT NULL,
    motif            text        NOT NULL DEFAULT '',
    issue            text        NOT NULL,
    le               timestamptz NOT NULL
);
