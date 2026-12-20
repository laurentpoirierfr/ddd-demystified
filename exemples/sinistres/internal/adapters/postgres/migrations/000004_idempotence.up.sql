-- Les clés d'idempotence des déclarations : le numéro attribué par le
-- serveur ne peut pas servir de clé (le client ne le connaît pas avant la
-- réponse), le client en fournit donc une (en-tête Idempotency-Key). La clé
-- est écrite dans la transaction qui crée le dossier : une déclaration
-- rejouée retrouve le même dossier, une déclaration concurrente attend la
-- première, puis bute sur la clé primaire.
CREATE TABLE declarations_idempotentes (
    cle       text        PRIMARY KEY,
    empreinte text        NOT NULL, -- la demande, pour refuser une clé réutilisée
    sinistre  text        NOT NULL REFERENCES sinistres (numero),
    retenue_le timestamptz NOT NULL
);
