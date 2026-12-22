---
title: "VII. Sécuriser"
bookCollapseSection: true
weight: 7
---

# Partie VII — Sécuriser

La sécurité comme partie du domaine : menaces, authentification, autorisations
métier, traçabilité des décisions, données personnelles, échanges entre
services.

1. **VII.1** [Menaces et exigences](menaces/) : ce que le domaine a à
   perdre, un registre des menaces versionné et testé, la fraude jouée sur
   le système des parties V et VI, sept exigences et l'architecture cible.
2. **VII.2** [Authentifier](authentifier/) : Keycloak et OpenID Connect,
   le BFF qui garde les jetons derrière un cookie de session, et un sidecar
   oauth2-proxy qui vérifie le jeton devant chaque service.
3. **VII.3** [Autoriser selon le domaine](autoriser/) : une politique
   d'accès dans le domaine de chaque contexte, refusé ou introuvable, le
   plafond de délégation, et une authentification récente pour changer
   l'IBAN de l'indemnité.
4. **VII.4** [Traçabilité et audit](tracer/) : un journal d'audit métier
   dans Contrats et Sinistres, écrit dans la transaction du geste, refus
   compris, et chaîné pour qu'on ne le réécrive pas sans le voir.
5. **VII.5** [Les données personnelles](donnees/) : l'inventaire des
   données d'une assurée, puis une clé par contrat dans un coffre, qui
   scelle ses données dans les événements et dans Sinistres, et les efface
   toutes en étant oubliée.
6. **VII.6** [Les échanges entre services](echanges/) : un compte par
   service sur NATS, des événements signés par Contrats et validés à
   l'entrée de Sinistres ; l'appel direct à l'API, laissé au déploiement.
7. **VII.7** [Le menu selon l'utilisateur](menu/) : un service du menu,
   seul à lire le jeton, qui rend à chacun ses entrées, l'anonyme compris ;
   un menu masqué ne protège rien, et chaque service revérifie.

*Les chapitres suivants sont en cours de rédaction : voir la table des
matières prévue dans la [préface](../../).*
