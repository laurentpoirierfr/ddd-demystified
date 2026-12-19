-- name: MarkProcessed :execrows
-- Zéro ligne insérée : le message avait déjà été traité.
INSERT INTO processed_messages (consumer, message_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;
