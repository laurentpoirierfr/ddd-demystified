---
title: DDD Demystified
bookToC: false
---

# DDD Demystified

*Le Domain-Driven Design, du langage du métier au déploiement. Une compagnie d'assurance pour fil rouge, Go, React et Kubernetes.*

## Préface

Ce livre présente le Domain-Driven Design (DDD) par une démarche complète,
suivie de bout en bout sur un même domaine. On commence par faire parler le
métier en atelier, avec l'Event Storming ; on découpe le domaine en contextes
; on le modélise en Go ; on construit le backend, le BFF et le frontend React
; on sécurise l'ensemble et on rend chaque décision traçable ; et on déploie
le tout dans Kubernetes. Il s'adresse à des développeurs et à des architectes
qui ont entendu parler d'agrégats et de contextes délimités, et veulent voir
ce que ces notions deviennent dans une vraie application.

Un même fil rouge traverse les chapitres : **une compagnie d'assurance de
biens**, fictive, qui assure des habitations et des voitures. On y souscrit
des contrats, on les modifie, on déclare des sinistres, on indemnise. C'est un
domaine riche en règles et en vocabulaire, où le même mot (« contrat »,
« date ») ne veut pas dire la même chose d'un service à l'autre, et où chaque
décision doit pouvoir être justifiée des années plus tard : le terrain idéal
pour le DDD.

Chaque notion est montrée sur une situation concrète de la compagnie, puis
démontrée : par un atelier dont le tableau est vérifié par un programme, par
du code Go qui compile et dont les tests passent, par une application qui
tourne dans un cluster. Les résultats sont recopiés tels quels des
démonstrations.

## Table des matières

Huit parties et quatre annexes, dans l'ordre de la démarche ; chaque chapitre
devient un lien quand il est publié.

### Partie I — Comprendre

- **I.1** [Pourquoi le DDD](docs/comprendre/pourquoi-ddd/) : la complexité est
  dans le métier, pas dans la technique ; ce que le DDD apporte, ce qu'il
  coûte, quand s'en passer.
