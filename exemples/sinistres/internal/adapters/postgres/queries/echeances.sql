-- name: PlanifierEcheance :exec
INSERT INTO echeances (sinistre, type, due_le, ref) VALUES (@sinistre, @type, @due_le, @ref);

-- name: ProchaineEcheanceDue :one
-- La plus ancienne échéance arrivée à terme, verrouillée jusqu'à la fin de
-- la transaction. SKIP LOCKED passe celles qu'une autre transaction a déjà
-- réservées : deux workers ne traitent jamais la même.
SELECT id, sinistre, type, due_le, ref FROM echeances
WHERE traitee_le IS NULL AND due_le <= @maintenant
ORDER BY due_le, id
LIMIT 1
FOR UPDATE SKIP LOCKED;

-- name: EcheanceTraitee :exec
UPDATE echeances SET traitee_le = @le WHERE id = @id;
