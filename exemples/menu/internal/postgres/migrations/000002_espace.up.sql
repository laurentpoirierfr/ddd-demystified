-- Le menu de l'espace assuré (chapitre VII.7). L'anonyme a ses propres
-- entrées : l'accueil, ce qu'il faut faire après un sinistre, les
-- garanties, un devis. L'assuré y trouve ses contrats. Les gestionnaires
-- et les experts n'ont pas d'écran ici : un lien vers leur intranet.
INSERT INTO entrees (application, chemin, libelle, ordre, externe) VALUES
    ('espace', '/',          'Accueil',                    10, false),
    ('espace', '/contrats',  'Mes contrats',               20, false),
    ('espace', '/urgence',   'Que faire après un sinistre', 30, false),
    ('espace', '/garanties', 'Nos garanties',              40, false),
    ('espace', '/devis',     'Demander un devis',          50, false),
    ('espace', 'https://intranet.assurance.example/', 'L''intranet des gestionnaires', 90, true);

INSERT INTO visibilite (application, chemin, profil) VALUES
    ('espace', '/',          'anonyme'),
    ('espace', '/',          'authentifie'),
    ('espace', '/contrats',  'assure'),
    ('espace', '/urgence',   'anonyme'),
    ('espace', '/urgence',   'assure'),
    ('espace', '/garanties', 'anonyme'),
    ('espace', '/garanties', 'assure'),
    ('espace', '/devis',     'anonyme'),
    ('espace', 'https://intranet.assurance.example/', 'gestionnaire'),
    ('espace', 'https://intranet.assurance.example/', 'expert');
