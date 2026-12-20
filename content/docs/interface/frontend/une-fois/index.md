---
title: "VI.2.3 Déclarer une fois"
weight: 3
---

# VI.2.3 Déclarer une fois

## Le numéro que le client ne connaît pas

Au chapitre V.3, souscrire deux fois le même contrat donnait un 409 « déjà
existant » : le numéro `H-1042` vient du client, et sert de clé
d'idempotence naturelle. La page concluait : une API dont le serveur
choisit l'identifiant doit demander une clé au client. C'est le cas de la
déclaration : c'est Sinistres qui attribue `S-000001`, et l'assuré ne le
connaît qu'en lisant la réponse.

Si cette réponse n'arrive pas, l'assuré ne sait pas si sa déclaration a été
enregistrée. Il recommence, et c'est raisonnable de sa part. La
démonstration le montre d'abord avec curl, par le BFF
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== Avec curl, la même déclaration deux fois, sans clé
  1er envoi : 201 S-000001
  2e envoi  : 201 S-000002
  dossiers de H-1042 : 2 : S-000001 S-000002
```

Deux dossiers pour un seul dégât des eaux : deux expertises à missionner,
peut-être deux indemnités à verser.

## La clé, du formulaire à la base

Le client tire une clé pour **une** déclaration, et l'envoie dans l'en-tête
`Idempotency-Key` (le nom que proposent l'IETF et la plupart des API de
paiement). Sinistres la retient **dans la transaction qui ouvre le
dossier**, avec une empreinte de la déclaration :

```sql
CREATE TABLE declarations_idempotentes (
    cle       text        PRIMARY KEY,
    empreinte text        NOT NULL, -- la demande, pour refuser une clé réutilisée
    sinistre  text        NOT NULL REFERENCES sinistres (numero),
    retenue_le timestamptz NOT NULL
);
```

Le service d'application fait le reste : si la clé est connue avec la même
empreinte, il rend le dossier déjà ouvert ; avec une autre empreinte, il
refuse. Le domaine n'en sait rien : l'idempotence est une affaire de
transport et de transaction, pas une règle de l'assurance.

```go
func (s *SinistreService) DeclarerUneFois(ctx context.Context, cle string, d NouvelleDeclaration) (sin *sinistre.Sinistre, rejouee bool, err error) {
	// … l'IBAN lu, l'empreinte calculée
	if sin, err := s.dejaDeclare(ctx, cle, e); !errors.Is(err, ErrIntrouvable) {
		return sin, err == nil, err
	}
	sin, err = s.declarer(ctx, d, iban, func(ctx context.Context, r Repositories, sin *sinistre.Sinistre) error {
		ok, err := r.Idempotence.Retenir(ctx, cle, e, sin.Numero(), s.now())
		if err == nil && !ok {
			return errCleRetenue // tout est annulé, le dossier aussi
		}
		return err
	})
	if errors.Is(err, errCleRetenue) {
		sin, err := s.dejaDeclare(ctx, cle, e)
		return sin, err == nil, err
	}
	return sin, false, err
}
```

L'API répond `201` dans les deux cas, avec le même dossier ; l'en-tête
`Idempotent-Replayed: true` dit que c'est une redite :

```text
== Avec curl, sous la clé 0b6c1d2e-5f7a-4b8c-9d0e-1f2a3b4c5d6e
  1er envoi : 201 S-000003
  2e envoi  : 201 S-000003  Idempotent-Replayed: true
  la même clé, survenu le 2 avril : 422 clé d'idempotence déjà utilisée pour une autre déclaration
  dossiers de H-1042 : 3 : S-000001 S-000002 S-000003
```

Le BFF relaie la clé, après avoir vérifié sa forme (de 8 à 64 caractères,
lettres, chiffres, tirets), et l'en-tête de la réponse. L'application tire
la clé avec `crypto.randomUUID()` pour chaque saisie : toute modification
d'un champ en fait une autre déclaration, donc une nouvelle clé, et une
déclaration réussie aussi.

## Deux envois vraiment simultanés

Si deux envois arrivent ensemble, aucun ne trouve la clé, et les deux
ouvrent un dossier. C'est la clé primaire qui tranche : le second `INSERT`
attend la fin de la transaction du premier, puis bute sur la clé. Sa
transaction est annulée, son dossier avec, et il rend celui du premier.

Avec curl, cinq envois lancés ensemble ne suffisent pas à le provoquer :
Sinistres valide le premier en quelques millisecondes, avant que les autres
n'arrivent.

```text
== Avec curl, cinq envois simultanés sous la clé 7e8f9a0b-1c2d-4e3f-8a4b-5c6d7e8f9a0b
  les cinq réponses : S-000004 S-000004 S-000004 S-000004 S-000004
  dont rejouées : 4
  dossiers de H-1042 : 4 : S-000001 S-000002 S-000003 S-000004
  numéros tirés par Sinistres : 4
