# Chapitres à rédiger

Ce livre explique le Domain-Driven Design par une **démarche complète**, suivie
de bout en bout sur un même domaine : explorer le métier en atelier (Event
Storming), le découper en contextes, le modéliser en Go, construire le backend,
le BFF et le frontend React, sécuriser l'ensemble et le rendre traçable, puis
le déployer dans Kubernetes. Format du
skill `livre-technique` : chaque chapitre a une introduction (`_index.md` : fil
rouge, résultats clés, plan) et **trois pages**, du problème vers la solution,
la dernière se terminant par « Ce qu'il faut retenir du chapitre ».

Parties : `content/docs/comprendre/` (I), `explorer/` (II), `decouper/` (III),
`modeliser/` (IV), `backend/` (V), `interface/` (VI), `securiser/` (VII),
`deployer/` (VIII) et `annexes/`. Numérotation par partie, stable :
chapitres IV.3, pages IV.3.2, annexes A, B… Un nouveau chapitre prend le
numéro suivant dans sa partie ; aucun autre ne change.

**Fil rouge** : une compagnie d'assurance de biens (habitation et automobile),
fictive. Ses contextes : souscription (devis, tarification, contrat), gestion
des contrats (avenants, échéances, résiliation), sinistres (déclaration,
expertise, décision), indemnisation (règlement, franchise, plafond), et
l'espace assuré (le site où l'assuré consulte ses contrats et déclare un
sinistre). Chaque chapitre choisit une situation de cette compagnie (le
dégât des eaux déclaré un dimanche, le changement d'adresse en cours d'année,
le plafond de garantie dépassé) et la suit du problème à la solution.

**Code** : Go pour le backend et le BFF, TypeScript et React pour le frontend,
dans `exemples/`. Le backend part du squelette `go-api-skeleton` (architecture
hexagonale, Huma, PostgreSQL et sqlc, outbox, NATS JetStream, OpenTelemetry),
le BFF du squelette `go-bff-skeleton` (React Vite TypeScript embarqué, proxy,
API de composition). Le code grandit d'une partie à l'autre : l'application de
la partie VIII est celle qu'on a construite depuis la partie IV.

**Persistance** : tout accès à PostgreSQL dans les exemples passe par
**sqlc**, et le schéma évolue par **migrations** (demandes de
l'utilisateur) : migrations golang-migrate versionnées
(`migrations/000001_init.up.sql` et `.down.sql`), embarquées par `go:embed`
et appliquées au démarrage ; sqlc lit ces migrations comme schéma, et les
requêtes nommées dans `requetes/*.sql` ; `sqlc.yaml` (pgx/v5), code généré
versionné. sqlc tourne dans un conteneur (`docker.io/sqlc/sqlc:1.31.1`),
comme dans `go-api-skeleton`. Le chapitre VIII.7 (migrer sans interruption)
s'appuie sur ces migrations.
Le dépôt convertit entre les lignes générées et l'agrégat : le domaine ne
voit jamais les types de sqlc.

**Démonstrations** : `demo.sh` dans le dossier de la page, sortie recopiée
dans `resultats.txt`, PostgreSQL 18, Redpanda et NATS dans des conteneurs jetables,
graine fixe pour tout tirage. Pour les ateliers (partie II), l'artefact est le
tableau lui-même : les post-it sont une donnée (`tableau.yaml`), le SVG en est
généré, et un programme Go vérifie ce que l'atelier affirme (chaque commande
produit un événement, chaque politique réagit à un événement existant).

Ce fichier n'est pas publié (il est hors de `content/`). Cocher un chapitre
quand il est fusionné dans `develop`. Schémas en SVG, à côté de la page qui les
utilise, avec un style clair et un style sombre.

Légende : `[ ]` à faire, `[~]` en cours, `[x]` fait.

## Version 1.0.0

Le plan est terminé : huit parties et quatre annexes. Les suites sont sous
« Plus tard ».

