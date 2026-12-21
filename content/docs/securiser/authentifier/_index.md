---
title: "VII.2 Authentifier"
bookCollapseSection: true
weight: 2
---

# Chapitre VII.2 — Authentifier

Le chapitre VII.1 a joué la fraude sur le système des parties V et VI :
sans identité nulle part, un inconnu lisait la liste des assurés, déclarait
chez Mme Martin avec son propre IBAN, puis expertisait lui-même son dossier.
L'exigence E1 en couvre 11 menaces sur 26 : **authentifier chaque
personne**.

Ce chapitre la met en œuvre selon l'architecture cible de VII.1.3 :
Keycloak connaît les personnes ; le BFF les connecte par OpenID Connect et
garde leurs jetons ; un sidecar oauth2-proxy, devant chaque service, vérifie
le jeton de chaque appel. Les services eux-mêmes n'ont pas changé d'une
ligne.

## Le fil rouge : Mme Martin se connecte

Mme Martin ouvre son espace, se connecte, déclare un dégât des eaux, se
déconnecte. Entre-temps, le fraudeur de VII.1 revient : depuis Internet,
depuis une page piégée, puis depuis le réseau de la compagnie, avec un jeton
altéré, un jeton d'une autre application, et enfin un vrai jeton.

| Situation | Ce qui peut mal tourner |
|---|---|
| Mme Martin se connecte | son mot de passe passe par l'espace assuré ; un jeton fuit dans l'adresse |
| L'écran garde les jetons | une faille de script dans la page les vole |
| Une page piégée poste une déclaration | le navigateur y joint la session de Mme Martin |
| Mme Martin se déconnecte | la session reste ouverte chez Keycloak, ou l'ancien cookie marche encore |
| Un appel arrive sur Sinistres | le service ne sait pas vérifier un jeton, ou chacun le vérifie à sa façon |

Résultats clés des démonstrations (Keycloak 26.8, oauth2-proxy 7.15,
Chromium ; le système complet des parties V et VI, dans des conteneurs, sur
une seule machine) :

| Mesure | Résultat |
|---|---|
| Le flux de connexion | code d'autorisation avec PKCE : six pages, aucun jeton dans une adresse |
| Ce que détient le navigateur | un cookie HttpOnly ; aucun jeton dans les 15 réponses du BFF |
| Les gestes de VII.1.2 depuis Internet, sans session | 401, 401, 401 |
| Une page piégée sur un autre port de la même machine | 403 : SameSite ne suffit pas, l'en-tête Origin, si |
| Devant le sidecar | sans jeton 401 ; signature altérée, sans signature, autre audience : 403 |
| Avec le vrai jeton de Mme Martin | elle expertise elle-même son dossier : 200 ; c'est le travail de VII.3 |
| Sans passer par le sidecar | 200 : le port du service doit être fermé (partie VIII) |
| Le coût du sidecar | médiane d'une lecture : 1,0 à 1,2 ms en direct, 1,5 à 2,6 ms par le sidecar |

## Plan du chapitre

1. [Qui est là : OpenID Connect et Keycloak](connexion/) : trois
   populations dans un realm, le flux « code d'autorisation » avec PKCE, et
   ce que contiennent les jetons.
2. [Le BFF garde les jetons](session/) : une session côté serveur, un
   cookie que le script ne lit pas, les requêtes forgées depuis un autre
   site, et une vraie déconnexion.
3. [Un sidecar devant chaque service](sidecar/) : oauth2-proxy vérifie le
   jeton et transmet l'identité ; ce qu'il refuse, ce qu'il laisse passer,
   et ce qu'il coûte.
