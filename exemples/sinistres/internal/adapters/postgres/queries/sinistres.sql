-- name: ProchainNumero :one
SELECT nextval('sinistres_numero')::bigint;

-- name: CreerSinistre :execrows
INSERT INTO sinistres (numero, contrat, etat, document, version) VALUES (@numero, @contrat, @etat, @document, 1)
ON CONFLICT (numero) DO NOTHING;

-- name: LireSinistre :one
SELECT numero, document, version FROM sinistres WHERE numero = @numero;

-- name: EnregistrerSinistre :execrows
-- Verrou optimiste : n'écrit que si la version n'a pas bougé depuis la
-- lecture. Zéro ligne : conflit, ou sinistre absent.
UPDATE sinistres
SET etat = @etat, document = @document, version = version + 1, modifie_le = now()
WHERE numero = @numero AND version = @version;

-- name: SinistresDuContrat :many
SELECT numero, document, version FROM sinistres WHERE contrat = @contrat ORDER BY numero;