- [x] **Mise en place du livre**
  - [x] Site Hugo et thème hugo-book, au format des autres livres
  - [x] Couverture SVG (`static/couverture.svg`) : le parapluie de l'assureur,
    une ligne de temps Event Storming, deux contextes reliés par un événement
  - [x] Livre PDF (modèle `pdf/` du skill), `Makefile`, workflow GitHub Pages
  - [x] Licence : contenu en CC BY-NC-ND 4.0, code en MIT
  - [x] Préface avec le plan prévu, huit parties vides
  - [x] Dépôt GitHub, git flow, première publication

## À faire

### Partie I — Comprendre

- [x] **I.1 Pourquoi le DDD** : la complexité est dans le métier, pas dans la
  technique ; ce que le DDD apporte, ce qu'il coûte, quand s'en passer
- [x] **I.2 Le domaine de l'assurance** : contrat, garantie, prime, franchise,
  plafond, sinistre, indemnité ; les acteurs ; le vocabulaire qui piège
- [x] **I.3 La démarche du livre** : de l'atelier au cluster, les artefacts de
  chaque étape, l'application finale vue d'avion

### Partie II — Explorer le domaine

- [x] **II.1 Event Storming, la vue d'ensemble** : les événements du métier
  sur un mur, les points chauds, les acteurs et les systèmes externes
- [x] **II.2 Event Storming de processus** : la déclaration de sinistre,
  commandes, politiques, lectures, les règles qui apparaissent
- [x] **II.3 Event Storming de conception** : des post-it aux agrégats, les
  invariants, les frontières de cohérence
- [x] **II.4 Domain Storytelling et Example Mapping** : raconter un cas, en
  tirer des règles et des exemples, qui deviennent des tests
- [x] **II.5 Le langage omniprésent** : un mot, un sens, par contexte ;
  le glossaire vivant ; le même mot dans le code, l'API et l'écran

### Partie III — Découper

- [x] **III.1 Les sous-domaines** : cœur, support, générique ; où investir
- [x] **III.2 Les contextes délimités** : « contrat » en souscription, en
  gestion et en comptabilité ; trouver les frontières
- [x] **III.3 La carte des contextes** : partenariat, client-fournisseur,
  conformiste, hôte ouvert, langage publié, noyau partagé
- [x] **III.4 Contextes et équipes** : la loi de Conway, Team Topologies,
  un contexte par équipe
- [x] **III.5 La couche anticorruption** : intégrer le système de gestion
  historique sans en adopter le modèle

- [x] **III.6 Remplacer l'existant pas à pas** (idée 10, 2026-12-22) : le
  figuier étrangleur dans exemples/anticorruption (paquets ancien, nouveau,
  etrangleur ; acl/retour.go pour la traduction inverse) ; un aiguillage et
  un propriétaire par contrat, la reprise vérifiée par aller-retour, la
  double écriture simulée (graine fixe) contre le propriétaire unique et sa
  file, le retour arrière avec et sans synchronisation retour, une
  correction dans l'ancien système. Fait le 2026-12-27. Reste possible :
  la reprise par lots à l'échéance, la comparaison en parallèle (lecture
  dans les deux systèmes) avant la bascule, l'aiguillage dans le BFF
### Partie IV — Modéliser en Go

- [x] **IV.1 Les objets-valeurs** : montant, période de garantie, franchise ;
  immuables, valides dès la construction
- [x] **IV.2 Entités et agrégats** : le contrat et ses garanties, la racine,
  la taille d'un agrégat
- [x] **IV.3 Invariants et concurrence** : deux avenants simultanés, le
  verrou optimiste sur PostgreSQL
- [x] **IV.4 Les événements du domaine** : nommer au passé, ce qu'ils portent,
  leur publication
- [x] **IV.5 Règles et politiques** : la tarification, l'éligibilité, les
  spécifications ; une règle métier testable seule
- [x] **IV.6 Le temps dans le domaine** : date d'effet et date de saisie,
  l'avenant rétroactif, la bitemporalité

### Partie V — Construire le backend

- [x] **V.1 L'architecture hexagonale** : le domaine au centre, ports et
  adaptateurs, à partir de `go-api-skeleton`
- [x] **V.2 La persistance** : dépôts, PostgreSQL, sqlc, un agrégat par
  transaction
