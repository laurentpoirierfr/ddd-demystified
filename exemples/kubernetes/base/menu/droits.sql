-- Après les migrations du menu : le service lit les entrées et leur
-- visibilité, rien d'autre ; l'historique ne s'écrit que par le
-- déclencheur, pendant une migration du propriétaire (chapitre VII.7).
REVOKE ALL ON historique, schema_migrations FROM menu_service;
