-- Les entrées du journal d'audit en attente d'être scellées (chapitre
-- VIII.9). Au chapitre VII.4, chaque geste verrouillait la tête de la
-- chaîne jusqu'à la fin de sa transaction : une seule déclaration à la fois
-- dans tout le système, quelques centaines par seconde au plus. Le geste
-- inscrit maintenant son entrée ici, dans sa transaction, sans verrou ; le
-- worker la scelle à la chaîne peu après, par lots, sous le même verrou.
-- Une entrée en attente n'est pas encore protégée par la chaîne : la
-- fenêtre dure le temps d'un lot (250 ms par défaut).
CREATE TABLE audit_attente (
    id        BIGSERIAL PRIMARY KEY,
    le        TIMESTAMPTZ NOT NULL,
    acteur_id TEXT NOT NULL,
    acteur    TEXT NOT NULL,
    roles     TEXT[] NOT NULL,
    geste     TEXT NOT NULL,
    objet     TEXT NOT NULL,
    decision  TEXT NOT NULL,
    motif     TEXT NOT NULL,
    quoi      TEXT NOT NULL,
    version   INTEGER NOT NULL
);
