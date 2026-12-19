-- name: MarkProcessed :execrows
-- Zéro ligne insérée : le message avait déjà été traité.
INSERT INTO processed_messages (consumer, message_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: CreerCourrier :exec
INSERT INTO courriers (id, numero, sorte, destinataire, cree_le)
VALUES ($1, $2, $3, $4, $5);

-- name: ListerCourriersParContrat :many
SELECT * FROM courriers WHERE numero = $1 ORDER BY cree_le, id;
