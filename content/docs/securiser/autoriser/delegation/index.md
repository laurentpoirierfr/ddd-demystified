---
title: "VII.3.3 La délégation et les gestes sensibles"
weight: 3
---

# VII.3.3 La délégation et les gestes sensibles

## Un plafond, une délégation

Dans Contrats, un gestionnaire relève le plafond d'une garantie. C'est un
engagement de la compagnie : au-delà d'un certain montant, la décision
revient à un gestionnaire senior. Ce n'est pas une règle de sécurité
inventée pour l'occasion. C'est une **délégation de pouvoir**, telle que
l'organisation la pratique déjà, et que le système doit faire respecter.
Le chapitre VII.1 en a fait une menace (« relever un plafond au-delà de sa
délégation », exigence E3).

La règle vit dans le paquet `acces` de Contrats, et parle en montants du
domaine (`valeur.Montant`) :

```go
// Delegation est le plus haut plafond de garantie qu'un gestionnaire peut
// accorder seul.
var Delegation = valeur.Euros(150_000)

// ModifierPlafond : un gestionnaire, dans sa délégation ; au-delà, un
// gestionnaire senior. Baisser un plafond ne demande pas de délégation.
func ModifierPlafond(a Acteur, ancien, nouveau valeur.Montant) error {
	if err := Gerer(a); err != nil {
		return err
	}
	if nouveau.EnCentimes() > Delegation.EnCentimes() && nouveau.EnCentimes() > ancien.EnCentimes() && !a.Est(Senior) {
		return Refus{fmt.Sprintf("un plafond de %s dépasse la délégation d'un gestionnaire (%s) : il faut un gestionnaire senior",
			nouveau, Delegation)}
	}
	return nil
}
```

Elle a besoin de l'**ancien** plafond, qui est dans le contrat. Chaque
commande de Contrats porte donc, à côté de ce qu'elle fait (`Faire`), qui
peut la donner (`Regle`). Le service applicatif évalue cette règle sur le
contrat qu'il vient de lire, dans la transaction de la commande. Une
commande sans règle est réservée aux gestionnaires : le refus est la valeur
par défaut.

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système de la page
précédente. Chaque personne appelle avec son jeton, à travers les sidecars :

```text
== Le plafond incendie de H-1042 : 140 000 € ; délégation d'un gestionnaire : 150 000 €
  M. Lefebvre le porte à 150 000 €                           : 200
  M. Lefebvre le porte à 200 000 €                           : 403 « un plafond de 200 000,00 € dépasse la délégation d'un gestionnaire (150 000,00 €) : il faut un gestionnaire senior »
  Mme Garnier, gestionnaire senior, le porte à 200 000 €     : 200
  M. Lefebvre le ramène à 180 000 €                          : 200
  Mme Martin le porte à 300 000 €                            : 403 « réservé aux gestionnaires »
  la couverture vue de Sinistres, version 4                  : incendie 180 000 €
```

M. Lefebvre peut ramener à 180 000 € un plafond qu'il n'aurait pas pu
accorder : baisser l'engagement de la compagnie ne demande pas de
délégation. Sinistres voit le plafond final par les événements de Contrats
(chapitre V.4), sans rien savoir de qui l'a décidé. Qui a décidé, et sur
quelle délégation, c'est le travail de la traçabilité (chapitre VII.4).

Chacun, ensuite, son contrat :

```text
== Chacun son contrat
  Mme Martin lit H-1042                                      : 200
  Mme Martin lit H-2077, le contrat de M. Durand             : 404 « contrat introuvable »
  Mme Martin résilie H-2077                                  : 404 « contrat introuvable »
  Mme Martin liste les contrats                              : 403 « réservé aux gestionnaires »
  M. Durand résilie H-2077                                   : 200
```

## Changer l'IBAN : un geste sensible

Le dossier S-000001 de la page précédente attend un nouvel IBAN :
Indemnisation a refusé le virement, le compte est clos. Seule Mme Martin
peut le changer. Mais *qui* est Mme Martin, à ce moment-là ? Celle qui
s'est connectée ce matin, sur un ordinateur partagé, dans une session de
huit heures ? Une session volée suffit pour détourner l'indemnité. C'est
la menace que vise l'exigence E2 du chapitre VII.1.

