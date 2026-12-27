---
title: "A.3 Sécuriser et déployer"
weight: 3
---

# A.3 Sécuriser et déployer

Les termes des parties VII et VIII, et des derniers chapitres de la
partie V : protéger le domaine, prouver ce qui s'est passé, et faire
tourner les services dans un cluster.

## Les menaces, l'identité et les droits

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Modèle de menaces** | *threat model* | ce que le domaine a à perdre, qui pourrait le prendre, et par où ; écrit avant de choisir les protections | [VII.1](../../../securiser/menaces/) |
| **STRIDE** | *STRIDE* | une grille de six catégories de menaces : usurpation, altération, répudiation, divulgation, déni de service, élévation de privilège | [VII.1.1](../../../securiser/menaces/registre/) |
| **Sécurité dès la conception** | *security by design* | les exigences de sécurité écrites avec les autres exigences, et testées comme elles | [VII.1.3](../../../securiser/menaces/exigences/) |
| **Défense en profondeur** | *defense in depth* | plusieurs protections indépendantes, pour qu'une faille dans l'une ne suffise pas | [VII.1.3](../../../securiser/menaces/exigences/) |
| **OpenID Connect** | *OpenID Connect* (OIDC) | le protocole de connexion : le fournisseur d'identité (Keycloak) authentifie, et remet des jetons | [VII.2.1](../../../securiser/authentifier/connexion/) |
| **Jeton d'identité**, **jeton d'accès** | *ID token*, *access token* | qui s'est connecté, pour le client ; ce qu'il peut demander, pour les API | [VII.2.1](../../../securiser/authentifier/connexion/) |
| **PKCE** | *Proof Key for Code Exchange* | une preuve, liée à la demande de connexion, qui empêche d'utiliser un code d'autorisation intercepté | [VII.2.1](../../../securiser/authentifier/connexion/) |
| **Session côté serveur** | *token handler*, *BFF pattern* | le BFF garde les jetons ; le navigateur n'a qu'un cookie de session | [VII.2.2](../../../securiser/authentifier/session/) |
| **Sidecar** | *sidecar* | un conteneur à côté du service, dans le même pod : ici, oauth2-proxy, qui vérifie les jetons avant lui | [VII.2.3](../../../securiser/authentifier/sidecar/) |
| **Autorisation selon le domaine** | *domain-driven authorization* | le droit dépend de l'objet, pas seulement du rôle : un gestionnaire, sur son portefeuille | [VII.3](../../../securiser/autoriser/) |
| **Introuvable plutôt qu'interdit** | *404 instead of 403* | ne pas dire à un inconnu qu'un objet existe | [VII.3.1](../../../securiser/autoriser/roles/) |
| **Délégation** | *delegation* | agir au nom d'un autre, dans des limites ; les gestes sensibles en sont exclus | [VII.3.3](../../../securiser/autoriser/delegation/) |
| **Signature des faits** | *message signing* | le producteur signe chaque événement ; un consommateur rejette ce qui n'est pas signé par lui | [VII.6.3](../../../securiser/echanges/signer/) |

## L'audit, les données personnelles et la preuve

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Journal d'audit** | *audit log* | qui a fait ou tenté quel geste, sur quoi, quand, avec quelle décision ; gardé aussi longtemps que la loi le demande | [VII.4.2](../../../securiser/tracer/journal/) |
| **Chaîne d'empreintes** | *hash chain* | chaque entrée scelle la précédente : modifier, retirer ou insérer une entrée casse la chaîne | [VII.4.3](../../../securiser/tracer/chaine/) |
| **Ancre** | *anchor* | la tête de la chaîne publiée hors de la base, pour qu'une réécriture complète se voie | [VII.4.3](../../../securiser/tracer/chaine/) |
| **Donnée personnelle** | *personal data* | toute information sur une personne identifiée ou identifiable, directement ou par croisement | [VII.5.1](../../../securiser/donnees/ou/) |
| **Minimisation** | *data minimisation* | ne collecter et ne garder que ce dont la finalité a besoin | [VII.5.1](../../../securiser/donnees/ou/), [V.14.2](../../../backend/analyse/pseudonymes/) |
| **Sceller** | *envelope encryption* | chiffrer une donnée personnelle avec la clé de la personne, gardée dans le coffre | [VII.5.2](../../../securiser/donnees/chiffrer/) |
| **Coffre** | *key management service* (KMS) | le service qui garde les clés, avec ses propres droits : qui crée, qui lit, qui oublie | [VII.5.2](../../../securiser/donnees/chiffrer/) |
| **Effacement par la clé** | *crypto-shredding* | oublier la clé d'une personne rend illisibles toutes ses copies scellées, même dans un journal qu'on ne réécrit pas | [VII.5.3](../../../securiser/donnees/effacer/) |
| **Pseudonyme** | *pseudonym* | un identifiant stable qui ne dit pas à qui il se rapporte ; ici, un HMAC dérivé de la clé du coffre | [V.14.2](../../../backend/analyse/pseudonymes/) |
| **Quasi-identifiant** | *quasi-identifier* | une valeur qui ne nomme personne mais qui, croisée avec d'autres, désigne quelqu'un : la valeur exacte d'un bien | [V.14.2](../../../backend/analyse/pseudonymes/) |
| **Masquage des petites cases** | *small cell suppression* | ne pas publier une case de tableau qui compte trop peu de personnes | [V.14.2](../../../backend/analyse/pseudonymes/) |
| **Sceau**, **cachet électronique** | *electronic seal* | la signature d'une organisation sur l'empreinte d'un document : elle prouve l'origine et l'intégrité, pas la date | [V.13.2](../../../backend/documents/sceau/) |
| **Horodatage** | *trusted timestamp* (RFC 3161) | un tiers signe l'empreinte et l'heure qu'il lit à sa propre horloge : la date ne dépend plus du signataire | [V.13.2](../../../backend/documents/sceau/) |
| **Archive à valeur probante** | *evidential archive* | une archive dont on démontre l'intégrité, l'origine et la date à quelqu'un qui n'a aucune raison de nous croire | [V.13.3](../../../backend/documents/archive/) |

