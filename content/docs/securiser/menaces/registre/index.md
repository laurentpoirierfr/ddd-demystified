---
title: "VII.1.1 Ce que le domaine a à perdre"
weight: 1
---

# VII.1.1 Ce que le domaine a à perdre

## Partir du métier, pas de la technique

Une analyse de sécurité qui commence par la technique produit une liste de
contrôles : TLS, mots de passe, pare-feu. Elle est utile, mais elle ne dit
pas ce que la compagnie risque. Le DDD invite à partir de l'autre bout :
**ce que le domaine a à perdre**, dans ses propres mots.

Pour l'assureur du fil rouge, c'est quatre choses :

- **l'argent** : chaque dossier réglé déclenche un virement, vers l'IBAN que
  porte le dossier ;
- **les données personnelles** : noms, adresses, courriels des assurés,
  IBAN, circonstances des sinistres ;
- **les décisions** : une garantie ajoutée, un plafond relevé, des dommages
  chiffrés engagent la compagnie ;
- **la preuve** : savoir, des mois plus tard, qui a décidé quoi et sur
  quelle base, face à un assuré qui conteste ou à un contrôleur.

Les commandes et les événements dessinés à l'Event Storming (partie II)
sont exactement les endroits où ces biens changent de main. Chaque commande
a un acteur légitime ; la question de sécurité est : **et si c'était
quelqu'un d'autre ?**

## Les acteurs

Le registre nomme cinq acteurs, ceux du domaine plus deux :

| Acteur | Qui |
|---|---|
| `anonyme` | une personne qui n'est pas connectée |
| `assure` | l'assuré, sur ses propres contrats et dossiers |
| `gestionnaire` | le gestionnaire, sur son portefeuille |
| `expert` | l'expert, sur les dossiers qu'on lui a confiés |
| `service` | un autre contexte de la compagnie |

Deux remarques. L'**anonyme** est un acteur à part entière, pas une absence
d'acteur : il aura ses propres droits (chapitre VII.7). Et le **service**
est un acteur lui aussi : Sinistres qui lit la couverture d'un contrat n'est
pas un assuré, et un service compromis ne doit pas tout pouvoir.

Chaque acteur est défini **avec son périmètre** : l'assuré sur *ses*
contrats, l'expert sur *ses* missions. Un rôle seul ne suffit pas ; c'est
l'objet du chapitre VII.3.

## STRIDE, dans les mots du métier

STRIDE est une grille de six catégories de menaces, proposée par Microsoft
à la fin des années 1990. Son intérêt est de forcer six questions sur
chaque opération, au lieu de s'arrêter à la première idée. Traduite pour
le fil rouge :

| Catégorie | La question | Un exemple dans le fil rouge |
|---|---|---|
| Usurpation (*spoofing*) | et si l'appelant se faisait passer pour un autre ? | déclarer sur le contrat de Mme Martin, avec son propre IBAN |
| Falsification (*tampering*) | et s'il modifiait ce qu'il n'a pas le droit de modifier ? | publier un faux contrat sur le journal |
| Répudiation (*repudiation*) | et s'il niait l'avoir fait ? | retirer une garantie, puis nier |
| Divulgation (*information disclosure*) | et s'il lisait ce qui ne le regarde pas ? | lister tous les assurés et leurs courriels |
| Déni de service (*denial of service*) | et s'il empêchait les autres de travailler ? | déclarer en masse pour saturer les experts |
| Élévation de privilège (*elevation of privilege*) | et s'il faisait ce que son rôle ne permet pas ? | l'assuré qui expertise lui-même son dossier |

## Un registre versionné avec le code

Le registre est un fichier YAML, `exemples/securite/menaces.yaml`, à côté
des contextes qu'il décrit. Une entrée par opération publiée et par flux de
messages : ses acteurs légitimes, et ses menaces, chacune avec sa catégorie
et les exigences qui doivent l'écarter.

