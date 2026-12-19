-- Le verrou optimiste : chaque enregistrement du contrat incrémente sa
-- version, et n'aboutit que si la version lue n'a pas changé entre-temps.
ALTER TABLE contrat ADD COLUMN version integer NOT NULL DEFAULT 1;
