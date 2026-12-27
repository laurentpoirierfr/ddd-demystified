-- name: DeposerArchive :execrows
INSERT INTO archives (empreinte, genre, objet, contenu, kid, signe_le, signature, archive_le, conserver_jusqua)
VALUES (@empreinte, @genre, @objet, @contenu, @kid, @signe_le, @signature, @archive_le, @conserver_jusqua)
ON CONFLICT (empreinte) DO NOTHING;

-- name: LireArchive :one
SELECT * FROM archives WHERE empreinte = @empreinte;

-- name: ArchivesDeLObjet :many
SELECT * FROM archives WHERE objet = @objet ORDER BY archive_le, empreinte;
