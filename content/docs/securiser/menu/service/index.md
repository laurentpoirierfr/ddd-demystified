---
title: "VII.7.2 Le service du menu"
weight: 2
---

# VII.7.2 Le service du menu

## Deux chemins depuis le BFF

Le service du menu est un petit module Go,
[`exemples/menu`](https://github.com/laurentpoirierfr/ddd-demystified/tree/main/exemples/menu) :
une base PostgreSQL, une opération (`GET /v1/menu/{application}`), et la
vérification du jeton. Le navigateur le joint par le BFF, sur une route à
part :

![Le chemin du menu et celui des données, depuis le BFF](routage.svg)

- **La route du menu est ouverte sans session**, en lecture seulement.
  Sans session, le BFF la relaie sans jeton : le service rend le menu de
  l'anonyme. Avec une session, le BFF joint le jeton, comme ailleurs.
- **Les routes des données exigent une session**, et passent par le
  sidecar du service, qui vérifie le jeton avant lui (chapitre VII.2).
- **Le service du menu n'a pas de sidecar** : c'est lui qui lit le jeton.
  Un sidecar refuserait l'appel sans jeton, et l'anonyme n'aurait plus de
  menu.

## Les entrées et leurs profils, dans une table

Le menu est une donnée, pas du code. Trois tables, créées par la première
migration du service :

```sql
CREATE TABLE entrees (
    application text    NOT NULL,
    chemin      text    NOT NULL,
    libelle     text    NOT NULL CHECK (libelle <> ''),
    ordre       integer NOT NULL,
    externe     boolean NOT NULL DEFAULT false,
    PRIMARY KEY (application, chemin),
    -- Un chemin de l'application commence par /, une adresse externe par https://.
    CHECK ((NOT externe AND chemin LIKE '/%') OR (externe AND chemin LIKE 'https://%'))
);

CREATE TABLE visibilite (
    application text NOT NULL,
    chemin      text NOT NULL,
    profil      text NOT NULL CHECK (profil IN
        ('anonyme', 'authentifie', 'assure', 'gestionnaire', 'gestionnaire-senior', 'expert')),
    PRIMARY KEY (application, chemin, profil),
    FOREIGN KEY (application, chemin) REFERENCES entrees ON DELETE CASCADE ON UPDATE CASCADE
);
```

La troisième, `historique`, garde chaque changement : elle est le sujet de
la page suivante. La colonne `application` prépare d'autres menus, celui
de l'intranet par exemple. La seconde migration remplit le menu de
l'espace assuré. La démonstration ([`demo.sh`](demo.sh), sortie complète
dans [`resultats.txt`](resultats.txt)) le relit :

```text
== La table du menu (base menu)
  10  /                                    Accueil                       anonyme,authentifie
  20  /contrats                            Mes contrats                  assure
  30  /urgence                             Que faire après un sinistre   anonyme,assure
  40  /garanties                           Nos garanties                 anonyme,assure
  50  /devis                               Demander un devis             anonyme
  90  https://intranet.assurance.example/  L'intranet des gestionnaires  expert,gestionnaire
```

Les profils sont les rôles du jeton, plus deux profils que le jeton ne
porte pas. **`anonyme`** : il n'y a pas de jeton. **`authentifie`** : il y
a un jeton valide, quel que soit le rôle. L'accueil est visible des deux,
donc de tout le monde.

**Rôles ou capacités ?** Le chapitre VII.3 montre que les rôles ne
suffisent pas à décider : M. Durand est assuré, et ne lit pas le contrat
de Mme Martin. Le menu peut s'en contenter, parce qu'il ne décide rien.
« Mes contrats » est proposé à tout assuré ; c'est Contrats qui choisit
les contrats à rendre. Interroger chaque contexte pour savoir ce que la
personne peut faire, contrat par contrat, ferait du menu un service qui
dépend de tous les autres, pour un écran.

## Le menu, profil par profil

Le service compose le menu : les entrées que voit au moins un des
profils, dans l'ordre. Le même jeton qu'au chapitre VII.2, pour chaque
personne :

