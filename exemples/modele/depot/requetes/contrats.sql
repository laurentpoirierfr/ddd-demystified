-- name: CreerContrat :exec
INSERT INTO contrat (numero, assure, adresse, valeur_bien, debut, fin, resilie)
VALUES (@numero, @assure, @adresse, @valeur_bien, @debut, @fin, @resilie);

-- name: LireContrat :one
SELECT numero, assure, adresse, valeur_bien, debut, fin, resilie, version
FROM contrat
WHERE numero = @numero;

-- name: LireGaranties :many
SELECT nature, franchise_fixe, franchise_pourcent, franchise_min, franchise_max, plafond
FROM garantie
WHERE numero = @numero
ORDER BY rang;

-- name: SupprimerGaranties :exec
DELETE FROM garantie WHERE numero = @numero;

-- name: AjouterGarantie :exec
INSERT INTO garantie (numero, rang, nature, franchise_fixe, franchise_pourcent,
                      franchise_min, franchise_max, plafond)
VALUES (@numero, @rang, @nature, @franchise_fixe, @franchise_pourcent,
        @franchise_min, @franchise_max, @plafond);

-- name: EcraserContrat :exec
-- Sans verrou : le dernier qui écrit gagne.
UPDATE contrat
SET assure = @assure, adresse = @adresse, valeur_bien = @valeur_bien,
    fin = @fin, resilie = @resilie
WHERE numero = @numero;

-- name: EnregistrerContrat :execrows
-- Verrou optimiste : n'écrit que si la version n'a pas bougé depuis la
-- lecture, et l'incrémente. Zéro ligne modifiée veut dire « conflit ».
UPDATE contrat
SET assure = @assure, adresse = @adresse, valeur_bien = @valeur_bien,
    fin = @fin, resilie = @resilie, version = version + 1
WHERE numero = @numero AND version = @version;

-- name: ChangerBien :exec
-- Mise à jour partielle, sans passer par l'agrégat.
UPDATE contrat SET adresse = @adresse, valeur_bien = @valeur_bien
WHERE numero = @numero;

-- name: ModifierPlafond :exec
-- Mise à jour partielle, sans passer par l'agrégat.
UPDATE garantie SET plafond = @plafond
WHERE numero = @numero AND nature = @nature;