```yaml
sinistres.rectifier-coordonnees:
  acteurs: [assure]
  menaces:
    - {stride: usurpation, quoi: "remplacer l'IBAN d'un dossier pour détourner l'indemnité", exigences: [E1, E2, E3, E4]}
sinistres.expertiser-sinistre:
  acteurs: [expert]
  menaces:
    - {stride: elevation, quoi: "l'assuré expertise lui-même son dossier", exigences: [E3]}
    - {stride: falsification, quoi: "un expert complaisant gonfle les dommages", exigences: [E3, E4]}
```

Les noms des opérations sont les `operationId` des contrats OpenAPI
(chapitres V.3 et VI.3), préfixés par le contexte. Les flux sont nommés par
leur transport : `redpanda.contrats`, `nats.indemnisation`,
`redpanda.sinistres`.

Un petit programme Go lit le registre et le présente par contexte, par
catégorie et par exigence (`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Le registre : 19 opérations publiées, 3 flux de messages, 26 menaces
  contrats    8 entrées,  8 menaces
  sinistres   9 entrées, 11 menaces
  espace      2 entrées,  3 menaces
  redpanda    2 entrées,  2 menaces
  nats        1 entrée,  2 menaces
```

```text
== Par catégorie STRIDE
  usurpation      5   contrats.resilier, contrats.souscrire, espace.declarer-sinistre, sinistres.declarer-sinistre, sinistres.rectifier-coordonnees
  falsification   6   contrats.ajouter-garantie, contrats.changer-de-bien, espace.declarer-sinistre, sinistres.expertiser-sinistre, nats.indemnisation, redpanda.contrats
  repudiation     1   contrats.retirer-garantie
  divulgation    11   contrats.lire-contrat, contrats.lister-contrats, espace.lire-espace, sinistres.lire-couverture, sinistres.lire-delais-expertise, sinistres.lire-sinistre, sinistres.lire-tableau, sinistres.lister-sinistres, sinistres.verifier-couverture, nats.indemnisation, redpanda.sinistres
  deni            1   sinistres.declarer-sinistre
  elevation       2   contrats.modifier-plafond, sinistres.expertiser-sinistre
```

La **divulgation** domine : 11 menaces sur 26. C'est la marque d'un domaine
qui manipule des données personnelles : chaque lecture est une fuite
possible. Les menaces qui coûtent de l'argent sont moins nombreuses, mais
plus graves : l'usurpation à la déclaration, l'élévation à l'expertise, la
falsification sur le flux d'indemnisation.

Le registre ne note pas la gravité ni la probabilité. Ce serait l'étape
suivante d'une vraie analyse de risques ; ici, il s'agit d'abord de ne rien
oublier.

## Le registre suit les contrats

Un registre écrit une fois puis oublié ne sert à rien : six mois plus tard,
il décrit un autre système. Celui-ci est **vérifié par un test** : toute
opération publiée dans un contrat OpenAPI doit avoir son entrée, toute
entrée doit correspondre à une opération publiée, et chaque menace doit
avoir sa catégorie et au moins une exigence.

```go
func TestRegistreComplet(t *testing.T) {
	r, err := lireRegistre()
	if err != nil {
		t.Fatal(err)
	}
	publiees, err := operationsPubliees("..")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range Ecarts(r, publiees) {
		t.Error(e)
	}
}
```

La démonstration ajoute, dans une copie jetable, une opération au contrat
de Sinistres, clôturer un dossier, sans toucher au registre :

```text
== Sinistres publie une nouvelle opération : clôturer un dossier
  registre_test.go:18: opération publiée sans entrée dans le registre : sinistres.cloturer-sinistre
FAIL	github.com/laurentpoirierfr/ddd-demystified/exemples/securite
```

L'intégration continue refuse la nouvelle opération tant que personne ne
s'est demandé qui doit pouvoir clôturer un dossier, et ce qu'un autre
pourrait en faire. La question de sécurité est posée **au moment où
l'opération naît**, par l'équipe qui la publie, dans le vocabulaire du
contexte. C'est la même mécanique que le langage publié vérifié du
chapitre VI.3 : un contrat produit, et un test qui empêche le reste de
dériver.
