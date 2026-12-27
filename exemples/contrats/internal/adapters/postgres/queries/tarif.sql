-- name: ListerGrilles :many
SELECT * FROM grilles WHERE nom = @nom ORDER BY depuis, version;

-- name: LireGrille :one
SELECT * FROM grilles WHERE id = @id;

-- name: PublierGrille :one
INSERT INTO grilles (nom, version, depuis, publiee_le, motif, parametres)
VALUES (@nom, @version, @depuis, @publiee_le, @motif, @parametres)
RETURNING id;

-- name: CreerDevis :exec
INSERT INTO devis (id, risque, effet, grille_id, prime, lignes, calcule_le, expire_le)
VALUES (@id, @risque, @effet, @grille_id, @prime, @lignes, @calcule_le, @expire_le);

-- name: LireDevis :one
SELECT * FROM devis WHERE id = @id;
