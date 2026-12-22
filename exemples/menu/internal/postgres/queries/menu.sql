-- name: EntreesDe :many
-- Les entrées d'une application, avec les profils qui voient chacune.
SELECT e.chemin, e.libelle, e.ordre, e.externe,
       array_agg(v.profil ORDER BY v.profil)::text[] AS profils
FROM entrees e
JOIN visibilite v USING (application, chemin)
WHERE e.application = $1
GROUP BY e.chemin, e.libelle, e.ordre, e.externe
ORDER BY e.ordre, e.chemin;

-- name: Historique :many
SELECT seq, le, par, migration, table_, operation, avant, apres
FROM historique
ORDER BY seq;
