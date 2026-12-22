# Le realm `assurance` (chapitre VII.2)

Importé par Keycloak au démarrage (`--import-realm`), pour les démonstrations
du livre. Les mots de passe et les secrets sont ceux d'un banc d'essai : ils
sont publics, et ne doivent servir nulle part ailleurs.

- quatre rôles : `assure`, `gestionnaire`, `gestionnaire-senior`, `expert`,
  copiés dans la revendication `groups` du jeton d'accès (chapitre VII.3), que
  le sidecar transmet au service (`X-Forwarded-Groups`) ;
- `espace-assure` : le BFF, client confidentiel, flux « code d'autorisation »
  avec PKCE ; ses jetons d'accès sont adressés à `contrats`, `sinistres` et
  `menu` (le service du menu, chapitre VII.7) ; il revient sur le poste
  (`127.0.0.1:18145`) ou dans le cluster (`espace.localhost:18200`,
  chapitre VIII.2) ;
- `contrats`, `sinistres` : les clients des sidecars oauth2-proxy ;
- `banc-essai` : obtient un jeton par mot de passe, pour les scripts ; ce
  flux est déconseillé, et réservé ici aux démonstrations ;
- `intranet` : une autre application de la compagnie, même flux ; ses
  jetons ne sont adressés ni à `contrats` ni à `sinistres` ;
- six personnes : `martin` et `durand` (assurés), `lefebvre`
  (gestionnaire), `garnier` (gestionnaire senior), `roussel` et `petit`
  (experts) ; le mot de passe est l'identifiant.
