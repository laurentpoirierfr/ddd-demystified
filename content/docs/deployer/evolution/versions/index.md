---
title: "VIII.7.2 Versionner les événements"
weight: 2
---

# VIII.7.2 Versionner les événements

## Un champ nouveau qui change le sens

La règle habituelle dit qu'ajouter un champ à un événement est un
changement compatible : un lecteur tolérant ignore ce qu'il ne connaît
pas, et continue. C'est vrai pour le décodeur JSON, pas toujours pour le
métier.

Mettons la vétusté dans `contrat.souscrit.v1`, comme un champ de plus.
Sinistres 1.0.0 décode l'événement sans erreur, ignore
`vetuste_pourcent`, et garde une garantie sans vétusté. Au premier sinistre
électrique, il rembourse au prix du neuf. Aucune erreur, aucun message
mort, aucune alerte : un montant faux, découvert par un audit, s'il l'est.

Le critère n'est donc pas « le JSON se lit-il encore ? », mais « un lecteur
qui ignore ce champ prend-il encore la bonne décision ? ». Pour la
vétusté, non : c'est une **nouvelle version**. Contrats publie
`contrat.souscrit.v2` et `contrat.garantie-ajoutee.v2`, les autres
événements restent en v1 :

```go
// v2 (chapitre VIII.7) : la garantie porte sa vétusté. Un lecteur de la v1
// qui l'ignorerait rembourserait au prix du neuf : le champ est nouveau,
// mais l'ignorer change le sens. D'où une nouvelle version, et non un champ
// de plus dans la v1.
func (ContratSouscrit) Type() string { return "contrat.souscrit.v2" }
func (GarantieAjoutee) Type() string { return "contrat.garantie-ajoutee.v2" }
```

| Changement | Compatible ? | Pourquoi |
|---|---|---|
| Une nature de plus (page [VIII.7.1](../garantie/)) | oui | le lecteur garde la chaîne ; ceux qui décident sur elle l'apprennent |
| Un champ informatif (un libellé, un commentaire) | oui | l'ignorer ne change aucune décision |
| La vétusté | non | l'ignorer change le montant payé |
| Un champ renommé, un montant qui change d'unité | non | l'ancien lecteur lirait zéro, ou cent fois trop |

## Lire toutes les versions qu'on connaît

Le chapitre V.4 avait posé la règle du côté du lecteur : un événement d'un
nom inconnu est ignoré, une version inconnue d'un nom connu est
**refusée** (page [V.4.3](../../../backend/integration/idempotence/)). La
nouvelle version ne peut pas changer le sens des données sans que
Sinistres l'apprenne d'abord. Sinistres 1.1.0 connaît maintenant deux
versions de ces événements :

```go
var connus = map[string][]string{
	"souscrit":         {"v1", "v2"},
	"garantie-ajoutee": {"v1", "v2"},
	"garantie-retiree": {"v1"},
	// …
}
```

La v1 ne disparaît pas. Le journal `contrats` garde les événements
publiés depuis le premier jour, et un nouveau consommateur, ou une
projection reconstruite, les relit depuis le début. Une v1 se lit dans la
structure de la v2 : les mêmes champs, la vétusté à zéro, ce que la v1
voulait dire. Le lecteur v1 reste tant que le journal contient des v1,
c'est-à-dire toujours : le topic `contrats` est créé sans limite de
rétention (`retention.ms` à -1).

## Le mauvais ordre

La page précédente déployait le lecteur d'abord. La démonstration,
[`demo.sh`](demo.sh), fait l'inverse : Contrats passe en 1.1.0 pendant
que Sinistres est encore en 1.0.0.

```text
== Contrats d'abord
  versions                           : Contrats 1.1.0, Sinistres 1.0.0
  souscrire H-19284252               : 201, vétusté de 30 % sur les dommages électriques
  événement publié                   : contrat.souscrit.v2
  Sinistres connaît le contrat       : non
  dans dlq.couvertures               : contrat.souscrit.v2
  raison                             : version inconnue "v2" de contrat.souscrit (attendue v1)
```

La souscription réussit : Contrats n'attend personne. Sinistres reçoit
une version qu'il ne connaît pas, la refuse, et le message part dans la
file des messages morts (DLQ, chapitre V.4). C'est le comportement voulu,
et il a un prix : tant que le message y reste, Sinistres ignore ce
contrat. Une déclaration de Mme Martin serait refusée pour un contrat
inconnu.

Mettre Sinistres à jour ne suffit pas :

```text
== Puis Sinistres
  versions                           : Contrats 1.1.0, Sinistres 1.1.0
  Sinistres connaît le contrat       : non
  messages rejoués depuis la DLQ     : 1
  Sinistres connaît le contrat       : oui
  vétusté, gardée par Sinistres      : 30 %
  le même événement, dans le journal : contrat.souscrit.v2 contrat.souscrit.v2
  courriers envoyés par Contrats     : 1
```

Le consommateur a dépassé ce message : la nouvelle version ne le relit
pas d'elle-même. Il faut le **rejouer** : le republier dans le topic
`contrats`, avec ses en-têtes CloudEvents et sa signature, sans les
en-têtes ajoutés par la DLQ (fonction `rejouer` de
[`evolution.sh`](../evolution.sh)). Sinistres 1.1.0 le lit alors, vétusté
comprise.

L'événement figure maintenant deux fois dans le journal, et tous les
consommateurs du topic le reçoivent une seconde fois, dont les courriers
de Contrats. Un seul courrier est parti : le consommateur a reconnu
l'identifiant du message (`ce_id`) dans sa boîte de réception, et l'a
écarté. L'idempotence du chapitre V.4 rend le rejeu sans danger. Sans
elle, rejouer une DLQ demanderait de trier à la main ce qui a déjà été
traité.

> [!NOTE]
> Le rejeu reste un geste d'exploitation, que le livre fait avec `rpk`.
> Une équipe qui en fait souvent lui donne un outil : choisir les messages
> d'une DLQ (par contrat, par type, par raison), les rejouer, et garder la
> trace de qui l'a fait. Le mieux reste de ne pas en avoir besoin : le
> lecteur d'abord.

## Deux versions en même temps

Pendant un déploiement progressif, l'ancienne et la nouvelle version
tournent ensemble, quelques secondes ou quelques minutes. Pour les
événements, cela donne trois règles :

- **le lecteur apprend la nouvelle version avant que le producteur la
  publie** ; dans le livre, le refus d'une version inconnue en fait une
  panne visible plutôt qu'une erreur silencieuse ;
- **le lecteur garde les anciennes versions** tant que le journal en
  contient ;
- **quand les lecteurs ne suivent pas, le producteur publie les deux
  versions**. C'est la règle que posait la page V.4.3 : la v2 à côté de la
  v1, tant que des abonnés lisent la v1. Elle s'impose quand les lecteurs
  sont nombreux, mal connus, ou déployés par d'autres équipes à leur
  rythme. Son prix : chaque fait publié deux fois, et un lecteur à jour
  qui doit écarter l'une des deux.

Ici, Sinistres est le seul lecteur de ces événements, et la même équipe
déploie les deux contextes : l'ordre de déploiement suffit, et le journal
ne contient qu'une version de chaque fait. Le mauvais ordre ne casse
rien : il range un message à rejouer.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
