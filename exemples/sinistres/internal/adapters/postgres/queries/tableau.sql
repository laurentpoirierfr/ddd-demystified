-- name: DossierDuTableau :one
-- La ligne du dossier, verrouillée : deux événements du même dossier ne
-- s'appliquent pas en même temps.
SELECT nature, etat, indemnite_centimes, sequence FROM tableau_dossiers
WHERE numero = @numero
FOR UPDATE;

-- name: EcrireDossierDuTableau :exec
INSERT INTO tableau_dossiers (numero, contrat, nature, etat, declare_le, indemnite_centimes, escalade, derniere_action, sequence)
VALUES (@numero, @contrat, @nature, @etat, @declare_le, @indemnite_centimes, @escalade, @derniere_action, @sequence)
ON CONFLICT (numero) DO UPDATE SET
    etat = excluded.etat, indemnite_centimes = excluded.indemnite_centimes, escalade = excluded.escalade,
    derniere_action = excluded.derniere_action, sequence = excluded.sequence;

-- name: AjouterAuCompteur :exec
INSERT INTO tableau_compteurs (nature, etat, nombre, indemnites_centimes)
VALUES (@nature, @etat, @nombre, @indemnites_centimes)
ON CONFLICT (nature, etat) DO UPDATE SET
    nombre = tableau_compteurs.nombre + excluded.nombre,
    indemnites_centimes = tableau_compteurs.indemnites_centimes + excluded.indemnites_centimes;

-- name: AvancerPosition :exec
UPDATE tableau_position SET a_jour_au = greatest(a_jour_au, @le), evenements = evenements + 1;

-- name: PositionDuTableau :one
SELECT a_jour_au, evenements FROM tableau_position;

-- name: CompteursDuTableau :many
SELECT nature, etat, nombre, indemnites_centimes FROM tableau_compteurs
WHERE nombre <> 0
ORDER BY nature, etat;

-- name: DossiersEscalades :many
-- Les plus anciens d'abord ; le numéro départage les dossiers déclarés au
-- même instant.
SELECT numero, contrat, nature, etat, declare_le, indemnite_centimes, derniere_action FROM tableau_dossiers
WHERE escalade AND etat IN ('en_expertise', 'reglement_demande', 'coordonnees_a_rectifier')
ORDER BY declare_le, numero
LIMIT @nombre;

-- name: ViderTableau :exec
-- Avant une reconstruction : la projection repart de zéro.
TRUNCATE tableau_dossiers, tableau_compteurs;

-- name: RemettrePosition :exec
UPDATE tableau_position SET a_jour_au = NULL, evenements = 0;

-- name: NoterExpertise :exec
INSERT INTO delais_expertise (numero, declare_le, expertise_le) VALUES (@numero, @declare_le, @expertise_le)
ON CONFLICT (numero) DO NOTHING;

-- name: DelaisExpertiseParMois :many
SELECT date_trunc('month', declare_le)::date AS mois, count(*) AS dossiers,
       round(avg(extract(epoch FROM expertise_le - declare_le) / 86400), 1)::float8 AS jours
FROM delais_expertise
GROUP BY 1
ORDER BY 1;