- [x] **V.3 L'API** : Huma et OpenAPI, des commandes plutôt que du CRUD,
  les erreurs métier en HTTP
- [x] **V.4 L'intégration entre contextes** : événements d'intégration,
  outbox, messaging ou streaming, le journal Redpanda, consommateurs
  idempotents
- [x] **V.5 Le processus d'indemnisation** : une saga de la déclaration au
  règlement, les compensations, les délais
- [x] **V.6 CQRS et projections** : le tableau de bord des sinistres, lire
  autrement qu'on écrit
- [x] **V.7 Tester le domaine et le service** : des tests en
  *given-when-then*, Testcontainers, de bout en bout

- [x] **V.8 Les avenants dans le service** (idée 1, 2026-12-22) : historique
  bitemporel des garanties dans l'agrégat Contrat (Version, Amender,
  Couverture ; un avenant est un changement, les versions postérieures sans
  objet gardées), table versions_garanties avec contrainte d'exclusion
  (btree_gist, migration 000005), suspension et remise en vigueur, route
  GET couverture et champ effet du plafond, événements
  contrat.avenant-retroactif.v1, contrat.suspendu.v1,
  contrat.remis-en-vigueur.v1 ; Sinistres les ignore encore (montré). V.2.1
  mis à jour (trace, ListerVersions). Fait le 2026-12-27. Reste possible :
  Sinistres apprend les trois faits et revoit les dossiers réglés depuis
  l'effet d'un avenant rétroactif ; avenants à effet futur (à l'échéance) ;
  résiliation bitemporelle ; images du cluster non reconstruites (la
  migration 000005 n'y est pas encore passée)
- [ ] **Rafraîchir les démonstrations de la partie V** (constaté le
  2026-12-27) : le code a évolué depuis leur écriture (VII : accès, audit,
  coffre ; VIII.7 : événements v2 ; V.8 : routes et tests), et plusieurs
  sorties ne correspondent plus : V.1.1, V.1.2 et V.1.3 (relancées et pages
  mises à jour le 2026-12-27, version 1.0.1), V.2.2
  (migrations et requêtes listées), V.3.1 (commandes, v1 → v2), V.4.3
  (idempotence, message), V.7.2 et V.7.3 (nombre de tests), VII.1.1 et
  VII.1.2 (le registre a grandi, et le test cherche ../menu/api/openapi.yaml
  hors de son dossier), V.3.2 (le contrat OpenAPI a grandi des cinq routes
  du tarif, V.9). Les pages restent
  cohérentes avec leurs resultats.txt, mais une relance diffère
- [x] **V.9 Le tarif dans le service** (idée 2) : paquet domain/tarif
  (Grille, Choisir à deux dates, Corriger, Calculer ligne à ligne, Risque,
  spécification Souscriptible du chapitre IV.5, Devis, Expliquer), tables
  grilles (déclencheur grilles_immuables) et devis (migration 000006),
  grilles de référence publiées par l'étape des migrations, DevisService,
  routes /v1/devis (anonyme), /v1/devis/{id}/explication, /v1/grilles et
  /v1/grilles/corrections (gestionnaires), registre des menaces complété.
  Fait le 2026-12-27. Reste à faire : exposer le devis à l'anonyme dans le
  cluster (route du BFF laissée sans session par oauth2-proxy, limite par
  adresse dans Traefik, la limite par session prenant le Cookie pour clé) ;
  l'écran de devis de l'espace assuré ; souscrire à partir d'un devis (le
  contrat reprend le risque et la prime) ; images du cluster non
  reconstruites (migrations 000005 et 000006)
- [x] **V.10 Les tests de contrat entre contextes** (idée 3) : contrat
  piloté par le consommateur, sans outil externe. Sinistres déduit ses
  attentes de ses structures de décodage (attentes.go, réflexion, étiquette
  attendu:"facultatif") et les versionne dans api/attentes-contrats.json
  (test : à jour) ; Contrats encode un échantillon par Type() et les
  confronte (consommateurs_test.go : versions, en-têtes, champs, sortes,
  échantillon manquant) ; échange d'échantillons entre les deux décodeurs
  (TestEchantillons, TestLireLesEchantillons). Démonstrations sur une copie
  jetable des exemples. Fait le 2026-12-27. Reste possible : les attentes
  de l'espace assuré envers les API (OpenAPI), et celles de Sinistres
  envers les nouveaux événements des avenants quand il les apprendra
- [x] **V.11 L'event sourcing** (idée 4) : le dossier de sinistre rangé
  par ses faits (domain/sinistre/faits.go : treize faits, enregistrer puis
  appliquer, Rejouer et Poursuivre ; chaque scénario des règles rejoue ses
  faits) ; dépôt d'événements PostgreSQL (migration 000007 : faits_sinistres,
  clé (numero, sequence) pour verrou optimiste, déclencheurs contre UPDATE,
  DELETE et TRUNCATE, instantanes_sinistres ; adapters/postgres/faits.go :
  formes et montée, IBAN scellé, table sinistres en projection,
  ReconstruireSinistres) ; option UnitOfWork.ParLesFaits(n), les suites de
  contrat et de service passent dessus (TestParLesFaits) ; démonstrations
  faits_demo_test.go. Sinistres garde le rangement par l'état en
  production. Fait le 2026-12-27. Reste possible : les droits du compte du
  service sur faits_sinistres si l'option devenait la règle ; un fait de
  reprise pour les dossiers ouverts avant une bascule
