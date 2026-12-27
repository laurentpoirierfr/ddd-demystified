# DDD Demystified

Le Domain-Driven Design par une démarche complète, sur une compagnie
d'assurance fictive : explorer le métier en atelier (Event Storming), le
découper en contextes, le modéliser en Go, construire le backend, le BFF et le
frontend React, puis déployer dans Kubernetes.

Lire en ligne : <https://laurentpoirierfr.github.io/ddd-demystified/>
(le livre en PDF y est aussi).

## Construire

```bash
make serve      # prévisualisation sur http://localhost:1313/ddd-demystified/
make verifie    # construction, liens, numérotation, licence, exemples, historique
make pdf        # public/ddd-demystified.pdf (Docker ou Podman)
make exemples   # gofmt, go vet et go test sur les modules de go.work
make ihm        # tout le système et l'espace assuré, sur http://127.0.0.1:18145/contrats/H-1042
```

Hugo extended et Go sont nécessaires ; le thème
[hugo-book](https://github.com/alex-shpak/hugo-book) est un module Hugo.

## Démonstrations

Chaque chapitre a une démonstration reproductible : un `demo.sh` dans le
dossier de la page, dont la sortie est recopiée dans `resultats.txt`.

| Chapitre | Script | Ce qu'il démontre | Prérequis |
|---|---|---|---|
| I.1.1 | `content/docs/comprendre/pourquoi-ddd/complexite/demo.sh` | le même sinistre calculé par trois programmes d'un modèle anémique | Go |
| I.1.2 | `content/docs/comprendre/pourquoi-ddd/apports/demo.sh` | le même sinistre avec un modèle du domaine, et ses tests | Go |
| I.1.3 | `content/docs/comprendre/pourquoi-ddd/couts/demo.sh` | le nombre de lignes des deux modèles | awk |
| I.2.2 | `content/docs/comprendre/assurance/sinistre/demo.sh` | le décompte d'une indemnité, avec et sans règle proportionnelle | Go |
| I.2.3 | `content/docs/comprendre/assurance/vocabulaire/demo.sh` | les quatre dates d'un sinistre et les décisions qu'elles changent | Go |
| I.3.3 | `content/docs/comprendre/demarche/outils/demo.sh` | les versions des outils sur la machine de l'auteur | — |
| II.1.1 | `content/docs/explorer/vue-ensemble/atelier/demo.sh` | la légende de l'Event Storming, dessinée et vérifiée | Go |
| II.1.2 | `content/docs/explorer/vue-ensemble/ligne-temps/demo.sh` | le premier jet refusé, puis le mur de la vue d'ensemble | Go |
| II.1.3 | `content/docs/explorer/vue-ensemble/lecture/demo.sh` | les phases et les points chauds du mur | Go |
| II.2.1 | `content/docs/explorer/processus/grammaire/demo.sh` | un morceau de processus refusé, puis corrigé | Go |
| II.2.2 | `content/docs/explorer/processus/declaration/demo.sh` | le processus de déclaration de sinistre | Go |
| II.2.3 | `content/docs/explorer/processus/regles/demo.sh` | les politiques, lectures et points chauds du processus | Go |
| II.3.1 | `content/docs/explorer/conception/agregats/demo.sh` | un premier jet refusé, puis le processus avec ses agrégats | Go |
| II.3.2 | `content/docs/explorer/conception/invariants/demo.sh` | les agrégats et leurs invariants | Go |
| II.3.3 | `content/docs/explorer/conception/frontieres/demo.sh` | les passages d'un agrégat à l'autre | Go |
| II.4.1 | `content/docs/explorer/recits-exemples/recit/demo.sh` | le récit de la déclaration par téléphone | Go |
| II.4.2 | `content/docs/explorer/recits-exemples/carte/demo.sh` | la carte d'exemples de la règle d'expertise | Go |
| II.4.3 | `content/docs/explorer/recits-exemples/tests/demo.sh` | les exemples joués contre deux versions de la règle, puis go test | Go |
| II.5.1 | `content/docs/explorer/langage/sens/demo.sh` | le glossaire et ses homonymes | Go |
| II.5.2 | `content/docs/explorer/langage/glossaire/demo.sh` | les termes du contexte des sinistres | Go |
| II.5.3 | `content/docs/explorer/langage/code/demo.sh` | le langage du glossaire dans le code, l'API et l'écran | Go |
| III.1.2 | `content/docs/decouper/sous-domaines/types/demo.sh` | les sous-domaines classés, et leur carte | Go |
| III.1.3 | `content/docs/decouper/sous-domaines/investir/demo.sh` | la stratégie par sous-domaine | Go |
| III.2.1 | `content/docs/decouper/contextes/unique/demo.sh` | les champs du contrat unique utilisés par chaque métier | Go |
| III.2.2 | `content/docs/decouper/contextes/delimite/demo.sh` | le modèle unique et les modèles par contexte | Go |
| III.2.3 | `content/docs/decouper/contextes/frontieres/demo.sh` | la part de champs communs entre deux métiers | Go |
| III.3.1 | `content/docs/decouper/carte/motifs/demo.sh` | une carte fautive, refusée par le programme | Go |
| III.3.2 | `content/docs/decouper/carte/compagnie/demo.sh` | la carte des contextes de la compagnie | Go |
| III.3.3 | `content/docs/decouper/carte/impact/demo.sh` | ce que touche un changement de modèle | Go |
| III.4.1 | `content/docs/decouper/equipes/conway/demo.sh` | les équipes mobilisées par chaque changement, selon l'organisation | Go |
| III.4.2 | `content/docs/decouper/equipes/topologies/demo.sh` | les relations de la carte, devenues relations entre équipes | Go |
| III.4.3 | `content/docs/decouper/equipes/proprietaire/demo.sh` | une organisation fautive, refusée par le programme | Go |
| III.5.1 | `content/docs/decouper/anticorruption/historique/demo.sh` | l'export du système historique, tel quel | Go |
| III.5.2 | `content/docs/decouper/anticorruption/traduction/demo.sh` | la traduction de l'export en contrats | Go |
| III.5.3 | `content/docs/decouper/anticorruption/evolution/demo.sh` | les tests de la couche, et un export qui change | Go |
| III.6.1 | `content/docs/decouper/etrangleur/aiguillage/demo.sh` | l'aiguillage, et la reprise des contrats de l'export un par un | Go |
| III.6.2 | `content/docs/decouper/etrangleur/ecriture/demo.sh` | dix mille avenants simulés : la double écriture comparée au propriétaire unique | Go |
| III.6.3 | `content/docs/decouper/etrangleur/retour/demo.sh` | les tests de l'aiguillage, le retour arrière avec et sans synchronisation, une correction dans l'ancien système | Go |
| IV.1.1 | `content/docs/modeliser/objets-valeurs/primitifs/demo.sh` | la règle d'indemnité en types primitifs, et en objets-valeurs | Go |
| IV.1.2 | `content/docs/modeliser/objets-valeurs/construction/demo.sh` | construire, comparer et répartir des objets-valeurs | Go |
| IV.1.3 | `content/docs/modeliser/objets-valeurs/franchise/demo.sh` | la franchise fixe et la franchise proportionnelle | Go |
| IV.2.1 | `content/docs/modeliser/agregats/entites/demo.sh` | identité d'une entité, égalité d'un objet-valeur | Go |
| IV.2.2 | `content/docs/modeliser/agregats/racine/demo.sh` | un contrat sans racine, une racine qui fuit, et la racine | Go |
| IV.2.3 | `content/docs/modeliser/agregats/taille/demo.sh` | un grand agrégat ou trois petits, sur une année simulée | Go |
| IV.3.1 | `content/docs/modeliser/concurrence/simultanes/demo.sh` | deux modifications simultanées, sans verrou | Go, PostgreSQL 18 |
| IV.3.2 | `content/docs/modeliser/concurrence/verrou/demo.sh` | le verrou optimiste, le conflit et la reprise | Go, PostgreSQL 18 |
| IV.3.3 | `content/docs/modeliser/concurrence/migrations/demo.sh` | les migrations du schéma, et le code sqlc à jour | Go, PostgreSQL 18, sqlc |
| IV.4.1 | `content/docs/modeliser/evenements/passe/demo.sh` | les événements produits par une suite de commandes | Go |
| IV.4.2 | `content/docs/modeliser/evenements/contenu/demo.sh` | un événement dans son enveloppe ; événements maigres ou riches | Go |
| IV.4.3 | `content/docs/modeliser/evenements/publication/demo.sh` | trois façons de publier, avec des pannes | Go |
| IV.5.1 | `content/docs/modeliser/regles/tarification/demo.sh` | la prime de cinq prospects, et ses dépendances | Go |
| IV.5.2 | `content/docs/modeliser/regles/specifications/demo.sh` | une spécification pour valider, expliquer et sélectionner | Go |
| IV.5.3 | `content/docs/modeliser/regles/politiques/demo.sh` | le barème selon la date, une politique réactive, et les tests | Go |
| IV.6.1 | `content/docs/modeliser/temps/dates/demo.sh` | trois façons de garder un plafond, face à un avenant rétroactif | Go |
| IV.6.2 | `content/docs/modeliser/temps/retroactif/demo.sh` | le dossier réglé avant l'avenant rétroactif, et son complément | Go |
| IV.6.3 | `content/docs/modeliser/temps/bitemporel/demo.sh` | l'historique bitemporel, ses lignes et ses lectures | Go |
| V.1.1 | `content/docs/backend/hexagonale/couches/demo.sh` | les couches du service Contrats et leur règle de dépendance | Go |
| V.1.2 | `content/docs/backend/hexagonale/ports/demo.sh` | une suite de contrat, en mémoire et sur PostgreSQL | Go, Testcontainers |
| V.1.3 | `content/docs/backend/hexagonale/cas-d-usage/demo.sh` | domaine, cas d'usage et API testés sans base ni broker | Go |
| V.2.1 | `content/docs/backend/persistance/depot/demo.sh` | une commande vue de PostgreSQL, et une liste sans N+1 | Go, Testcontainers |
| V.2.2 | `content/docs/backend/persistance/sqlc/demo.sh` | migrations, code généré par sqlc, requêtes fautives à la génération | Go, sqlc en conteneur, Testcontainers |
| V.2.3 | `content/docs/backend/persistance/transaction/demo.sh` | huit conseillers sur un même contrat, ou chacun le sien | Go, Testcontainers |
| V.3.1 | `content/docs/backend/api/commandes/demo.sh` | chaque route de l'API et l'événement qu'elle produit | Go |
| V.3.2 | `content/docs/backend/api/openapi/demo.sh` | le contrat OpenAPI généré, et un champ renommé | Go |
| V.3.3 | `content/docs/backend/api/erreurs/demo.sh` | les refus vus du client, et le dialogue de l'ETag | Go |
| V.4.1 | `content/docs/backend/integration/publier/demo.sh` | Contrats publie dans le journal, Sinistres suit ; Redpanda arrêté, l'outbox garde les événements | Go, PostgreSQL 18, Redpanda 25.2, curl, jq |
| V.4.2 | `content/docs/backend/integration/consommer/demo.sh` | la vue locale de Sinistres, ce qu'il fait sans Contrats, et la vue reconstruite en relisant le journal | Go, PostgreSQL 18, Redpanda 25.2, curl, jq |
| V.4.3 | `content/docs/backend/integration/idempotence/demo.sh` | doublons, événements inconnus, et l'ordre des relivraisons | Go, Testcontainers |
| V.5.1 | `content/docs/backend/indemnisation/saga/demo.sh` | la saga sur le système complet : règlement, refus, compte clos, Indemnisation arrêtée | Go, PostgreSQL 18, Redpanda 25.2, NATS 2.12, curl, jq |
| V.5.2 | `content/docs/backend/indemnisation/compensations/demo.sh` | la résiliation rétroactive, cinq dossiers à cinq étapes | Go, Testcontainers |
| V.5.3 | `content/docs/backend/indemnisation/delais/demo.sh` | les échéances avec une horloge manuelle, le worker arrêté, deux workers | Go, Testcontainers |
| V.6.1 | `content/docs/backend/cqrs/lecture/demo.sh` | six mois de sinistres ; le tableau lu dans le modèle d'écriture et dans le modèle de lecture | Go, Testcontainers |
| V.6.2 | `content/docs/backend/cqrs/projection/demo.sh` | la projection sur le système complet : retard, worker arrêté, journal relu | Go, PostgreSQL 18, Redpanda 25.2, NATS 2.12, curl, jq |
| V.6.3 | `content/docs/backend/cqrs/reconstruire/demo.sh` | une projection nouvelle sur le passé, le tableau reconstruit | Go, Testcontainers |
| V.7.1 | `content/docs/backend/tests/scenarios/demo.sh` | les règles du dossier en given-when-then, et quatre erreurs glissées par `-overlay` | Go |
| V.7.2 | `content/docs/backend/tests/service/demo.sh` | le contrat des ports et les scénarios du service, en mémoire et sur PostgreSQL ; l'ancien faux | Go, Testcontainers |
| V.7.3 | `content/docs/backend/tests/bout-en-bout/demo.sh` | tous les tests par niveau ; le relais du journal oublié, vu du seul test de bout en bout | Go, jq, Testcontainers |
| V.8.1 | `content/docs/backend/avenants/dates/demo.sh` | l'avenant rétroactif dans l'agrégat, un changement et non une valeur, les refus | Go |
| V.8.2 | `content/docs/backend/avenants/base/demo.sh` | les versions en base, la lecture bitemporelle en SQL, la contrainte d'exclusion, le compte des requêtes | Go, Testcontainers |
| V.8.3 | `content/docs/backend/avenants/couverture/demo.sh` | la suspension et la couverture à une date par l'API ; ce que Sinistres fait des faits nouveaux | Go |
| V.9.1 | `content/docs/backend/tarif/regles/demo.sh` | la règle du chapitre IV.5 dans le service, la grille choisie à deux dates, le calcul ligne à ligne, les refus | Go |
| V.9.2 | `content/docs/backend/tarif/grilles/demo.sh` | une grille corrigée par une nouvelle version, le devis refait à l'identique, les grilles immuables en base | Go, Testcontainers |
| V.9.3 | `content/docs/backend/tarif/devis/demo.sh` | le devis sans compte par l'API, son explication, les grilles réservées aux gestionnaires | Go |
| V.10.1 | `content/docs/backend/tests-contrat/angle-mort/demo.sh` | un renommage dans Contrats que les tests des deux côtés laissent passer, et le plafond lu à zéro | Go, copie jetable |
| V.10.2 | `content/docs/backend/tests-contrat/attentes/demo.sh` | les attentes de Sinistres déduites de son décodeur, les champs publiés non lus, un champ lu en plus | Go, jq, copie jetable |
| V.10.3 | `content/docs/backend/tests-contrat/verification/demo.sh` | Contrats confronte ses messages aux attentes ; cinq changements et leur verdict | Go, copie jetable |
| V.11.1 | `content/docs/backend/event-sourcing/etat/demo.sh` | le dossier de Mme Martin rangé par son état puis par ses faits, et les questions du médiateur | Go, Testcontainers |
| V.11.2 | `content/docs/backend/event-sourcing/rejouer/demo.sh` | six mois de sinistres rangés des deux façons et comparés, deux écritures concurrentes, un fait qu'on voudrait corriger | Go, Testcontainers |
| V.11.3 | `content/docs/backend/event-sourcing/prix/demo.sh` | la lecture selon le nombre de faits, la projection refaite, les formes d'un fait, l'IBAN effacé | Go, Testcontainers |
| V.12.1 | `content/docs/backend/encaissement/appels/demo.sh` | l'échéancier et ses centimes, deux mille échéanciers appelés par lots, la base perdue en route, deux émissions en même temps | Go, Testcontainers |
| V.12.2 | `content/docs/backend/encaissement/prestataire/demo.sh` | la réponse du prestataire perdue, avec et sans clé d'idempotence, le relevé traduit | Go, Testcontainers |
| V.12.3 | `content/docs/backend/encaissement/impayes/demo.sh` | les relevés rapprochés, ce qui manque, la représentation, la mise en demeure, la suspension | Go, Testcontainers |
| V.13.1 | `content/docs/backend/documents/attestation/demo.sh` | l'attestation de Mme Martin remise le 15/03, refaite en septembre, avec un autre modèle, et retrouvée dans l'archive | Go, Testcontainers |
| V.13.2 | `content/docs/backend/documents/sceau/demo.sh` | le sceau, un PDF retouché, la clé qui change, la clé volée qui antidate | Go, Testcontainers |
| V.13.3 | `content/docs/backend/documents/archive/demo.sh` | l'archive et le journal d'audit, ce que la base refuse, l'effacement, la fausse attestation, l'administrateur | Go, Testcontainers |
| V.14.1 | `content/docs/backend/analyse/entrepot/demo.sh` | deux ans de journaux chargés dans l'entrepôt, la sinistralité de 2026, une seconde livraison, les vrais messages de Contrats | Go, Testcontainers |
| V.14.2 | `content/docs/backend/analyse/pseudonymes/demo.sh` | les empreintes des numéros retrouvées, le pseudonyme du coffre, la valeur exacte qui identifie, les petites cases masquées | Go, Testcontainers |
| V.14.3 | `content/docs/backend/analyse/oubli/demo.sh` | la clé de H-1042 oubliée, l'entrepôt inchangé, puis reconstruit depuis les journaux | Go, Testcontainers |
| VI.1.1 | `content/docs/interface/bff/passerelle/demo.sh` | six gestes devant un BFF qui relaie tout, puis devant celui de l'espace assuré | Go, curl, jq, Docker |
| VI.1.2 | `content/docs/interface/bff/composition/demo.sh` | l'écran « mon contrat » en une requête, ses durées, puis Sinistres et Contrats arrêtés | Go, curl, jq, Docker |
| VI.1.3 | `content/docs/interface/bff/traduire/demo.sh` | les champs écartés, les refus du métier relayés, les dépendances du BFF | Go, curl, jq, Docker |
| VI.2.1 | `content/docs/interface/frontend/taches/demo.sh` | un parcours dans Chromium (Puppeteer) : les requêtes, les opérations atteintes, un vol déclaré puis refusé | Go, curl, jq, Docker |
| VI.2.2 | `content/docs/interface/frontend/suivi/demo.sh` | un dossier réglé pendant que l'onglet est ouvert : ce que l'écran montre, et quand il recharge | Go, curl, Docker |
| VI.2.3 | `content/docs/interface/frontend/une-fois/demo.sh` | la même déclaration deux fois, sans puis avec clé d'idempotence ; double clic et réponse perdue dans Chromium | Go, curl, jq, Docker, Testcontainers |
| VI.3.1 | `content/docs/interface/langage/contrat/demo.sh` | la chaîne code du BFF → OpenAPI → types TypeScript ; un champ renommé, arrêté par le test du contrat puis par tsc | Go, Python 3, rsync, Docker |
| VI.3.2 | `content/docs/interface/langage/publie/demo.sh` | un état ajouté par Sinistres : le test du langage publié dans le BFF, puis tsc sur la table des états | Go, Python 3, rsync, Docker |
| VI.3.3 | `content/docs/interface/langage/refus/demo.sh` | les refus de Sinistres typés et rattachés à leur champ, jusqu'au formulaire dans Chromium | Go, curl, jq, Docker |
| VI.4.1 | `content/docs/interface/tests/composants/demo.sh` | les 18 tests de composants (Vitest), puis un champ renommé dans le contrat : l'écran et le faux BFF cessent de compiler | Go, Python 3, rsync, Docker |
| VI.4.2 | `content/docs/interface/tests/parcours/demo.sh` | trois parcours Playwright devant le système complet | Go, curl, Docker |
| VI.4.3 | `content/docs/interface/tests/pyramide/demo.sh` | six bogues injectés, quatre niveaux de tests : qui attrape quoi (une dizaine de minutes) | Go, jq, rsync, Python 3, Docker |
| VII.1.1 | `content/docs/securiser/menaces/registre/demo.sh` | le registre des menaces par contexte, STRIDE et exigence ; une opération publiée sans entrée fait échouer son test | Go, rsync, Python 3 |
| VII.1.2 | `content/docs/securiser/menaces/systeme/demo.sh` | la fraude jouée sur le système sans identité : depuis Internet, depuis le réseau, et ce que le domaine refuse déjà | Go, curl, jq, Docker |
| VII.1.3 | `content/docs/securiser/menaces/exigences/demo.sh` | les sept exigences, et qui doit pouvoir faire quoi selon le registre | Go |
| VII.2.1 | `content/docs/securiser/authentifier/connexion/demo.sh` | Keycloak et le realm assurance ; la connexion de Mme Martin dans Chromium, page par page ; le contenu des jetons | Go, curl, jq, Docker |
| VII.2.2 | `content/docs/securiser/authentifier/session/demo.sh` | le BFF garde les jetons : 401 sans session, ce que détient le navigateur, une page piégée, la déconnexion | Go, curl, jq, Python 3, Docker |
| VII.2.3 | `content/docs/securiser/authentifier/sidecar/demo.sh` | oauth2-proxy devant Sinistres : jetons refusés, identité transmise, ce qu'il ne fait pas, son coût | Go, curl, jq, Python 3, Docker |
| VII.3.1 | `content/docs/securiser/autoriser/roles/demo.sh` | la politique d'accès de Sinistres : la matrice des décisions, face aux seuls rôles | Go |
| VII.3.2 | `content/docs/securiser/autoriser/decider/demo.sh` | le dossier de Mme Martin rejoué par chaque personne du realm : 403, 404, la mission de l'expert, le port du service | Go, curl, jq, Python 3, Docker |
| VII.3.3 | `content/docs/securiser/autoriser/delegation/demo.sh` | le plafond de délégation dans Contrats ; changer l'IBAN après avoir ressaisi son mot de passe, dans Chromium | Go, curl, jq, Python 3, Docker |
| VII.4.1 | `content/docs/securiser/tracer/qui/demo.sh` | ce que gardent le fait publié, l'historique, le journal de l'API et celui du sidecar | Go, curl, jq, Python 3, Docker |
| VII.4.2 | `content/docs/securiser/tracer/journal/demo.sh` | le journal d'audit de Contrats et de Sinistres, refus compris | Go, curl, jq, Python 3, Docker |
| VII.4.3 | `content/docs/securiser/tracer/chaine/demo.sh` | le déclencheur, la chaîne rompue, la chaîne recalculée et l'ancre | Go, curl, jq, Python 3, Docker |
| VII.5.1 | `content/docs/securiser/donnees/ou/demo.sh` | l'inventaire des données de Mme Martin, lieu par lieu | Go, curl, jq, Python 3, Docker |
| VII.5.2 | `content/docs/securiser/donnees/chiffrer/demo.sh` | le même inventaire avec le coffre ; ce que lisent les services, ce que livre une sauvegarde | Go, curl, jq, Python 3, Docker |
| VII.5.3 | `content/docs/securiser/donnees/effacer/demo.sh` | l'oubli de Mme Martin : la clé détruite, le journal intact, le métier lisible | Go, curl, jq, Python 3, Docker |
| VII.6.1 | `content/docs/securiser/echanges/qui/demo.sh` | quatre attaques depuis le réseau des services : API sans sidecar, faux contrat, écoute, faux virement | Go, curl, jq, Python 3, Docker |
| VII.6.2 | `content/docs/securiser/echanges/bus/demo.sh` | un compte par service sur NATS : écoute et virement refusés | Go, curl, jq, Python 3, Docker |
| VII.6.3 | `content/docs/securiser/echanges/signer/demo.sh` | des faits signés : le faux contrat et la copie modifiée partent en DLQ | Go, curl, jq, Python 3, Docker |
| VII.7.1 | `content/docs/securiser/menu/masque/demo.sh` | le menu de chaque profil, et ce que les services répondent aux gestes qu'il ne montre pas | Go, curl, jq, Docker |
| VII.7.2 | `content/docs/securiser/menu/service/demo.sh` | le service du menu : sa table, le menu de chaque profil, les jetons refusés, le navigateur | Go, curl, jq, Docker |
| VII.7.3 | `content/docs/securiser/menu/juste/demo.sh` | l'historique du menu, une entrée sans route repérée par le test, un rôle retiré | Go, curl, jq, Docker |
| VIII.1.1 | `content/docs/deployer/images/contenu/demo.sh` | l'image naïve et l'image du livre : taille, contenu, vulnérabilités (Trivy) | Podman, jq, réseau |
| VIII.1.2 | `content/docs/deployer/images/services/demo.sh` | les sept images, la configuration par l'environnement, le chargement dans minikube | Podman, Go, jq, minikube |
| VIII.1.3 | `content/docs/deployer/images/reproductible/demo.sh` | deux constructions sans et avec horodatage, les images de base, le piège du cache de modules | Podman, Go, réseau |
| VIII.2.1 | `content/docs/deployer/kubernetes/manifestes/demo.sh` | les déploiements, le sidecar dans le pod, un pod supprimé, PostgreSQL arrêté, l'utilisateur par son nom | Podman, Go, kubectl, helm, minikube, jq |
| VIII.2.2 | `content/docs/deployer/kubernetes/configuration/demo.sh` | ce que produit Kustomize, des noms tirés du contenu, les secrets hors du dépôt | Podman, Go, kubectl, helm, minikube, jq |
| VIII.2.3 | `content/docs/deployer/kubernetes/entree/demo.sh` | une adresse pour Keycloak, les routes de Traefik, ForwardAuth, le parcours de Mme Martin | Podman, Go, kubectl, helm, minikube, jq, réseau |
| VIII.3.1 | `content/docs/deployer/dependances/durables/demo.sh` | les volumes, un contrat souscrit, tous les pods des dépendances recréés | Podman, Go, kubectl, helm, minikube, jq |
| VIII.3.2 | `content/docs/deployer/dependances/comptes/demo.sh` | ce que le compte de chaque service peut et ne peut pas faire, les sauvegardes du coffre qui expirent | Podman, Go, kubectl, helm, minikube, jq |
| VIII.3.3 | `content/docs/deployer/dependances/sessions/demo.sh` | deux copies du BFF, une copie supprimée en pleine session, ce que Valkey garde | Podman, Go, kubectl, helm, minikube, jq, réseau |
| VIII.4.1 | `content/docs/deployer/securite/reseau/demo.sh` | depuis le menu, le BFF et un pod imposteur : ce qui est joignable sans puis avec les politiques réseau | Podman, Go, kubectl, helm, minikube, jq |
| VIII.4.2 | `content/docs/deployer/securite/bus/demo.sh` | les refus de Redpanda et de NATS, puis un sinistre réglé de bout en bout | Podman, Go, kubectl, helm, minikube, jq, curl |
| VIII.4.3 | `content/docs/deployer/securite/pods/demo.sh` | Pod Security, les jetons de l'API, les Secrets chiffrés dans etcd | Podman, Go, kubectl, helm, minikube, jq |
| VIII.5.1 | `content/docs/deployer/observabilite/trace/demo.sh` | la trace d'une déclaration depuis l'écran et celle d'une expertise jusqu'au règlement, leurs journaux | Podman, Go, kubectl, helm, minikube, jq, curl, Python 3, réseau |
| VIII.5.2 | `content/docs/deployer/observabilite/personnes/demo.sh` | un span piégé nettoyé par le collecteur, la fouille des traces réelles | Podman, Go, kubectl, helm, minikube, jq, curl |
| VIII.5.3 | `content/docs/deployer/observabilite/exploiter/demo.sh` | l'échantillonnage décidé à la racine, ce que coûte une trace | Podman, Go, kubectl, helm, minikube, jq, curl |
| VIII.6.1 | `content/docs/deployer/livraison/chaine/demo.sh` | govulncheck avec le Go du poste puis celui de go.work, les sept images analysées (govulncheck en mode binaire, Trivy) | Podman, Go, govulncheck, jq |
| VIII.6.2 | `content/docs/deployer/livraison/origine/demo.sh` | un registre local, la nomenclature (syft), la signature et l'attestation (cosign), deux fraudes refusées | Podman, jq, curl |
| VIII.6.3 | `content/docs/deployer/livraison/mises-a-jour/demo.sh` | Renovate en mode recherche : ce qu'il surveille et ce qu'il proposerait | Podman, jq |
| VIII.7.1 | `content/docs/deployer/evolution/garantie/demo.sh` | la garantie dommages électriques refusée par la 1.0.0, puis Sinistres et Contrats en 1.1.0 : souscription, déclaration, expertise avec vétusté | Podman, Go, kubectl, minikube, jq, curl |
| VIII.7.2 | `content/docs/deployer/evolution/versions/demo.sh` | le mauvais ordre : l'événement v2 refusé par Sinistres 1.0.0, rangé dans la DLQ, rejoué | Podman, Go, kubectl, minikube, jq, curl |
| VIII.7.3 | `content/docs/deployer/evolution/migration/demo.sh` | le déploiement sous charge, la pause avant l'arrêt, le retour arrière, un renommage, un ancien pod qui réécrit | Podman, Go, kubectl, minikube, jq, curl |
| VIII.8.1 | `content/docs/deployer/reprise/erreur/demo.sh` | un DELETE sans la bonne condition, réparé par une restauration à un instant, à côté de l'instance qui tourne | Podman, kubectl, minikube, jq, curl |
| VIII.8.2 | `content/docs/deployer/reprise/perte/demo.sh` | le disque perdu pendant des souscriptions : la perte mesurée, ce que le journal et Sinistres en savent | Podman, kubectl, minikube, jq, curl |
| VIII.8.3 | `content/docs/deployer/reprise/coffre/demo.sh` | le coffre restauré depuis sa sauvegarde de la nuit : la clé oubliée revient, la clé récente manque, les oublis rejoués | Podman, kubectl, minikube, jq, curl |
| VIII.9.1 | `content/docs/deployer/charge/mesure/demo.sh` | la tempête de déclarations, palier par palier, contre Sinistres 1.1.0 : le plateau du débit et le verrou de la chaîne d'audit | Podman, kubectl, minikube, k6, jq, curl |
| VIII.9.2 | `content/docs/deployer/charge/echelle/demo.sh` | la chaîne scellée par lots, l'autoscaler, le BFF qui tombe, les connexions épuisées, PgBouncer | Podman, kubectl, minikube, k6, jq, curl |
| VIII.9.3 | `content/docs/deployer/charge/limites/demo.sh` | la limite par session, le plafond d'appels en cours au-delà de la capacité, le budget de perturbation | Podman, kubectl, minikube, k6, jq, curl |
| VIII.10.1 | `content/docs/deployer/maillage/chiffrer/demo.sh` | le parcours de Mme Martin écouté sur le nœud, hors du maillage puis dans le maillage ambient ; les identités | Podman, kubectl, minikube, Helm, Istio, tcpdump, curl |
| VIII.10.2 | `content/docs/deployer/maillage/identites/demo.sh` | l'imposteur hors du maillage, dans le maillage sans politique, puis avec les politiques par identité ; un sinistre jusqu'au règlement | Podman, kubectl, minikube, Helm, Istio, curl, jq |
| VIII.10.3 | `content/docs/deployer/maillage/jetons/demo.sh` | le jeton vérifié par un waypoint et par oauth2-proxy, les mêmes appels par les deux chemins ; la mémoire de chacun | Podman, kubectl, minikube, Helm, Istio, curl, jq |
| VIII.11.1 | `content/docs/deployer/gitops/argo/demo.sh` | Argo CD déploie depuis la forge : sans les secrets, avec les Secrets à la main, un commit, un kubectl scale défait, un mauvais commit et son revert | Podman, kubectl, minikube, Gitea, Argo CD, git, curl, jq |
| VIII.11.2 | `content/docs/deployer/gitops/secrets/demo.sh` | les Secrets scellés dans le dépôt, le realm sans secrets, un fichier recopié refusé, la clé du contrôleur perdue puis restaurée | Podman, kubectl, minikube, Gitea, Argo CD, kubeseal, git, jq |
| VIII.11.3 | `content/docs/deployer/gitops/signees/demo.sh` | les sept images poussées dans le registre et signées, désignées par digest ; une image non signée et une image par tag refusées par Kyverno | Podman, kubectl, minikube, Gitea, Argo CD, cosign, Kyverno, git, jq |
| B.3 | `content/docs/annexes/glossaire-assurance/contextes/demo.sh` | le glossaire vivant du dépôt, publié contexte par contexte | Go |
| C.3 | `content/docs/annexes/aide-memoire/carte/demo.sh` | la carte des contextes de la compagnie, vérifiée | Go |
| D.3 | `content/docs/annexes/mire-keycloak/avant-apres/demo.sh` | la mire de Keycloak avant et après le thème de l'espace assuré, en clair et en sombre | curl, jq, Docker |

## Soutenir

Ce livre est gratuit. S'il vous a été utile, vous pouvez offrir un café à
l'auteur : <https://buymeacoffee.com/laurentpoirierfr>.

<a href="https://buymeacoffee.com/laurentpoirierfr"><img src="static/soutenir/bmc_qr.png" alt="QR code vers buymeacoffee.com/laurentpoirierfr" width="160"></a>

## Licence

Le livre est sous licence CC BY-NC-ND 4.0, le code sous licence MIT : voir
[`LICENSE.md`](LICENSE.md).
