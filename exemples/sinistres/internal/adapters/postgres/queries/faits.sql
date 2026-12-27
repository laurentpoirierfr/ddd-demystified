-- name: AjouterFait :execrows
-- Zéro ligne : le rang est déjà pris, un autre a écrit le dossier depuis
-- la lecture.
INSERT INTO faits_sinistres (numero, sequence, type, forme, le, donnees)
VALUES (@numero, @sequence, @type, @forme, @le, @donnees)
ON CONFLICT (numero, sequence) DO NOTHING;

-- name: FaitsDuDossier :many
SELECT sequence, type, forme, le, donnees FROM faits_sinistres
WHERE numero = @numero AND sequence > @apres ORDER BY sequence;

-- name: TousLesFaits :many
-- Les faits de tous les dossiers, dans l'ordre d'écriture, par lots : de
-- quoi rejouer une projection.
SELECT position, numero, sequence, type, forme, le, donnees FROM faits_sinistres
WHERE position > @apres::bigint ORDER BY position LIMIT @combien;

-- name: ProjeterSinistre :exec
INSERT INTO sinistres (numero, contrat, etat, document, version)
VALUES (@numero, @contrat, @etat, @document, @version)
ON CONFLICT (numero) DO UPDATE
SET etat = EXCLUDED.etat, document = EXCLUDED.document, version = EXCLUDED.version, modifie_le = now();

-- name: NumerosDuContrat :many
SELECT numero FROM sinistres WHERE contrat = @contrat ORDER BY numero;

-- name: LireInstantane :one
SELECT sequence, forme, document FROM instantanes_sinistres WHERE numero = @numero;

-- name: EcrireInstantane :exec
INSERT INTO instantanes_sinistres (numero, sequence, forme, document)
VALUES (@numero, @sequence, @forme, @document)
ON CONFLICT (numero) DO UPDATE
SET sequence = EXCLUDED.sequence, forme = EXCLUDED.forme, document = EXCLUDED.document;
