---
title: "VII.2.2 Le BFF garde les jetons"
weight: 2
---

# VII.2.2 Le BFF garde les jetons

## Où ranger un jeton ?

Une application React qui appelle des API doit joindre un jeton d'accès à
chaque appel. Où le garder ?

- dans le **stockage du navigateur** (`localStorage`) : il survit au
  rechargement, mais tout script de la page le lit. Une seule faille
  d'injection de script (XSS), dans l'application ou dans une de ses
  dépendances, et le jeton part chez l'attaquant, qui s'en sert ailleurs ;
- dans la **mémoire de l'application** : moins exposé, mais un script
  injecté peut encore l'y lire, et il se perd à chaque rechargement ;
- **dans le BFF**, côté serveur : le navigateur ne reçoit qu'un cookie de
  session, que les scripts ne peuvent pas lire.

C'est la troisième voie que recommandent les travaux de l'IETF sur les
applications OAuth dans le navigateur (le document *OAuth 2.0 for
Browser-Based Applications*, encore à l'état de brouillon au moment
d'écrire) : un **BFF** qui mène la connexion, garde les jetons, et relaie
les appels. Le BFF du chapitre VI.1 était déjà là ; il en prend le rôle.

## Une session, des API fermées

Le BFF tient une table des sessions en mémoire : pour chaque cookie, les
trois jetons et le nom de la personne. Toute route `/api/` exige une
session, sauf `/api/moi`, qui dit à l'écran si quelqu'un est connecté. Les
gestes du chapitre VII.1.2, rejoués depuis Internet sans session
(`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Depuis Internet, sans session : les gestes du chapitre VII.1.2
  lister les contrats           : 401
  l'espace de M. Durand         : 401
  déclarer chez Mme Martin      : 401 authentication required
```

Le message ne dit rien de plus : ni si le contrat existe, ni pourquoi la
session manque. Côté écran, un 401 devient une invitation, « Connectez-vous
pour voir votre espace », avec un lien qui ramène à la page après la
connexion. Quatre tests de composants vérifient l'écran selon la session :
ce 401, le nom de la personne connectée, le lien de connexion, et rien du
tout quand le BFF ne demande pas de connexion.

Une fois connectée, Mme Martin déclare son dégât des eaux depuis son
espace, comme au chapitre VI.2. Rien n'a changé pour elle ; pour le BFF,
chaque appel vers Contrats ou Sinistres porte maintenant son jeton
d'accès, joint par un `http.RoundTripper` :

```go
// Transport joint le jeton d'accès de la session aux appels vers les
// backends (le proxy et les API de composition).
func Transport(base http.RoundTripper) http.RoundTripper {
	return roundTripper(func(r *http.Request) (*http.Response, error) {
		if t, ok := r.Context().Value(tokenKey{}).(string); ok {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+t)
		}
		return base.RoundTrip(r)
	})
}
```

Le sidecar de Sinistres l'a vu passer, appel par appel :

```text
== Ce que le sidecar de Sinistres a vu passer
  4 × GET  /v1/sinistres                  200  martin@example.com
  1 × POST /v1/sinistres                  201  martin@example.com
```

Le jeton d'accès expire au bout de 300 secondes. Le BFF le renouvelle avec
le jeton de rafraîchissement quand il en a besoin, sans que Mme Martin le
remarque ; un test du paquet `auth` le vérifie devant un faux fournisseur
d'identité qui délivre des jetons déjà expirés.

## Ce que détient le navigateur

Le script de démonstration fouille le navigateur de Mme Martin, et toutes
les réponses que le BFF lui a envoyées, à la recherche d'un JWT (qui
commence toujours par `eyJ`) :

```text
== Ce que le navigateur détient
  cookie espace_session : HttpOnly true, SameSite Lax, Secure false
  document.cookie vu par le script de la page : «  »
  localStorage, sessionStorage : 0 entrée
  réponses du BFF : 15, dont 0 contenant un jeton
```

- **HttpOnly** : le cookie part avec chaque requête, mais aucun script de
  la page ne le lit. `document.cookie` est vide.
- **SameSite Lax** : le navigateur ne joint pas le cookie aux requêtes
  d'écriture venues d'un autre site.
- **Secure false** : la démonstration tourne en HTTP, sur la machine.
  En production, `auth.cookie_secure` vaut `true` par défaut : le cookie ne
  circule qu'en HTTPS, et prend le préfixe `__Host-`, qui interdit à un
  sous-domaine de le poser ou de le remplacer.

Un script injecté dans la page pourrait encore **agir** au nom de Mme
Martin tant que la page est ouverte : il enverrait des requêtes, et le
navigateur y joindrait le cookie. Mais il ne peut pas **emporter** de
jeton pour s'en servir ailleurs, ni plus tard. La politique de sécurité du
contenu du chapitre VI.1 (`Content-Security-Policy`) reste la première
défense contre l'injection elle-même.

## La page piégée

La requête forgée (CSRF, *cross-site request forgery*) est l'attaque
qu'appelle un cookie de session. Mme Martin, connectée, ouvre une autre
page ; cette page contient un formulaire invisible qui poste une
déclaration vers l'espace assuré. Le navigateur y joint-il le cookie ?

`SameSite=Lax` devrait l'en empêcher. Mais **un site n'est pas une
origine** : pour le navigateur, le site est le domaine enregistré
(`assurance.example`), sans le port ni les sous-domaines. Une page servie
par `blog.assurance.example`, ou ici par un autre port de la même machine,
est du **même site**, et le cookie part. La démonstration sert la page
piégée sur `127.0.0.1:18199` :

```text
== Une page piégée, sur un autre port, poste une déclaration
  POST depuis http://127.0.0.1:18199 : 403 cross-site request refused
```

Le 403, et non un 401, montre que le cookie est bien arrivé avec la
requête : c'est le BFF qui l'a refusée. Il compare l'en-tête `Origin`,
qu'un navigateur joint toujours à une écriture et qu'une page ne peut pas
falsifier, à sa propre origine :

```go
if !safe(r.Method) && !a.sameOrigin(r) {
	problem(w, http.StatusForbidden, "cross-site request refused")
	return
}
```

`SameSite` protège contre les autres sites ; l'en-tête `Origin` protège
contre les autres origines du même site. Les deux ensemble, sans jeton
anti-CSRF à faire circuler dans les formulaires.

## Une vraie déconnexion

Se déconnecter, c'est fermer **deux** sessions : celle du BFF, et celle
de Keycloak. Sans la seconde, « Se connecter » rouvrirait l'espace sans
demander le mot de passe, à la personne suivante devant le même
ordinateur. Le BFF ferme la sienne, puis envoie le navigateur vers le
point de déconnexion de Keycloak, avec le jeton d'identité pour preuve
(`id_token_hint`) :

```text
== Déconnexion
  revenue sur /, /api/moi : {"connecte":false}
  l'ancien cookie, rejoué : 401
  se reconnecter : Keycloak redemande le mot de passe : oui
```

L'ancien cookie ne vaut plus rien : la session n'existe plus côté serveur.
C'est l'avantage d'une session sur un jeton autoporteur, qu'on ne peut que
laisser expirer.

## Les limites de cette version

Les sessions vivent dans la mémoire du BFF. Un redémarrage déconnecte tout
le monde, et deux instances du BFF ne partagent pas leurs sessions. En
production, la table des sessions va dans un stockage partagé (PostgreSQL,
Redis), avec les jetons chiffrés : c'est un point de la partie VIII. La
logique, elle, ne change pas.
