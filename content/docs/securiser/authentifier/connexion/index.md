---
title: "VII.2.1 Qui est là : OpenID Connect et Keycloak"
weight: 1
---

# VII.2.1 Qui est là : OpenID Connect et Keycloak

## Un fournisseur d'identité, pas un mot de passe par contexte

Chaque contexte pourrait gérer ses propres comptes : une table des assurés
chez Contrats, une table des experts chez Sinistres. Ce serait autant de
mots de passe à stocker, à protéger, à faire changer, et autant de façons
de se tromper. La compagnie confie plutôt l'identité à un **fournisseur
d'identité** : un seul endroit où l'on se connecte, qui délivre des
**jetons** signés que les autres croient sans revoir le mot de passe.

Le livre utilise **Keycloak**, libre et répandu, et le protocole
**OpenID Connect**, une couche d'identité au-dessus d'OAuth 2.0. Tout ce qui
suit vaut pour un autre fournisseur compatible.

Dans Keycloak, un **realm** regroupe les personnes, leurs rôles, et les
applications qui leur font confiance, appelées **clients**. Le realm
`assurance` du fil rouge est un fichier versionné,
`exemples/securite/keycloak/assurance-realm.json`, importé au démarrage
(`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Le realm assurance
  rôles     : assure, gestionnaire, expert
  clients   : espace-assure, contrats, sinistres, banc-essai, intranet
  personnes : martin (assure), durand (assure), lefebvre (gestionnaire), roussel (expert)
```

Les trois **rôles** sont les trois populations du registre (VII.1.1).
L'anonyme n'a pas de rôle : il n'a pas de compte. Les **clients** sont le BFF
(`espace-assure`), les deux API, que leurs sidecars représentent (page
VII.2.3), et deux clients de démonstration : `banc-essai` délivre des
jetons aux scripts du livre, `intranet` joue une autre application de la
compagnie.

## Le flux « code d'autorisation », avec PKCE

OpenID Connect propose plusieurs façons d'obtenir des jetons. Pour une
application web, une seule est recommandée aujourd'hui : le flux **code
d'autorisation**, complété par **PKCE** (*Proof Key for Code Exchange*).
Les autres sont à éviter : le flux implicite met les jetons dans l'adresse,
et le flux « mot de passe » fait passer le mot de passe de l'assuré par
l'application.

![La connexion de Mme Martin : le navigateur passe par Keycloak, revient au BFF avec un code ; le BFF échange le code contre les jetons, de serveur à serveur ; le navigateur ne reçoit qu'un cookie de session](flux.svg)

La démonstration connecte Mme Martin dans un vrai navigateur, Chromium, et
note chaque page chargée, avec le seul nom de ses paramètres (leurs valeurs
changent à chaque passage) :

```text
== Le flux, page par page
  GET  BFF      /contrats/H-1042  → 200
  GET  BFF      /auth/connexion ?retour  → 302
  GET  Keycloak …/auth ?client_id&code_challenge&code_challenge_method&nonce&redirect_uri&response_type&scope&state  → 200
  POST Keycloak /realms/assurance/login-actions/authenticate ?session_code&execution&client_id&tab_id&client_data  → 302
  GET  BFF      /auth/retour ?state&session_state&iss&code  → 302
  GET  BFF      /contrats/H-1042  → 304
```

Lu ligne à ligne :

1. l'espace répond, mais ses API répondent 401 : l'écran propose « Se
   connecter » ;
2. le BFF prépare la connexion et renvoie vers Keycloak ;
3. Keycloak affiche son formulaire. Le mot de passe est saisi **chez
   Keycloak**, jamais dans l'espace assuré (la mire est celle de Keycloak ;
   l'[annexe D](../../../annexes/mire-keycloak/) lui donne l'allure de
   l'espace) ;
4. Keycloak vérifie le mot de passe et renvoie vers le BFF avec un **code**
   à usage unique ;
5. le BFF échange ce code contre les jetons, de serveur à serveur, puis
   renvoie l'assurée vers la page qu'elle demandait ;
6. elle y est, connectée.

Trois paramètres de l'étape 2 protègent la connexion :

| Paramètre | Contre quoi |
|---|---|
| `state` | une connexion forgée : le BFF n'accepte au retour que l'état qu'il a lui-même tiré |
| `nonce` | un jeton d'identité rejoué : il doit porter la valeur tirée pour cette connexion |
| `code_challenge` | un code intercepté : seul celui qui connaît le secret dont il est l'empreinte (`code_verifier`) peut l'échanger |

Dans le BFF, le départ et le retour tiennent en quelques lignes, avec les
bibliothèques `golang.org/x/oauth2` et `github.com/coreos/go-oidc`
(`exemples/espace-assure/internal/auth/auth.go`) :

```go
// Le départ : state, nonce et le secret PKCE restent dans le BFF.
state, nonce := random(), random()
verifier := oauth2.GenerateVerifier()
a.pending[state] = pendingLogin{verifier: verifier, nonce: nonce, back: back, expires: time.Now().Add(10 * time.Minute)}
http.Redirect(w, r, a.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusFound)

// Le retour : l'état doit être connu, le code s'échange avec le secret
// PKCE, le jeton d'identité doit être signé par Keycloak et porter le nonce.
token, err := a.oauth.Exchange(r.Context(), q.Get("code"), oauth2.VerifierOption(p.verifier))
idToken, err := a.verifier.Verify(r.Context(), rawID)
if err != nil || idToken.Nonce != p.nonce { /* refus */ }
```

La page de retour est un chemin de l'application, vérifié : un lien
`/auth/connexion?retour=//pirate.example` ramène sur l'accueil, pas chez le
pirate. Sans cette vérification, la page de connexion de la compagnie
servirait de tremplin à un hameçonnage. Un test du paquet `auth` le
vérifie, avec deux autres façons d'écrire une adresse extérieure.

La capture, prise juste après la connexion, montre l'espace de Mme Martin,
son nom dans l'en-tête :

![L'espace assuré de Mme Martin après la connexion : son nom et « Se déconnecter » dans l'en-tête](connexion.png)

## Trois jetons, trois destinataires

L'échange du code rend trois jetons. Les deux premiers sont des **JWT**
(*JSON Web Token*) : un contenu JSON lisible, signé par Keycloak. Les
scripts les obtiennent par le client `banc-essai`, pour en montrer le
contenu :

```text
== Ce que contiennent les jetons de Mme Martin
  jeton d'identité : typ ID, aud banc-essai, Claire Martin <martin@example.com>, valable 300 s
  jeton d'accès    : typ Bearer, aud sinistres,contrats, rôles assure, valable 300 s
```

- Le **jeton d'identité** est adressé au client qui a connecté la personne
  (`aud`, l'audience) : ici `banc-essai`, qui l'a demandé ; dans le BFF,
  `espace-assure`. Il
  dit **qui s'est connecté**. Le BFF le lit, et lui seul.
- Le **jeton d'accès** est adressé aux API, `contrats` et `sinistres`. Il
  dit **pour qui l'appel est fait** et porte le rôle. Le BFF ne le lit pas :
  il le joint aux appels, et c'est le sidecar de chaque service qui le
  vérifie (page VII.2.3).
- Le **jeton de rafraîchissement** permet au BFF d'obtenir un nouveau jeton
  d'accès quand celui-ci expire, sans redemander le mot de passe.

Le jeton d'accès ne vit que **300 secondes**. Une durée courte limite ce
qu'un jeton volé permet : il ne peut pas être révoqué, puisque personne ne
le revérifie auprès de Keycloak ; il expire.

Chaque population a son rôle :

```text
== Le jeton d'accès, pour chaque population
  martin    rôles assure
  lefebvre  rôles gestionnaire
  roussel   rôles expert
```

Le rôle dit à quelle population appartient la personne. Il ne dit pas
**sur quoi** elle peut agir : M. Roussel est expert, mais de quels
dossiers ? Mme Martin est assurée, mais de quel contrat ? Ce sont des faits
du domaine, que Keycloak ne connaît pas : le chapitre VII.3 les cherchera
là où ils vivent.
