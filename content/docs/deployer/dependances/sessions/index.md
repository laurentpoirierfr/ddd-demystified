---
title: "VIII.3.3 Les sessions partagées"
weight: 3
---

# VIII.3.3 Les sessions partagées

## Une copie du BFF, et une seule

Le BFF garde les jetons de chaque assuré (chapitre VII.2) : le navigateur
n'a qu'un cookie, qui désigne une session côté serveur. Jusqu'ici, ces
sessions vivaient dans la mémoire du BFF. Avec deux copies, chacune ne
connaîtrait que les siennes : l'assuré serait connecté pour l'une, pas
pour l'autre, selon la copie qui reçoit la requête. Pire, la connexion
elle-même échouerait une fois sur deux : elle commence sur une copie
(`/auth/connexion`), et le retour de Keycloak (`/auth/retour`) peut
arriver sur l'autre, qui n'a jamais vu cette connexion.

Le chapitre VIII.2 s'en tirait avec une seule copie. Mais une seule copie,
c'est une panne à chaque redémarrage, chaque mise à jour, chaque nœud qui
tombe, et des assurés déconnectés à chaque fois.

## Un magasin partagé

Les sessions et les connexions commencées vont maintenant dans un magasin
que toutes les copies partagent : **Valkey**, le successeur libre de
Redis. Le BFF ne parle qu'à une interface :

```go
type Store interface {
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Get(ctx context.Context, key string) ([]byte, error)
	// Take lit et supprime en une seule opération : une connexion
	// commencée ne se termine qu'une fois, même entre deux copies.
	Take(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}
```

Deux implémentations : la mémoire, sur le poste, quand
`AUTH_STORE_URL` est vide ; Valkey dans le cluster. Valkey efface lui-même
une valeur à la fin de sa durée de vie : la session au bout de huit heures,
la connexion commencée au bout de dix minutes. `Take` repose sur `GETDEL`,
atomique : un retour de Keycloak rejoué ne rouvre pas une seconde session.
Le BFF n'est prêt (`/health/ready`) que si Valkey répond.

## Ce que le magasin ne doit pas voir

Une session contient les jetons de l'assuré, dont le jeton de
rafraîchissement, valable des heures. Une copie de Valkey, ou un intrus
qui le lit, ne doit pas permettre de les reprendre. Le BFF **scelle**
chaque valeur avant de la confier au magasin :

- la **clé** dans Valkey est une empreinte SHA-256 de l'identifiant du
  cookie, pas l'identifiant lui-même ;
- la **valeur** est chiffrée (AES-256-GCM) avec une clé tirée, elle
  aussi, de l'identifiant du cookie.

Sans le cookie, ni l'une ni l'autre ne mène à rien. Le BFF n'a aucune clé
de chiffrement à gérer : chaque session porte la sienne, dans le
navigateur de l'assuré.

## Deux copies, l'une disparaît

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) connecte Mme Martin dans un vrai
navigateur ([`connexion.js`](connexion.js)), puis reprend son cookie avec
curl :

```text
== Deux copies du BFF
  pods : 2
  Mme Martin connectée : {"connecte":true,"nom":"Claire Martin"}
  lectures de /api/moi, par copie : 11 et 11 appels
```

Les requêtes se répartissent entre les deux copies, et toutes voient la
session. Puis la démonstration supprime la copie qui a reçu le retour de
Keycloak, celle qui a ouvert la session :

```text
== La copie qui a ouvert la session disparaît
  supprimé : la copie qui a reçu le retour de Keycloak
  Mme Martin : {"connecte":true,"nom":"Claire Martin"}
  ses contrats : H-1042
```

Mme Martin ne s'est aperçue de rien : la copie restante sert la session,
et le pod qui remplace l'autre la trouvera comme elle.

## Ce que Valkey garde

```text
== Ce que Valkey garde
  clés : 1
  la clé : session:ced43515… (64 caractères hexadécimaux après « session: »)
  l'identifiant du cookie dans la clé : non
  la valeur : 3521 octets, un jeton JWT lisible : non
  durée de vie restante : 7 h
```

Une session, sous une empreinte. Trois kilo-octets et demi de chiffré :
aucun jeton JWT (`eyJ…`) ne s'y lit.

## Valkey redémarre

Valkey tourne sans disque, et sans sauvegarde :

```text
== Valkey redémarre
  Mme Martin : {"connecte":false}
  après une nouvelle connexion : {"connecte":true,"nom":"Claire Martin"}
```

Les sessions sont perdues, et Mme Martin doit se reconnecter. C'est un
choix : une session se rouvre en dix secondes, alors qu'un magasin de
sessions durable serait une copie de plus des jetons de tous les assurés,
sur un disque, et dans ses sauvegardes. Si le choix ne convient pas,
Valkey se réplique (une instance principale et des réplicas, surveillés
par Sentinel) sans rien changer au BFF.

## Ce qu'il faut retenir du chapitre

- **Le disque n'est pas le pod** : un StatefulSet donne à chaque pod un
  nom stable et sa réclamation de volume ; tout redémarre, rien ne se
  perd. Le volume ne protège ni de la panne du disque, ni de l'erreur
  humaine : réplicas et sauvegardes restent à faire.
- **Deux comptes par contexte** : le propriétaire passe les migrations,
  dans un conteneur d'initialisation ; le service ne possède rien, et n'a
  que les droits que les privilèges par défaut et `droits.sql` lui
  laissent. Les protections posées dans la base deviennent réelles.
- **Le coffre à part** : son instance, un compte par usage (créer, lire,
  oublier, sauvegarder), et des sauvegardes qui expirent plus vite que
  celles des contextes, pour que l'oubli d'une clé devienne définitif.
- **Les sessions dans un magasin partagé** : plusieurs copies du BFF,
  une connexion qui commence sur l'une et finit sur l'autre, une copie qui
  tombe sans déconnecter personne.
- **Sceller ce qu'on confie** : la clé de la session est une empreinte, la
  valeur est chiffrée avec une clé tirée du cookie ; le magasin ne voit
  rien d'utilisable.