## Le cluster

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Image distroless** | *distroless image* | une image qui ne contient que le programme et ce qu'il appelle : pas de shell, pas de gestionnaire de paquets | [VIII.1.1](../../../deployer/images/contenu/) |
| **Image reproductible** | *reproducible build* | les mêmes sources donnent les mêmes octets, donc le même digest | [VIII.1.3](../../../deployer/images/reproductible/) |
| **Manifeste** | *manifest* | la description, en YAML, de ce que le cluster doit faire tourner | [VIII.2.1](../../../deployer/kubernetes/manifestes/) |
| **ConfigMap**, **Secret** | *ConfigMap*, *Secret* | la configuration d'un service, et ses valeurs sensibles, à part de son image | [VIII.2.2](../../../deployer/kubernetes/configuration/) |
| **Entrée** | *ingress* | le point par lequel les requêtes extérieures entrent dans le cluster ; ici, Traefik | [VIII.2.3](../../../deployer/kubernetes/entree/) |
| **Un compte par contexte** | *least privilege* | chaque service a son compte, avec les seuls droits dont il a besoin, sur sa seule base | [VIII.3.2](../../../deployer/dependances/comptes/) |
| **Politique réseau** | *NetworkPolicy* | qui peut parler à qui dans le cluster ; tout le reste est refusé | [VIII.4.1](../../../deployer/securite/reseau/) |
| **Maillage de services** | *service mesh* | une couche réseau, ici Istio, qui chiffre et authentifie les échanges entre services sans changer leur code | [VIII.10](../../../deployer/maillage/) |
| **TLS mutuel** | *mutual TLS* (mTLS) | les deux bouts d'une connexion prouvent leur identité par un certificat | [VIII.10.1](../../../deployer/maillage/chiffrer/) |
| **Identité de charge de travail** | *workload identity* (SPIFFE) | un nom vérifiable pour chaque service, porté par son certificat, plutôt qu'une adresse IP | [VIII.10.2](../../../deployer/maillage/identites/) |

## La livraison et l'exploitation

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Livraison continue** | *continuous delivery* | chaque modification vérifiée de bout en bout, et prête à partir en production | [VIII.6](../../../deployer/livraison/) |
| **Nomenclature logicielle** | *software bill of materials* (SBOM) | la liste de ce qu'une image contient, pour savoir ce qu'une faille touche | [VIII.6.2](../../../deployer/livraison/origine/) |
| **GitOps** | *GitOps* | le cluster suit le dépôt : ce qui est fusionné est déployé, et ce qui est déployé est dans le dépôt | [VIII.11.1](../../../deployer/gitops/argo/) |
| **Secret scellé** | *Sealed Secret* | un secret chiffré pour le cluster, qu'on peut donc ranger dans le dépôt | [VIII.11.2](../../../deployer/gitops/secrets/) |
| **Image signée** | *signed image* (cosign, Kyverno) | une image signée à la construction ; le cluster refuse celles qui ne le sont pas | [VIII.11.3](../../../deployer/gitops/signees/) |
| **Trace distribuée** | *distributed trace* (OpenTelemetry) | le chemin d'une requête à travers les services, étape par étape, avec ses durées | [VIII.5.1](../../../deployer/observabilite/trace/) |
| **Échantillonnage** | *sampling* | ne garder qu'une partie des traces, en gardant toutes celles qui comptent | [VIII.5.3](../../../deployer/observabilite/exploiter/) |
| **Restauration à un instant** | *point-in-time recovery* | revenir à l'état de la base juste avant une erreur, grâce à la sauvegarde et au journal des écritures | [VIII.8.1](../../../deployer/reprise/erreur/) |
| **Perte de données admise** | *recovery point objective* (RPO) | combien de données on accepte de perdre dans un sinistre, mesuré en temps | [VIII.8.2](../../../deployer/reprise/perte/) |
| **Mise à l'échelle automatique** | *horizontal pod autoscaling* | ajouter ou retirer des copies d'un service selon sa charge | [VIII.9.2](../../../deployer/charge/echelle/) |
| **Limitation de débit** | *rate limiting* | refuser au-delà d'un débit, avec une réponse 429, plutôt que tomber pour tout le monde | [VIII.9.3](../../../deployer/charge/limites/) |
