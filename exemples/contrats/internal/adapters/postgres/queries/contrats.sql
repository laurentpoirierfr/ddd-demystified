-- name: CreerContrat :execrows
INSERT INTO contrats (numero, assure_nom, assure_courriel, bien_adresse, bien_valeur,
                      effet, fin, resilie, version, souscrit_le, modifie_le)
VALUES (@numero, @assure_nom, @assure_courriel, @bien_adresse, @bien_valeur,
        @effet, @fin, @resilie, 1, @souscrit_le, @modifie_le)
ON CONFLICT (numero) DO NOTHING;

-- name: LireContrat :one
SELECT * FROM contrats WHERE numero = @numero;

-- name: ListerContrats :many
-- Par numéro croissant ; courriel et apres sont facultatifs.
SELECT * FROM contrats
WHERE (sqlc.narg(courriel)::text IS NULL OR assure_courriel = sqlc.narg(courriel))
  AND (sqlc.narg(apres)::text IS NULL OR numero > sqlc.narg(apres))
ORDER BY numero
LIMIT sqlc.arg(limite);

-- name: SupprimerGaranties :exec
DELETE FROM garanties WHERE numero = @numero;

-- name: AjouterGaranties :copyfrom
INSERT INTO garanties (numero, rang, nature, franchise_fixe, franchise_pourcent,
                       franchise_min, franchise_max, plafond, vetuste_pourcent)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: EnregistrerContrat :execrows
-- Verrou optimiste : n'écrit que si la version n'a pas bougé depuis la
-- lecture, et l'incrémente. Zéro ligne : conflit, ou contrat absent.
UPDATE contrats
SET assure_nom = @assure_nom, assure_courriel = @assure_courriel,
    bien_adresse = @bien_adresse, bien_valeur = @bien_valeur,
    fin = @fin, resilie = @resilie, modifie_le = @modifie_le,
    version = version + 1
WHERE numero = @numero AND version = @version;

-- name: EffacerDonneesPersonnelles :execrows
-- L'effacement des données personnelles de l'assuré (chapitre VII.5) : la
-- base de Contrats se réécrit, ses copies scellées s'effacent par la clé.
UPDATE contrats SET assure_nom = '', assure_courriel = '', bien_adresse = ''
WHERE numero = $1;

-- name: ListerVersions :many
-- L'historique de plusieurs contrats en une requête, remplacées comprises.
SELECT * FROM versions_garanties
WHERE numero = ANY (sqlc.arg(numeros)::text[])
ORDER BY numero, saisie_le, du;

-- name: RemplacerVersion :exec
-- Une version n'est jamais effacée ni modifiée : on note seulement l'instant
-- où elle cesse d'être tenue pour vraie.
UPDATE versions_garanties SET remplacee_le = @remplacee_le
WHERE id = @id AND remplacee_le IS NULL;

-- name: AjouterVersion :exec
INSERT INTO versions_garanties (numero, du, au, garanties, suspendu, saisie_le)
VALUES (@numero, @du, @au, @garanties, @suspendu, @saisie_le);
