-- name: TeteAudit :one
-- Verrouille la tête : les inscriptions concurrentes s'enchaînent.
SELECT seq, empreinte FROM audit_tete FOR UPDATE;

-- name: AvancerTeteAudit :exec
UPDATE audit_tete SET seq = $1, empreinte = $2;

-- name: InscrireAudit :exec
INSERT INTO audit (seq, le, acteur_id, acteur, roles, geste, objet, decision, motif, quoi, version, precedente, empreinte)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: LireAudit :many
-- Tout le journal, dans l'ordre : pour le vérifier, ou le lire.
SELECT * FROM audit ORDER BY seq;

-- name: MettreEnAttenteAudit :exec
-- L'entrée du geste, dans sa transaction ; scellée plus tard, par lots.
INSERT INTO audit_attente (le, acteur_id, acteur, roles, geste, objet, decision, motif, quoi, version)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: AuditEnAttente :many
-- Les entrées à sceller, dans l'ordre d'arrivée.
SELECT * FROM audit_attente ORDER BY id LIMIT $1;

-- name: RetirerAttenteAudit :exec
DELETE FROM audit_attente WHERE id = ANY(@ids::bigint[]);
