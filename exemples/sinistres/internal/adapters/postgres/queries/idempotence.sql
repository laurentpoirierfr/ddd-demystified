-- name: RetenirCle :execrows
-- Zéro ligne insérée : la clé est déjà retenue, par une transaction validée.
INSERT INTO declarations_idempotentes (cle, empreinte, sinistre, retenue_le) VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING;

-- name: RetrouverCle :one
SELECT empreinte, sinistre FROM declarations_idempotentes WHERE cle = $1;