```

Le test `TestCleConcurrente` provoque le cas à coup sûr, sur PostgreSQL : il
tient la clé dans une transaction ouverte pendant que le second envoi
s'exécute.

```text
== Sur PostgreSQL, un second envoi qui n'a pas encore vu la clé (go test -run TestCleConcurrente)
  premier envoi : S-000001 ouvert, la clé k-concurrente retenue, transaction pas encore validée
  second envoi : n'a pas vu la clé, a tiré le numéro S-000002, attend la clé
  le premier validé, le second rend S-000001 (rejouée : true, erreur : <nil>) ; 1 dossier(s) en base
  PASS: TestCleConcurrente
```

Le numéro `S-000002` est perdu, comme tout numéro de séquence d'une
transaction annulée (chapitre V.7). Un trou dans la numérotation vaut
mieux qu'un doublon.

## Dans le navigateur

Le double clic d'abord. Le bouton se désactive pendant l'envoi, et une
seule requête part :

```text
== Dans le navigateur
  un double clic sur « Déclarer »
      l'écran affiche : « Sinistre S-000005 déclaré. »
      requêtes POST envoyées : 1 (avec clé) ; dossiers ouverts : 1 S-000005
```

Puis la réponse perdue. Le script Puppeteer ([`une-fois.js`](une-fois.js))
intercepte le premier envoi, le transmet lui-même au BFF, qui le traite, et
fait échouer la requête du navigateur comme une coupure réseau. L'assuré
voit un message qui ne ment pas, puis clique de nouveau :

![La réponse perdue : le navigateur envoie la déclaration avec sa clé K ; Sinistres ouvre S-000006 et retient K ; la réponse se perd et l'écran dit que la déclaration a peut-être été reçue ; au nouvel envoi, la même clé fait rendre S-000006, marqué rejoué. Sans la clé, le second envoi ouvre un second dossier.](reponse-perdue.svg)

```text
  la réponse perdue, puis « Déclarer » de nouveau (avec la clé)
      l'écran affiche : « La connexion a été interrompue : votre déclaration a peut-être été reçue. Renvoyez-la, elle ne sera pas enregistrée deux fois. »
      l'écran affiche : « Sinistre S-000006 déclaré. »
      requêtes POST envoyées : 2 (avec clé, avec clé) ; dossiers ouverts : 1 S-000006
  la réponse perdue, puis « Déclarer » de nouveau (sans la clé)
      l'écran affiche : « La connexion a été interrompue : votre déclaration a peut-être été reçue. Renvoyez-la, elle ne sera pas enregistrée deux fois. »
      l'écran affiche : « Sinistre S-000008 déclaré. »
      requêtes POST envoyées : 2 (sans clé, sans clé) ; dossiers ouverts : 2 S-000007 S-000008
```

Le dernier cas retire l'en-tête au passage, comme une application qui ne
l'enverrait pas : le même message rassurant devient faux, et l'assuré a
deux dossiers. Désactiver le bouton protège du double clic ; seule la clé
protège du réseau.

> [!WARNING]
> Les clés retenues ne sont pas purgées dans l'exemple. En production, on
> les garde le temps qu'un client puisse raisonnablement réessayer (souvent
> 24 heures), puis on les supprime ; une clé purgée redevient libre, et une
> redite très tardive ouvrirait un second dossier.

## Ce qu'il faut retenir du chapitre

- **Des écrans pour des tâches, pas pour des tables** : l'espace assuré a
  trois tâches (consulter, suivre, déclarer), un composant chacune, et
  atteint 3 des 17 opérations de Contrats et Sinistres. Les gestes des
  autres acteurs ne sont pas cachés : ils ne sont pas là.
- **L'écran ne décide pas** : il propose ce que Sinistres accepte de
  déclarer, et affiche sa décision avec son motif. Un vol non couvert est
  déclaré, puis refusé par le domaine, pas filtré par un menu.
- **Suivre ce qui avance seul, et seulement cela** : le domaine dit quels
  états attendent un autre acteur ; l'écran recharge tant qu'un dossier y
  est, de moins en moins souvent, et s'arrête ensuite (5 requêtes pendant
  le règlement, 0 dans la minute suivante, 2 s de retard).
- **Un identifiant choisi par le serveur appelle une clé du client** :
  `Idempotency-Key`, tirée par saisie, relayée par le BFF, retenue par
  Sinistres dans la transaction qui ouvre le dossier ; la redite rend le
  même dossier, une autre déclaration sous la même clé est refusée.
- **Le bouton désactivé ne suffit pas** : il évite le double clic, pas la
  réponse perdue. Avec la clé, un nouvel essai ne crée pas de doublon, et le
  message « renvoyez-la » dit vrai.
