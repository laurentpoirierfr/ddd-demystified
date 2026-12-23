-- La vétusté d'une garantie, en pour cent (chapitre VIII.7).
--
-- Une migration qui s'applique pendant que l'ancienne version tourne : le
-- pod de la nouvelle version la passe avant de démarrer, les pods de
-- l'ancienne servent encore. Elle ne fait donc qu'ajouter : une colonne
-- avec une valeur par défaut, que l'ancien code ignore en lecture (sqlc a
-- écrit ses colonnes en toutes lettres) et laisse à zéro en écriture.
-- Depuis PostgreSQL 11, une valeur par défaut constante ne réécrit pas la
-- table : l'ajout est immédiat, même sur une grosse table.
ALTER TABLE garanties
    ADD COLUMN vetuste_pourcent integer NOT NULL DEFAULT 0
        CHECK (vetuste_pourcent BETWEEN 0 AND 80);
