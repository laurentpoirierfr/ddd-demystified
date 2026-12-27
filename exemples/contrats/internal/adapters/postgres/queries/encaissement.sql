-- name: OuvrirEcheancier :exec
INSERT INTO echeanciers (contrat, prime_centimes, fois, debut, rum, iban)
VALUES (@contrat, @prime_centimes, @fois, @debut, @rum, @iban);

-- name: Echeanciers :many
SELECT contrat, prime_centimes, fois, debut, rum, iban FROM echeanciers
WHERE contrat > @apres ORDER BY contrat LIMIT @combien;

-- name: CreerAppel :execrows
INSERT INTO appels (ref, contrat, echeance, montant_centimes, rum, iban, etat, presenter_le)
VALUES (@ref, @contrat, @echeance, @montant_centimes, @rum, @iban, @etat, @presenter_le)
ON CONFLICT (contrat, echeance) DO NOTHING;

-- name: ProchainAPresenter :one
SELECT * FROM appels WHERE etat = 'a_presenter' AND presenter_le <= @jusqua
ORDER BY presenter_le, ref LIMIT 1 FOR UPDATE SKIP LOCKED;

-- name: LireAppel :one
SELECT * FROM appels WHERE ref = @ref;

-- name: EnregistrerAppel :execrows
UPDATE appels SET etat = @etat, presentations = @presentations, presenter_le = @presenter_le,
    motif = @motif, mise_en_demeure = @mise_en_demeure, version = version + 1
WHERE ref = @ref AND version = @version;

-- name: NoterPrelevement :exec
INSERT INTO prelevements (id, appel, montant_centimes, rum, iban, note_le)
VALUES (@id, @appel, @montant_centimes, @rum, @iban, @note_le);

-- name: PrelevementsAEnvoyer :many
SELECT id, appel, montant_centimes, rum, iban, note_le FROM prelevements
WHERE chez_prestataire IS NULL ORDER BY note_le, id;

-- name: PrelevementEnvoye :exec
UPDATE prelevements SET chez_prestataire = @chez_prestataire, envoye_le = now() WHERE id = @id;

-- name: AppelDuPrelevement :one
SELECT a.* FROM appels a JOIN prelevements p ON p.appel = a.ref WHERE p.id = @id;

-- name: NoterLigne :execrows
INSERT INTO lignes_releve (id, prelevement, montant_centimes, paye, motif, issue, le)
VALUES (@id, @prelevement, @montant_centimes, @paye, @motif, @issue, @le)
ON CONFLICT (id) DO NOTHING;

-- name: ImpayesASuspendre :many
SELECT * FROM appels WHERE etat = 'impaye' AND mise_en_demeure <= @jusqua ORDER BY ref;

-- name: SansNouvelles :many
-- Les appels présentés avant le jour donné, dont le relevé n'a encore rien
-- dit : un prélèvement perdu en route, chez le prestataire ou à la banque.
SELECT a.* FROM appels a JOIN prelevements p ON p.id = a.ref || '/P' || a.presentations
WHERE a.etat = 'presente' AND p.note_le < @avant ORDER BY a.ref;