Le BFF traite donc ce geste à part. Il le connaît par sa route,
`PUT /api/espace/*/sinistres/*/coordonnees`, une nouvelle API de l'espace
qui relaie le nouvel IBAN à Sinistres. Pour ce geste, une session ne
suffit pas : il faut que Mme Martin ait **saisi son mot de passe il y a
peu** (5 minutes par défaut, `AUTH_RECENT`) :

```go
if a.sensitive(r) && time.Since(s.authTime) > a.o.Recent {
	problemType(w, http.StatusUnauthorized, TypeReauth, "recent sign-in required for this operation")
	return
}
```

`authTime` vient de la revendication `auth_time` du jeton d'identité :
quand Keycloak a vu le mot de passe, et non quand le jeton a été émis.
Un jeton renouvelé ne la change pas. Pour confirmer son identité,
l'écran envoie Mme Martin vers `/auth/connexion?renouveler=1`. Le BFF y
ajoute `max_age=0` (OpenID Connect Core, 3.1.2.1) : Keycloak doit
redemander le mot de passe, même si sa propre session est ouverte. Au
retour, le BFF ne le croit pas sur parole. Il vérifie que `auth_time` est
postérieur au début de cette connexion, sinon il refuse
(`TestGesteSensible`). Puis il ouvre une **session neuve** et ferme
l'ancienne.

La démonstration le joue dans Chromium, avec une fenêtre réglée à 10 s
pour ne pas attendre cinq minutes :

```text
== Dans l'espace assuré, Mme Martin change l'IBAN de S-000001
  connectée ; son espace H-1042                              : 200
  l'espace H-2077, celui de M. Durand                        : 404
  11 s plus tard, elle relit son espace                      : 200
  elle change l'IBAN                                         : 401 urn:espace-assure:reauthentification
  confirmer son identité : Keycloak demande le mot de passe  : oui
  revenue sur                                                : /contrats/H-1042
  elle change l'IBAN                                         : 200, reglement_demande
  le dossier, après le nouveau virement                      : regle, 2 000 €
```

La lecture passe toujours : seul le geste sensible demande une
confirmation. Le type du refus, `urn:espace-assure:reauthentification`,
dit à l'écran quoi proposer. Une fois le nouvel IBAN reçu, la saga du
chapitre V.5 redemande le virement, et le dossier est réglé.

![Keycloak redemande le mot de passe de Mme Martin, alors que sa session Keycloak est ouverte : « Please re-authenticate to continue »](confirmer.png)

> [!NOTE]
> **Une confirmation, pas encore hors du canal habituel.** Ressaisir son
> mot de passe arrête une session volée : un poste resté ouvert, un cookie
> dérobé. Elle n'arrête pas qui connaît aussi le mot de passe. L'exigence
> E2 demande plus : une confirmation *hors du canal habituel*, comme un
> code envoyé à l'assuré ou une clé de sécurité. Le mécanisme reste le
> même. Le BFF demande un niveau d'authentification (`acr_values`) au
> lieu de `max_age=0`, et vérifie la revendication `acr` au lieu de
> `auth_time` ; Keycloak sait associer à ce niveau un second facteur. E2
> n'est donc couverte qu'en partie ; ce chapitre en pose le mécanisme.

## Ce qu'il faut retenir du chapitre

- **Les rôles ne suffisent pas** : sur 30 décisions de la matrice de
  Sinistres, les rôles seuls se trompent 5 fois, et toujours en laissant
  passer. Les questions du métier portent sur une personne et un dossier :
  son contrat, sa mission, sa délégation.
- **La politique d'accès est du domaine** : un paquet `acces` par
  contexte, sans HTTP ni jeton, dans les mots du métier. Elle décide sur
  des faits lus dans la transaction de la commande.
- **Refusé ou introuvable** : à qui voit le dossier, un 403 avec le motif ;
  à qui ne le voit pas, le même 404 qu'un dossier qui n'existe pas. Le
  contrôle est actif par défaut ; anonyme, on ne voit rien.
- **La délégation est une règle métier** : un gestionnaire relève un
  plafond jusqu'à 150 000 € ; au-delà, un senior. Baisser ne demande rien.
- **Les gestes sensibles demandent une authentification récente** : pour
  changer l'IBAN, Mme Martin ressaisit son mot de passe (`max_age=0`), et
  le BFF le vérifie par `auth_time`. Le port du service, lui, doit rester
  fermé à tout autre chemin que le sidecar (partie VIII).