- **I.2** [Le domaine de l'assurance](docs/comprendre/assurance/) : contrat,
  garantie, prime, franchise, plafond, sinistre, indemnité ; les acteurs ; le
  vocabulaire qui piège.
- **I.3** [La démarche du livre](docs/comprendre/demarche/) : de l'atelier au
  cluster, les artefacts de chaque étape, l'application finale vue d'avion.

### Partie II — Explorer le domaine

- **II.1** [Event Storming, la vue d'ensemble](docs/explorer/vue-ensemble/) :
  les événements du métier sur un mur, les points chauds, les acteurs et les
  systèmes externes.
- **II.2** [Event Storming de processus](docs/explorer/processus/) : la
  déclaration de sinistre, commandes, politiques, lectures, les règles qui
  apparaissent.
- **II.3** [Event Storming de conception](docs/explorer/conception/) : des
  post-it aux agrégats, les invariants, les frontières de cohérence.
- **II.4** [Domain Storytelling et Example
  Mapping](docs/explorer/recits-exemples/) : raconter un cas, en tirer des
  règles et des exemples, qui deviennent des tests.
- **II.5** [Le langage omniprésent](docs/explorer/langage/) : un mot, un sens,
  par contexte ; le glossaire vivant ; le même mot dans le code, l'API et
  l'écran.

### Partie III — Découper

- **III.1** [Les sous-domaines](docs/decouper/sous-domaines/) : cœur, support,
  générique ; où investir.
- **III.2** [Les contextes délimités](docs/decouper/contextes/) : « contrat »
  en souscription, en gestion et en comptabilité ; trouver les frontières.
- **III.3** [La carte des contextes](docs/decouper/carte/) : partenariat,
  client-fournisseur, conformiste, hôte ouvert, langage publié, noyau partagé.
- **III.4** [Contextes et équipes](docs/decouper/equipes/) : la loi de Conway,
  Team Topologies, un contexte par équipe.
- **III.5** [La couche anticorruption](docs/decouper/anticorruption/) :
  intégrer le système de gestion historique sans en adopter le modèle.
- **III.6** [Remplacer l'existant pas à pas](docs/decouper/etrangleur/) :
  le figuier étrangleur, un propriétaire par contrat, la double écriture
  évitée, le retour arrière.

### Partie IV — Modéliser en Go

- **IV.1** [Les objets-valeurs](docs/modeliser/objets-valeurs/) : montant,
  période de garantie, franchise ; immuables, valides dès la construction.
- **IV.2** [Entités et agrégats](docs/modeliser/agregats/) : le contrat et ses
  garanties, la racine, la taille d'un agrégat.
- **IV.3** [Invariants et concurrence](docs/modeliser/concurrence/) : deux
  avenants simultanés, le verrou optimiste sur PostgreSQL.
- **IV.4** [Les événements du domaine](docs/modeliser/evenements/) : nommer au
  passé, ce qu'ils portent, leur publication.
- **IV.5** [Règles et politiques](docs/modeliser/regles/) : la tarification,
  l'éligibilité, les spécifications ; une règle métier testable seule.
- **IV.6** [Le temps dans le domaine](docs/modeliser/temps/) : date d'effet et
  date de saisie, l'avenant rétroactif, la bitemporalité.

### Partie V — Construire le backend

- **V.1** [L'architecture hexagonale](docs/backend/hexagonale/) : le domaine
  au centre, ports et adaptateurs, à partir de `go-api-skeleton`.
- **V.2** [La persistance](docs/backend/persistance/) : dépôts, PostgreSQL,
  sqlc, un agrégat par transaction.
- **V.3** [L'API](docs/backend/api/) : Huma et OpenAPI, des commandes plutôt
  que du CRUD, les erreurs métier en HTTP.
- **V.4** [L'intégration entre contextes](docs/backend/integration/) :
  événements d'intégration, outbox, messaging ou streaming, le journal
  Redpanda, consommateurs idempotents.
- **V.5** [Le processus d'indemnisation](docs/backend/indemnisation/) : une saga de la déclaration au
  règlement, les compensations, les délais.
- **V.6** [CQRS et projections](docs/backend/cqrs/) : le tableau de bord des sinistres, lire
  autrement qu'on écrit.
- **V.7** [Tester le domaine et le service](docs/backend/tests/) : des tests en
  *given-when-then*, Testcontainers, de bout en bout.
- **V.8** [Les avenants dans le service](docs/backend/avenants/) : dates
  d'effet et de saisie dans l'agrégat et en base, l'avenant rétroactif, la
  suspension, les garanties d'un contrat le jour du sinistre.
- **V.9** [Le tarif dans le service](docs/backend/tarif/) : des grilles
  versionnées et datées, une prime qui s'explique après coup, le devis sans
  compte.
- **V.10** [Les tests de contrat entre contextes](docs/backend/tests-contrat/) :
  le consommateur dit ce qu'il lit, le producteur le vérifie à chaque
  construction.
- **V.11** [L'*event sourcing*](docs/backend/event-sourcing/) : le dossier
  de sinistre rangé par ses faits et rejoué, ce qu'il apporte et ce qu'il
  coûte.
- **V.12** [Les échéances et les paiements](docs/backend/encaissement/) :
  les cotisations appelées par lots, le prestataire derrière sa couche
  anticorruption, la clé d'idempotence, le rapprochement, l'impayé jusqu'à
  la suspension.
- **V.13** [Les documents](docs/backend/documents/) : l'attestation, une
  vue datée du contrat ; le sceau, et ce qu'il ne prouve pas ; l'archive à
  valeur probante, reliée au journal d'audit.
- **V.14** [Les données pour l'analyse](docs/backend/analyse/) : un
  entrepôt pour les actuaires nourri par les événements, des pseudonymes
  dérivés du coffre, ce qui identifie sans nom, l'oubli jusque dans
  l'entrepôt.

### Partie VI — L'interface

- **VI.1** [Le BFF](docs/interface/bff/) : une passerelle par interface, des routes
  déclarées avec leurs méthodes, composer pour l'écran, traduire sans décider.
- **VI.2** [Le frontend React](docs/interface/frontend/) : des écrans pour les
  tâches de l'assuré, suivre un dossier qui avance seul, déclarer une fois.
- **VI.3** [Le langage du métier jusqu'à l'écran](docs/interface/langage/) : un
  contrat produit de bout en bout, le langage publié vérifié, les refus du
  métier sous leur champ.
- **VI.4** [Tester l'interface](docs/interface/tests/) : tester ce que voit
  l'assuré, quelques parcours de bout en bout, et où tester quoi.

### Partie VII — Sécuriser

- **VII.1** [Menaces et exigences](docs/securiser/menaces/) : ce que le
  domaine a à perdre, un registre des menaces testé contre les contrats
  publiés, la fraude jouée sur le vrai système, les obligations légales, la
  sécurité dès la conception.
- **VII.2** [Authentifier](docs/securiser/authentifier/) : OpenID Connect
  avec Keycloak, trois populations, le BFF qui garde les jetons côté serveur
  (cookie de session, CSRF), un sidecar oauth2-proxy devant chaque service.
- **VII.3** [Autoriser selon le domaine](docs/securiser/autoriser/) : les
  rôles ne suffisent pas ; l'assuré voit ses dossiers, le gestionnaire son
  portefeuille, l'expert ses missions ; le plafond de délégation, règle
  métier et règle de sécurité ; une authentification récente pour changer
  l'IBAN de l'indemnité.
- **VII.4** [Traçabilité et audit](docs/securiser/tracer/) : qui a
  décidé quoi, quand, et sur quelle base ; un journal d'audit métier
  distinct des journaux techniques, écrit dans la transaction du geste ;
  une chaîne d'empreintes et une ancre, pour qu'on ne le réécrive pas sans
  le voir.
- **VII.5** [Les données personnelles](docs/securiser/donnees/) :
  l'inventaire d'une personne, contexte par contexte ; minimiser, puis
  sceller chaque donnée avec une clé par contrat ; l'effacement face à un
  journal d'événements qui ne se réécrit pas (crypto-shredding).
- **VII.6** [Les échanges entre services](docs/securiser/echanges/) :
  quatre attaques depuis le réseau des services ; un compte par service
  sur NATS, des droits par sujet ; des faits signés par Contrats et
  validés à l'entrée de Sinistres.
- **VII.7** [Le menu selon l'utilisateur](docs/securiser/menu/) : un menu
  masqué ne protège rien ; un service du menu, seul à lire le jeton, qui
  compose le menu selon le profil, l'anonyme compris ; des entrées dans une
  table, changées par migration, confrontées aux routes de l'application.

### Partie VIII — Déployer

- **VIII.1** [Les images](docs/deployer/images/) : ce qu'il y a dans une
  image, de l'image naïve à l'image distroless ; une image par service,
  sans configuration ; des images reproductibles, et un cache qui ment.
- **VIII.2** [Kubernetes](docs/deployer/kubernetes/) : les manifestes, les sondes et le
  sidecar dans le pod ; Kustomize, la configuration et les secrets ; Traefik,
  une seule adresse pour Keycloak, l'API des partenaires derrière ForwardAuth.
- **VIII.3** [Les dépendances dans le cluster](docs/deployer/dependances/) : des volumes
  persistants, deux comptes PostgreSQL par contexte, le coffre à part et ses
  sauvegardes qui expirent, les sessions du BFF partagées dans Valkey.
- **VIII.4** [Sécuriser le cluster](docs/deployer/securite/) : refuser tout
  puis ouvrir chaque flux, le port 8080 fermé ; Redpanda et NATS avec des
  comptes et des droits ; Pod Security, pas de jeton de l'API, les Secrets
  chiffrés dans etcd.
- **VIII.5** [L'observabilité](docs/deployer/observabilite/) : une trace de
  l'écran au règlement, à travers Redpanda et NATS ; ce que la trace ne doit
  pas dire, nettoyé dans le collecteur ; échantillonner à la racine.
- **VIII.6** [La livraison continue](docs/deployer/livraison/) : une chaîne
  qui teste et cherche les vulnérabilités à chaque poussée ; des images
  épinglées, décrites et signées ; Renovate pour les mises à jour.
- **VIII.7** [Faire évoluer le domaine](docs/deployer/evolution/) : la
  garantie dommages électriques et la vétusté ; une v2 des événements, le
  lecteur d'abord ; une migration qui ajoute, la pause avant l'arrêt, ce
  qui interrompt le service.
- **VIII.8** [La reprise après sinistre](docs/deployer/reprise/) :
  l'archivage des journaux de PostgreSQL et la restauration à un instant ;
  la perte mesurée quand le disque disparaît, les consommateurs à
  replacer ; le coffre restauré à part, les oublis rejoués.
- **VIII.9** [Tenir la charge](docs/deployer/charge/) : la tempête,
  des déclarations par milliers ; la chaîne d'audit scellée par lots,
  l'autoscaler, PgBouncer, et les limites à l'entrée.
- **VIII.10** [Du sidecar au maillage](docs/deployer/maillage/) : Istio
  ambient, le fil chiffré, une identité plutôt qu'une étiquette, le jeton
  au waypoint comparé à oauth2-proxy.
- **VIII.11** [Déployer depuis git](docs/deployer/gitops/) : Argo CD et
  une forge dans le cluster, les secrets scellés dans le dépôt, les images
  désignées par digest, signées et vérifiées par Kyverno.

### Annexes

- **A** [Glossaire DDD](docs/annexes/glossaire-ddd/) : les termes du DDD et de la sécurité, en français et en
  anglais.
- **B** [Glossaire de l'assurance](docs/annexes/glossaire-assurance/) : le vocabulaire métier du fil rouge.
- **C** [Aide-mémoire](docs/annexes/aide-memoire/) : la légende de l'Event Storming, les motifs tactiques,
  les relations de la carte des contextes.
- **D** [Personnaliser la mire de connexion Keycloak](docs/annexes/mire-keycloak/) :
  un thème aux couleurs de l'espace assuré, en clair et en sombre, en français.

## Licence

Le livre (textes, schémas, site, PDF) est sous licence [CC BY-NC-ND
4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.fr) ; le code des
exemples sous licence MIT. Détails dans
[`LICENSE.md`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/LICENSE.md).