```text
== Le menu que rend le service, profil par profil
  anonyme   anonyme → Accueil · Que faire après un sinistre · Nos garanties · Demander un devis
  martin    authentifie,assure → Accueil · Mes contrats · Que faire après un sinistre · Nos garanties
  lefebvre  authentifie,gestionnaire → Accueil · L'intranet des gestionnaires
  roussel   authentifie,expert → Accueil · L'intranet des gestionnaires
```

## Lire le jeton, ou le refuser

Le service vérifie ce que vérifierait un sidecar : la signature, avec les
clés que Keycloak publie ; l'émetteur ; le destinataire (`menu`, ajouté
aux jetons du client `espace-assure`) ; l'expiration. Il s'appuie sur la
bibliothèque [`go-oidc`](https://github.com/coreos/go-oidc), déjà utilisée
par le BFF :

```go
// Lire lit l'en-tête Authorization. Sans en-tête : un anonyme, sans
// erreur. Avec un en-tête : un jeton Bearer valide, ou ErrInvalide.
func (l *Lecteur) Lire(ctx context.Context, authorization string) (Personne, error) {
    if authorization == "" {
        return Personne{}, nil
    }
    brut, ok := strings.CutPrefix(authorization, "Bearer ")
    if !ok || brut == "" {
        return Personne{}, fmt.Errorf("%w : en-tête Authorization sans jeton Bearer", ErrInvalide)
    }
    t, err := l.verifier.Verify(ctx, brut)
    if err != nil {
        return Personne{}, fmt.Errorf("%w : %w", ErrInvalide, err)
    }
    …
}
```

Il y a deux cas, et ils ne se confondent pas. **Sans en-tête**, c'est un
anonyme. **Avec un en-tête qui ne se vérifie pas**, c'est un refus. Rendre
le menu de l'anonyme pour un jeton faux cacherait l'anomalie : la session
de Mme Martin aurait expiré sans que rien ne le dise, et un jeton forgé
passerait inaperçu. La démonstration en présente trois :

```text
== Les jetons qu'il refuse
  le jeton de l'intranet (aud sans menu)   401 invalid access token
  celui de Mme Martin, rôle gestionnaire   401 invalid access token
  un mot de passe (Basic)                  401 invalid access token
  le journal du service :
    oidc: expected audience "menu" got []
    failed to verify signature: failed to verify id token signature
    en-tête Authorization sans jeton Bearer
```

Le jeton de l'intranet est valide, mais il n'est pas adressé au menu. Le
jeton de Mme Martin, réécrit pour porter le rôle `gestionnaire`, garde sa
signature d'origine, qui ne correspond plus. La réponse dit seulement
« invalid access token » ; le motif est dans le journal du service, pas
chez l'appelant.

## Par le BFF, puis dans le navigateur

La route du menu se déclare dans la table de routage du BFF, avec une clé
nouvelle, `anonymous` :

```yaml
menu:
  prefix: /api/menu
  target: http://localhost:18146/v1/menu
  timeout: 2s
  methods: [GET]
  anonymous: true
```

Le BFF refuse au démarrage une route anonyme qui relaierait autre chose
que `GET` ou `HEAD` : une écriture sans session serait refusée de toute
façon, et la déclarer serait trompeur. Sans session :

```text
== Par le BFF, sans session
  GET  /api/menu/espace → anonyme : Accueil · Que faire après un sinistre · Nos garanties · Demander un devis
  POST /api/menu/espace → 401
```

Dans le navigateur, l'application demande son menu au chargement. Sans
réponse du service, elle garde l'accueil seul : le menu manque, l'espace
reste utilisable. L'anonyme, puis Mme Martin une fois connectée :

```text
== Dans le navigateur, l'anonyme
  menu : Accueil · Que faire après un sinistre · Nos garanties · Demander un devis

== Mme Martin, connectée, sur « Mes contrats »
  menu    : Accueil · Mes contrats · Que faire après un sinistre · Nos garanties
  contrats: H-1042 | 12 rue des Lilas, Lyon | 2026-01-01
```

![Le menu de l'anonyme, sur la page « Que faire après un sinistre »](anonyme.png)

![Le menu de Mme Martin, connectée, sur « Mes contrats »](martin.png)

« Que faire après un sinistre », « Nos garanties » et « Demander un
devis » sont des pages sans données : l'anonyme n'appelle aucun service
métier. Le formulaire de devis ne part nulle part ; la souscription en
ligne n'est pas le sujet de ce livre.
