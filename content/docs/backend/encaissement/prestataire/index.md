---
title: "V.12.2 Le prestataire et ses doublons"
weight: 2
---

# V.12.2 Le prestataire et ses doublons

## Une langue qui n'est pas la nôtre

La compagnie ne parle pas aux banques : elle passe par un **prestataire de
paiement**, qui émet les prélèvements SEPA et lui rend chaque jour un
relevé. Son API a sa propre langue : `direct_debits`, `end_to_end_id`,
`collection_date`, des montants en centimes, des codes de rejet à quatre
lettres définis par la norme SEPA. Le prestataire de ce chapitre est
imaginaire, mais son API ressemble à celles du marché.

C'est le cas d'école de la **couche anticorruption** du chapitre
[III.5](../../../decouper/anticorruption/) : le paquet
[`psp`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/psp/psp.go)
est le seul à connaître cette langue. Le domaine parle de prélèvements,
de mandats et de motifs de rejet ; il ne voit jamais `AM04`.

```go
var motifs = map[string]encaissement.Motif{
	"AM04": encaissement.ProvisionInsuffisante,
	"AC04": encaissement.CompteClos,
	"MD01": encaissement.MandatInvalide,
	"MD06": encaissement.Conteste,
}
```

Un code que la table ne connaît pas devient le motif `code XXXX`, qui
n'est pas retentable : dans le doute, on ne représente pas un prélèvement
qu'on ne comprend pas, un gestionnaire regarde.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
lit un relevé et le traduit :

```text
  3. Le relevé du prestataire, traduit dans les mots de l'encaissement
     H-1042/2026-04/P1  30,42 €  rejeté : provision insuffisante (nouvelle tentative : true)
     H-1043/2026-04/P1  30,42 €  payé
     H-1044/2026-04/P1  30,42 €  rejeté : compte clos (nouvelle tentative : false)
     H-1047/2026-04/P1  30,42 €  rejeté : contesté par le débiteur (nouvelle tentative : false)
     H-1048/2026-04/P1  30,42 €  rejeté : code AG01 (nouvelle tentative : false)
     une ligne en dollars : relevé, ligne 3 : devise "USD" : la compagnie n'encaisse qu'en euros
```

Seule la provision insuffisante mérite une nouvelle tentative : un compte
clos le restera, un débiteur qui conteste ne paiera pas mieux la semaine
suivante, et le représenter serait le prélever contre son gré. La couche
refuse aussi ce que la compagnie ne sait pas traiter : un relevé en
dollars s'arrête à la frontière, avec le numéro de la ligne, au lieu
d'entrer dans le domaine en euros.

## La réponse perdue

Le prélèvement part le 5 avril. Le prestataire le reçoit, l'enregistre,
répond, et la réponse se perd : un proxy redémarre, une connexion se
coupe. Côté compagnie, l'appel HTTP échoue. A-t-il été pris en compte ?
On ne peut pas le savoir : aucun échange de messages ne donne la
certitude que l'autre a reçu, et c'est pourquoi les événements du
chapitre [V.4](../../integration/idempotence/) sont livrés « au moins une
fois ».

Deux choix, deux erreurs possibles : ne pas renvoyer, et peut-être ne
jamais prélever ; renvoyer, et peut-être prélever deux fois. Le service
choisit de renvoyer, et il s'y prépare. La présentation se fait en trois
temps :

1. une transaction **note** le prélèvement (`prelevements`, sans
   identifiant chez le prestataire) et passe l'appel à « présenté » ;
2. le prélèvement est **envoyé**, hors transaction : on ne garde pas une
   transaction ouverte pendant un appel réseau ;
3. une seconde transaction **note la réponse**, l'identifiant que le
   prestataire a donné au prélèvement.

Si l'envoi échoue, le prélèvement reste noté sans réponse. Le passage
suivant commence par ceux-là et les renvoie. C'est l'outbox de la page
[V.4.1](../../integration/publier/), appliquée à un appel HTTP : ce qu'on doit
faire est écrit avant d'être fait, et refait tant qu'on n'a pas la preuve
que c'est fait.

Renvoyer sans précaution, c'est exactement ce que la première partie de
la démonstration montre : le simulateur enregistre le prélèvement, puis
coupe la connexion au lieu de répondre.