- [x] **V.12 Les échéances et les paiements** (idée 5) : l'encaissement
  dans Contrats (domain/encaissement : échéancier, appels, prélèvements,
  relevé ; app/encaissement.go : Emettre par lots, Presenter en trois
  temps, Rapprocher ligne par ligne, SansNouvelles, Suspendre par
  ContratService.Modifier) ; migration 000007_encaissement (echeanciers,
  appels, prelevements, lignes_releve) ; couche anticorruption
  adapters/psp (client, codes SEPA, relevé CSV) et simulateur du
  prestataire (clé d'idempotence, réponses perdues, rejets) ; bogue du 31
  du mois trouvé par la démonstration et corrigé ; démonstrations
  encaissement_demo_test.go. Fait le 2026-12-27. Reste possible : un
  verrou consultatif pour l'émission ; l'IBAN des prélèvements scellé ;
  la résiliation dix jours après la suspension ; la reprise d'une
  garantie suspendue au paiement ; Sinistres qui apprend
  contrat.suspendu.v1 ; l'API et les écrans de l'encaissement
- [x] **V.13 Les documents** (idée 6) : l'attestation d'assurance tirée
  de la couverture bitemporelle (domain/document : Etablir, Lignes,
  Empreinte), imprimée en PDF sans bibliothèque et aux octets
  reproductibles (adapters/pdf, Modele) ; le sceau Ed25519 et son
  trousseau (clés retirées, révoquées) ; l'archive (migration
  000008_archives : nommée par l'empreinte, déclencheurs contre UPDATE,
  DELETE avant la fin de conservation, TRUNCATE ; droits.sql retire
  UPDATE, DELETE, TRUNCATE au compte du service) ; DocumentService.Attester
  archive et inscrit au journal d'audit dans la même transaction ;
  démonstrations documents_demo_test.go, attestation.pdf publié. Fait le
  2026-12-27. Reste possible : l'API et l'écran « mes documents » de
  l'espace assuré ; un horodatage RFC 3161 par un tiers ; la clé du sceau
  dans le coffre ou un KMS ; la purge planifiée ; les autres documents
  (avis d'échéance, mise en demeure du chapitre V.12)
- [x] **V.14 Les données pour l'analyse** (idée 9) : module
  exemples/entrepot (ajouté à go.work et à l'analyse de la CI) ; un
  consommateur tolérant des journaux contrats et sinistres (souscrit,
  garantie ajoutée et retirée, résilié, sinistre.*), idempotent (table
  lus) ; tables contrats, garanties, sinistres sans donnée personnelle,
  valeur du bien par tranche ; pseudonymes HMAC dérivés de la clé du
  contrat dans le coffre, par usage ; sinistralité (contrats-années,
  fréquence, coût moyen) avec cases de moins de k contrats masquées ;
  pseudonymes éphémères pour un sujet oublié à la reconstruction ;
  démonstrations sur un portefeuille tiré (graine fixe) et sur les
  échantillons de Contrats. Fait le 2026-12-27. Reste possible : lire les
  suspensions et avenants rétroactifs ; le masquage secondaire ; la
  dérivation dans un KMS ; le déploiement dans le cluster (groupe de
  consommateurs, base à part)

### Partie VI — L'interface

- [x] **VI.1 Le BFF** : une passerelle par interface, composition et proxy,
  à partir de `go-bff-skeleton`
- [x] **VI.2 Le frontend React** : l'espace assuré, consulter ses contrats,
  déclarer un sinistre
- [x] **VI.3 Le langage du métier jusqu'à l'écran** : types générés depuis
  OpenAPI, états et erreurs métier affichés tels quels
- [x] **VI.4 Tester l'interface** : composants, parcours de bout en bout

### Partie VII — Sécuriser

- [x] **VII.1 Menaces et exigences** : le modèle de menaces du domaine (la
  fausse déclaration, l'usurpation d'un assuré, le gestionnaire trop
  généreux), les obligations légales, la sécurité dès la conception
- [x] **VII.2 Authentifier** : OpenID Connect avec Keycloak, trois populations
  (assurés, gestionnaires, experts), le BFF qui garde les jetons côté serveur
  (cookie de session, CSRF)
- [x] **VII.3 Autoriser selon le domaine** : les rôles ne suffisent pas ;
  l'assuré voit ses dossiers, le gestionnaire son portefeuille, l'expert ses
  missions ; le plafond de délégation, règle métier et règle de sécurité ;
  Sinistres lit `X-Forwarded-User` (posé par le sidecar, VII.2.3) ; et
  l'exigence E2, déplacée de VII.2 : rectifier son IBAN depuis l'espace,
  avec une confirmation hors du canal habituel (réauthentification
  `max_age`/`acr`, ou validation par le gestionnaire)
- [x] **VII.4 Traçabilité et audit** : qui a décidé quoi, quand, et sur
  quelle base ; le journal d'audit métier distinct des journaux techniques ;
  un journal chaîné qu'on ne peut pas réécrire sans le voir
- [x] **VII.5 Les données personnelles** : le RGPD contexte par contexte,
  minimisation, chiffrement des champs sensibles, pseudonymisation des
  projections et des traces, l'effacement face aux événements
  (crypto-shredding)
- [x] **VII.6 Les échanges entre services** : l'identité des services,
  l'identité de l'utilisateur propagée dans les appels et les événements,
  des messages validés à l'entrée de chaque contexte
- [ ] **Idée à étudier (demande de l'utilisateur, à placer en temps
  voulu)** : mettre à disposition dans l'IHM les fonctions selon les droits
  accordés par plusieurs services. Le BFF interroge les contextes concernés
  (contrats, sinistres, indemnisation) et compose, pour l'utilisateur
  connecté, la liste des actions permises (« déclarer un sinistre »,
  « modifier une garantie », « valider un règlement sous mon plafond ») ;
  l'écran n'affiche que celles-là, et chaque service revérifie quand même
  à l'appel. Pistes : un point d'entrée « capacités » par contexte, leur
  agrégation dans le BFF (VI.1), le lien avec VII.3 (autorisation métier)
  et VI.3 (le langage jusqu'à l'écran)
- [x] **VII.7 Le menu selon l'utilisateur** (demande de l'utilisateur) : un
  service qui fournit le menu dynamique de l'application React selon le
  profil de l'utilisateur authentifié (assuré, gestionnaire, expert), et qui
  prend en charge un utilisateur anonyme, avec peu d'accès (devis,
  documentation, déclaration d'urgence ?, connexion). Pistes : le menu
  calculé côté serveur à partir des capacités de l'idée ci-dessus, jamais
  déduit par le frontend ; l'anonyme comme un profil à part entière, avec
  ses propres droits plutôt qu'une absence de droits ; un menu masqué ne
  protège rien : chaque service revérifie (VII.3) ; cache et invalidation
  quand les droits changent ; tests par profil, anonyme compris.
  Décision de l'utilisateur : le service de menu est **le seul à décoder le
  jeton d'authentification** ; les autres services sont sécurisés par un
  **side car** : **oauth2-proxy** (décision du 2026-12-21, plus simple
  qu'Envoy ; Istio est étudié en VIII.4), ce qui
  touche aussi VII.2 (authentifier) et VII.6 (échanges entre services)
  Piste de l'utilisateur (2026-12-21), à étudier : rendre le menu
  dynamique par une **table SQL** (PostgreSQL, sqlc, migrations) qui
  stocke les entrées (chemin, libellé, ordre, parent) et les rôles qui les
  voient, anonyme compris. À étudier alors : modifier le menu sans
  redéployer, mais garder les entrées en accord avec les routes de
  l'application (un test qui confronte la table aux routes React, comme le
  registre des menaces aux contrats OpenAPI) ; rôles du jeton ou capacités
  du domaine (VII.3 montre que les rôles seuls ne suffisent pas : le menu
  peut s'en contenter, car il ne protège rien) ; historique des
  modifications (VII.4)
  **Décisions de l'utilisateur (2026-12-22)** : visibilité selon les
  **rôles du jeton** (pas les capacités du domaine) ; profils montrés :
  **anonyme et assuré** (gestionnaire et expert : menu vide ou lien vers
  l'intranet) ; modifications par **migrations**, avec une table
  d'**historique** qui ne se réécrit pas (pas d'API d'administration) ;
  l'anonyme voit **Accueil, Se connecter, Que faire en cas de sinistre
  (urgence), Documentation des garanties, Demander un devis** (pages
  statiques ou formulaire sans back-end). Plan : 1. un menu masqué ne
  protège rien ; 2. le service de menu (table, seul à décoder le jeton,
  401 pour un jeton invalide, anonyme sans jeton) ; 3. garder le menu
  juste (routes partagées React/test Go, historique, cache)

### Partie VIII — Déployer

- [x] **VIII.1 Les images** : une image par service, petite et reproductible.
  Fait : Dockerfile sans cache Go monté (cache tronqué par systemd-tmpfiles
  sous /var/tmp), sans configs/*.yaml dans l'image, Dockerfile pour menu et
  indemnisation ; content/docs/deployer/images.sh (construire, charger dans
  minikube profil ddd-demystified). Épinglage des images de base par
  empreinte et mise à jour par robot : faits en VIII.6
- [x] **VIII.2 Kubernetes** : un espace de noms, les manifestes avec Kustomize,
  la configuration et les secrets ; **Traefik** comme ingress, son
  middleware ForwardAuth délégant à oauth2-proxy (idée de l'utilisateur,
  2026-12-21). Fait : exemples/kubernetes (base, composants/dependances,
  overlays/minikube, secrets.sh, deployer.sh, coredns.sh, traefik/values.yaml),
  content/docs/deployer/cluster.sh. Promesses faites au lecteur : VIII.3
  rend les dépendances durables et range les sessions du BFF dans un magasin
  partagé (une seule copie du BFF en VIII.2) ; VIII.4 ferme NATS (comptes
  du VII.6), le port 8080 des API à côté du sidecar, les droits de lecture
  des Secret et leur chiffrement au repos ; VIII.7 sépare la migration du
  démarrage (API et worker migrent tous deux, sous le verrou de migrate)
- [x] **VIII.3 Les dépendances dans le cluster** : PostgreSQL, Redpanda, NATS, Keycloak,
  une base par contexte. Promesses faites au lecteur : un rôle PostgreSQL
  par API, limité à INSERT et SELECT sur la table audit (VII.4.3) ; le
  coffre des clés hors des bases des contextes, avec ses propres droits et
  des sauvegardes qui expirent (VII.5.2, VII.5.3) ; le service du menu
  avec son propre compte, sans droit sur la table historique au-delà de
  l'insertion par le déclencheur (VII.7.3)
  Fait : StatefulSet et volumes (postgres, coffre, redpanda, nats), Keycloak
  sur PostgreSQL, comptes.sh (propriétaire et service par contexte,
  privilèges par défaut), base/<ctx>/droits.sql, conteneurs d'initialisation
  migrer (-migrate) et droits, coffre.sh (coffre, coffre_contrats,
  coffre_sinistres, coffre_oubli, coffre_sauvegarde), CronJob
  sauvegarde-coffre (rétention 7 jours), Valkey et auth.Store dans le BFF
  (sessions scellées, deux copies)
- [x] **VIII.4 Sécuriser le cluster** : politiques réseau (refus par défaut,
  une par destinataire, port 8080 fermé), Redpanda SASL SCRAM et ACL (Job
  redpanda-comptes), NATS un utilisateur par service et gestes JetStream
  écrits en entier (nats.conf), Pod Security restricted (dépendances
  durcies), compte default sans jeton, Secrets chiffrés dans etcd
  (chiffrement.sh, secretbox). Fait le 2026-12-22. Istio renvoyé à VIII.10 ;
  TLS entre services et bus aussi (mTLS du maillage)
- [x] **VIII.5 L'observabilité** : collecteur OpenTelemetry 0.167 et
  Jaeger 2.23 (composant observabilite), Indemnisation instrumenté (traces
  et trace_id dans les journaux), middleware Route (spans nommés par la
  route), BFF en entrée publique (WithPublicEndpointFn), nettoyage dans le
  collecteur (attributes + redaction), échantillonnage ParentBased démontré.
  Fait le 2026-12-22. Reste possible : métriques (RED, spanmetrics),
  tail sampling, le menu instrumenté
- [x] **VIII.6 La livraison continue** : workflow exemples.yml (tests,
  golangci-lint, govulncheck, images + Trivy + SBOM, actions épinglées par
  commit), toolchain go1.27.5 dans go.work, images de base épinglées par
  empreinte, dépendances d'Indemnisation mises à jour, syft et cosign
  (registre local, clé locale, fraudes refusées), renovate.json. Fait le
  2026-12-22. GitOps renvoyé à VIII.11
- [x] **VIII.7 Faire évoluer le domaine** : garantie dommages-electriques
  (domaine, API, BFF, écran), vétusté de la garantie (migration 000004
  additive, contrat.souscrit.v2 et contrat.garantie-ajoutee.v2, Sinistres
  lit v1 et v2), version 1.1.0 du système, preStop sleep sur les API, le
  BFF et le menu. Démontré dans le cluster : bon et mauvais ordre, rejeu de
  la DLQ, déploiement sous charge, retour arrière bloqué par le schéma,
  renommage destructif, ancien pod qui efface la vétusté. Fait le
  2026-12-23. Reste possible : la migration en Job avant le déploiement
  (aujourd'hui dans l'init de chaque pod), la saisie de la vétusté ouverte
  par un réglage, un outil de rejeu de DLQ

- [x] **VIII.8 La reprise après sinistre** (idée 7, 2026-12-22) :
  archivage des WAL (archive_timeout 60 s) dans un volume à part, CronJob
  pg_basebackup par un compte de réplication, restaurer.sh (pod à côté,
  instant donné ou dernier, ARCHIVES_AVANT). Démontré : DELETE réparé par
  restauration à côté, perte du disque mesurée (RPO 34 s, 1081
  souscriptions perdues, toutes dans le journal), coffre restauré (clé
  oubliée revenue, clé récente perdue, oublis rejoués). Fait le
  2026-12-23. Reste possible : CloudNativePG (cité, pas déployé), la
  bascule des services vers l'instance restaurée, le replacement des
  consommateurs démontré (rpk group seek), l'archivage continu du coffre,
  un événement assure-oublie publié par la commande oubli (registre des
  oublis qui survit aux restaurations)
- [x] **VIII.9 Tenir la charge** (idée 8) : k6 2.4.0 dans le cluster
  (modèle ouvert, 200 sessions réelles par le BFF), goulot trouvé dans la
  chaîne d'audit de Sinistres (TeteAudit FOR UPDATE), corrigé en 1.2.0 par
  le scellement par lots (migration 000006 audit_attente, scelleur du
  worker, TestAuditParLots) ; HPA Sinistres et BFF (demandes de
  processeur revues, BFF 256 Mio après OOMKilled), PgBouncer 1.26.2 en
  mode transaction pour l'API Sinistres, limites Traefik (rateLimit par
  session, inFlightReq 100), PodDisruptionBudget des services à 2 pods,
  metrics-server activé dans le profil. Fait le 2026-12-23. Reste
  possible : PgBouncer pour Contrats, l'autoscaler des nœuds, la
  reprise du 429 par l'écran (Retry-After, délai croissant), le compteur
  du tableau de bord (ligne disputée dans le worker)
- [x] **VIII.11 Déployer depuis git** : forge Gitea et registre dans le
  cluster, Argo CD 3.6.7 (variante overlays/gitops sans secretGenerator,
  Job des comptes Redpanda en hook, finaliseur des hooks retiré au retour
  à deployer.sh), Sealed Secrets 0.41.2 (sceller.sh depuis le
  secretGenerator minikube, clé perdue puis restaurée), le realm publié
  avec des renvois ${KC_CLIENT_*} (Secret keycloak-clients), cosign 3.1.7
  sans journal de transparence (format .sig classique, que Kyverno lit),
  Kyverno 1.20.0 ImageValidatingPolicy (digest exigé, toutes les sortes de
  conteneurs, refus dès la comparaison d'Argo CD). CronJobs de sauvegarde :
  attente de leur base. Fait le 2026-12-27. Reste possible : la promotion
  entre environnements (un dépôt ou un dossier par environnement), le
  webhook de la forge, External Secrets avec un coffre, une règle
  n'admettant que les registres connus, les images des dépendances signées

- [x] **VIII.10 Du sidecar au maillage** : Istio 1.32.2 en mode ambient
  (charts de l'archive GitHub vérifiée, capture DNS coupée pour
  *.localhost, seccomp des waypoints), un compte de service par service,
  le fil écouté par tcpdump avant et après, le piège du port 15008 (8080
  rouvert), 15 AuthorizationPolicy par identité tirées de la matrice de
  VIII.4, l'identité empruntée par le compte de service, un waypoint avec
  RequestAuthentication à côté d'oauth2-proxy (rôles en tableau perdus),
  la mémoire comparée. Sinistres 1.2.1 : numéros au-delà de S-999999.
  Le reste du livre tourne hors du maillage. Fait le 2026-12-23. Reste
  possible : lier compte de service et Deployment par une politique
  d'admission, mTLS vers PostgreSQL et Redpanda sans maillage, le
  maillage sur plusieurs nœuds

### Annexes
- [x] **A Glossaire DDD** : les termes du DDD et de la sécurité, en français
  et en anglais
- [x] **B Glossaire de l'assurance** : le vocabulaire métier du fil rouge
- [x] **C Aide-mémoire** : la légende de l'Event Storming, les motifs
  tactiques, les relations de la carte des contextes
- [x] **D Personnaliser la mire de connexion Keycloak** : un thème de
  connexion au style de l'espace assuré (clair et sombre, en français),
  mis en œuvre sur le realm `assurance` du chapitre VII.2 : structure d'un
  thème (`theme.properties`, CSS, messages), montage dans le conteneur,
  choix du thème dans le realm, et captures avant et après. Ne surcharger
  que le CSS et les messages, pas les gabarits, pour suivre les montées de
  version de Keycloak

### Plus tard

- [ ] Diapositives Marp, comme pour *Golang Demystified*
- [ ] Exercices corrigés par partie
- [ ] Faire entrer dans `exemples/langage/glossaire.yaml` les mots de la
  partie V (échéancier, appel de cotisation, prélèvement, suspension,
  attestation), listés à part dans l'annexe B.3, sans casser les
  démonstrations II.5.1 et II.5.3
- [ ] Annexe D : construire une image Keycloak dérivée avec le thème
  `assurance`, et la déployer dans le cluster de la partie VIII (realm qui
  choisit le thème dans son import)
