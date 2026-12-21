-- Ce que ferait un administrateur de la base qui veut effacer une décision
-- (chapitre VII.4.3) : désarmer le déclencheur, réécrire l'entrée, puis
-- recalculer toute la chaîne après elle, et la tête, pour qu'elle reste
-- cohérente. L'entrée réécrite est :seq (et reecrire.seq, pour le bloc DO).
BEGIN;
ALTER TABLE audit DISABLE TRIGGER audit_immuable;
UPDATE audit SET acteur = 'lefebvre', acteur_id = (SELECT acteur_id FROM audit WHERE acteur = 'lefebvre' ORDER BY seq LIMIT 1),
    roles = '{gestionnaire}'
WHERE seq = :seq;
DO $$
DECLARE
    r    record;
    prec bytea;
    e    bytea;
BEGIN
    SELECT precedente INTO prec FROM audit WHERE seq = current_setting('reecrire.seq')::bigint;
    FOR r IN SELECT * FROM audit WHERE seq >= current_setting('reecrire.seq')::bigint ORDER BY seq LOOP
        -- La forme canonique de internal/app/audit, champ par champ.
        e := sha256(prec || convert_to(concat_ws(chr(31), r.seq::text,
                 to_char(r.le AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'), r.acteur_id, r.acteur,
                 array_to_string(r.roles, ','), r.geste, r.objet, r.decision, r.motif, r.quoi, r.version::text), 'UTF8'));
        UPDATE audit SET precedente = prec, empreinte = e WHERE seq = r.seq;
        prec := e;
    END LOOP;
    UPDATE audit_tete SET empreinte = prec;
END $$;
ALTER TABLE audit ENABLE TRIGGER audit_immuable;
COMMIT;