```text
== TestDemoPrestataire
  1. Sans clé d'idempotence : la réponse du prestataire se perd, le prélèvement est renvoyé
     05/04, présentation : prélèvement H-1042/2026-04/P1 : prestataire injoignable (POST /v1/direct_debits) : EOF
     en base : 1 prélèvement noté, 0 accepté par le prestataire
     passage suivant : 1 renvoyé ; le prestataire l'appelle dd_000002
     chez le prestataire : H-1042/2026-04/P1 reçu 2 fois, 60,84 € à débiter sur le compte de Mme Martin
```

Mme Martin est débitée de 60,84 € au lieu de 30,42 €. Le prestataire a
fait son travail : il a reçu deux demandes, il a émis deux prélèvements.

## La clé d'idempotence

L'API du prestataire, comme la plupart des API de paiement, accepte un
en-tête `Idempotency-Key` : deux demandes portant la même clé ne font
qu'une opération, et la seconde reçoit la réponse de la première. La
page [VI.2.3](../../../interface/frontend/une-fois/) l'a présenté du
point de vue de celui qui reçoit, l'API des déclarations de sinistre ; ici, la compagnie est celle qui envoie, et la
question est : **quelle clé** ?

Pas une valeur tirée au hasard au moment de l'envoi : le renvoi en tirerait
une autre, et la clé ne servirait à rien. La clé doit être le **nom de
l'intention**, stable d'un essai à l'autre, et noté avant le premier.
L'identifiant du prélèvement convient : `H-1042/2026-04/P1`, la première
présentation de l'appel d'avril du contrat H-1042. La représentation du
15 avril sera `…/P2` : une autre intention, une autre clé.

```go
	req.Header.Set("Authorization", "Bearer "+c.Cle)
	if !c.SansIdempotence {
		req.Header.Set("Idempotency-Key", p.ID)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		// La demande a pu arriver, ou non : on ne sait pas. Elle se renvoie.
```

La même panne, avec la clé :

```text
  2. Avec l'identifiant du prélèvement pour clé d'idempotence : la même panne
     05/04, présentation : prélèvement H-1042/2026-04/P1 : prestataire injoignable (POST /v1/direct_debits) : EOF
     en base : 1 prélèvement noté, 0 accepté par le prestataire
     passage suivant : 1 renvoyé ; le prestataire l'appelle dd_000001
     chez le prestataire : H-1042/2026-04/P1 reçu 1 fois, 30,42 € à débiter sur le compte de Mme Martin
     la demande, telle qu'il l'a reçue : {"amount":3042,"currency":"EUR","mandate":{"reference":"RUM-H-1042","iban":"FR7630006000011234567890189"},"end_to_end_id":"H-1042/2026-04/P1","collection_date":"2026-04-05"}
     la même clé pour 300,00 € : refusé par le prestataire : idempotency_key_reused (clé déjà utilisée pour une autre demande)
```

Un seul débit. Le prestataire a reconnu la clé, et rendu l'identifiant
du premier (`dd_000001`, avec l'en-tête `Idempotent-Replayed: true`). La
même clé pour un autre montant est refusée : une clé réutilisée par
erreur pour une autre demande ne doit pas passer pour un renvoi, et
le prestataire compare le corps de la demande, pas seulement la clé.

Le message d'erreur de la panne ne porte pas l'adresse du prestataire : la
couche ne laisse sortir que ce que le domaine comprend, « injoignable »,
et le chemin de l'API, pour qu'un exploitant sache quoi chercher.

> [!WARNING]
> Une clé d'idempotence a une **durée de vie** chez le prestataire :
> souvent 24 heures. Un renvoi trois jours plus tard, après une longue
> panne, n'est plus protégé. La présentation renvoie donc les
> prélèvements en attente au début de chaque passage, et le
> rapprochement de la page suivante cherche les prélèvements dont le
> relevé ne parle pas. La clé ferme la fenêtre du renvoi immédiat ; le
> rapprochement ferme les autres.

> [!NOTE]
> La table `prelevements` garde l'IBAN en clair, pour que l'exemple reste
> lisible. Le chapitre [VII.5](../../../securiser/donnees/chiffrer/) a
> scellé celui du dossier de sinistre ; un vrai service ferait de même ici,
> ou ne garderait que la référence du mandat, le prestataire tenant l'IBAN.
