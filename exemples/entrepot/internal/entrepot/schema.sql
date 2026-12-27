-- L'entrepôt des actuaires (chapitre V.14) : ce que les événements de
-- Contrats et de Sinistres disent de la sinistralité, sans donnée
-- personnelle. Ni nom, ni courriel, ni adresse, ni IBAN, ni numéro de
-- contrat ou de dossier : des pseudonymes, que seul le coffre sait dériver.

-- Les messages déjà lus : chacun ne compte qu'une fois (livraison au moins
-- une fois, chapitre V.4).
CREATE TABLE IF NOT EXISTS lus (
    id text PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS contrats (
    contrat_p       text   PRIMARY KEY,
    effet           date   NOT NULL,
    fin             date,
    tranche         text   NOT NULL  -- la valeur du bien, par tranche : jamais exacte
);

-- Une ligne par garantie et par période où elle couvrait.
CREATE TABLE IF NOT EXISTS garanties (
    contrat_p        text   NOT NULL REFERENCES contrats,
    nature           text   NOT NULL,
    du               date   NOT NULL,
    au               date,
    plafond_centimes bigint NOT NULL,
    PRIMARY KEY (contrat_p, nature, du)
);

-- Le dernier état connu de chaque dossier.
CREATE TABLE IF NOT EXISTS sinistres (
    sinistre_p         text    PRIMARY KEY,
    contrat_p          text    NOT NULL,
    nature             text    NOT NULL,
    survenu            date    NOT NULL,
    etat               text    NOT NULL,
    indemnite_centimes bigint  NOT NULL,
    sequence           integer NOT NULL
);
