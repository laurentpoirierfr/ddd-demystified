-- name: CreerCouverture :execrows
INSERT INTO couvertures (contrat, document, version) VALUES (@contrat, @document, 1)
ON CONFLICT (contrat) DO NOTHING;

-- name: LireCouverture :one
SELECT contrat, document, version FROM couvertures WHERE contrat = @contrat;

-- name: EnregistrerCouverture :execrows
-- Verrou optimiste : n'écrit que si la version n'a pas bougé depuis la
-- lecture. Zéro ligne : conflit, ou couverture absente.
UPDATE couvertures
SET document = @document, version = version + 1, modifie_le = now()
WHERE contrat = @contrat AND version = @version;
