---
title: "V.10.2 Le consommateur écrit ses attentes"
weight: 2
---

# V.10.2 Le consommateur écrit ses attentes

## Le contrat piloté par le consommateur

Un schéma complet des événements, écrit par Contrats, dirait tout ce qui
est publié. Il ne dirait pas ce qui **sert**. Le *consumer-driven
contract* (le contrat piloté par le consommateur) prend l'autre sens :
chaque consommateur écrit ce qu'il lit, et rien de plus. Le producteur
garde la liberté de changer tout le reste, et sait exactement ce qu'il ne
doit pas casser.

Le danger d'un tel fichier est qu'il soit écrit à la main, puis oublié :
il dirait ce que Sinistres lisait il y a six mois. Ici il se **déduit du
code**. Les structures de décodage de Sinistres sont, par construction, la
liste de ce qu'il lit : un champ qu'elles déclarent est lu, un champ
qu'elles ignorent ne l'est pas. La fonction `LesAttentes`
([`attentes.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/messaging/attentes.go))
les parcourt par réflexion, suit les étiquettes JSON, descend dans les
structures et les tableaux, et note chaque feuille avec sa sorte de valeur
JSON :

```go
var lus = map[string]any{
	"souscrit":         contratSouscrit{},
	"garantie-ajoutee": garantieAjoutee{},
	"garantie-retiree": garantieRetireeV1{},
	"plafond-modifie":  plafondModifieV1{},
	"bien-change":      bienChangeV1{},
	"resilie":          contratResilieV1{},
}
```

Le résultat est écrit dans
[`api/attentes-contrats.json`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/api/attentes-contrats.json),
à côté du contrat OpenAPI de Sinistres, et un test vérifie qu'il est à
jour, comme pour l'OpenAPI au chapitre V.3. La démonstration,
[`demo.sh`](demo.sh) :

```text
== les attentes de Sinistres, déduites de son code
    contrat.bien-change       v1       3 champs lus, dont 0 facultatifs
    contrat.garantie-ajoutee  v1, v2   9 champs lus, dont 4 facultatifs
    contrat.garantie-retiree  v1       3 champs lus, dont 0 facultatifs
    contrat.plafond-modifie   v1       4 champs lus, dont 0 facultatifs
    contrat.resilie           v1       3 champs lus, dont 0 facultatifs
    contrat.souscrit          v1, v2  13 champs lus, dont 4 facultatifs
--- PASS: TestLesAttentesSontAJour
PASS

== l'en-tête du fichier api/attentes-contrats.json
  {"consommateur":"sinistres","producteur":"contrats","topic":"contrats","entetes":["ce_id","ce_type","ce_subject"],"inconnus":"ignoré"}
```

L'en-tête dit aussi ce que Sinistres lit des attributs CloudEvents
(l'identifiant pour écarter les doublons, le type, le sujet qu'il compare
au numéro du contrat), et ce qu'il fait d'un événement dont il ignore le
nom : il l'acquitte sans le traiter. Les versions comprises viennent de la
table `connus` du décodeur : `souscrit` en v1 et v2, depuis le
chapitre [VIII.7](../../../deployer/evolution/versions/).

## Facultatif ne veut pas dire ignoré

Contrats omet les paramètres nuls d'une franchise : une franchise fixe n'a
pas de `pourcent`, une franchise proportionnelle n'a pas de
`fixe_centimes`. Sinistres lit les quatre, et leur absence veut dire zéro.
Ce sont des champs lus **et** facultatifs ; Sinistres le déclare par une
étiquette de plus sur sa structure :

```go
type franchiseV1 struct {
	FixeCentimes int64 `json:"fixe_centimes" attendu:"facultatif"`
	Pourcent     int64 `json:"pourcent" attendu:"facultatif"`
	MinCentimes  int64 `json:"min_centimes" attendu:"facultatif"`
	MaxCentimes  int64 `json:"max_centimes" attendu:"facultatif"`
}
```

Un champ facultatif peut manquer ; s'il est présent, il doit avoir la
bonne sorte. Tout le reste est requis. Le défaut va dans le sens prudent :
un champ que Sinistres oublie de marquer facultatif fera échouer la
vérification de Contrats, ce qui se corrige en une ligne ; un champ marqué
facultatif à tort laisserait revenir le zéro silencieux.

Les champs décrits sont ceux de la **dernière** version de chaque
événement. La v1 de `souscrit` n'avait pas de vétusté ; elle n'est plus
publiée, et le journal qui en contient est déjà écrit. C'est le
chapitre VIII.7 qui garantit qu'elle se lit encore.

## Ce que le producteur est libre de changer

En croisant les messages réels de Contrats et les attentes, on voit ce qui
est publié sans être lu :

```text
== ce que Contrats publie, et ce que Sinistres en lit
  contrat.plafond-modifie :
    publiés et lus :  4
    publiés, non lus : ancien_centimes
  contrat.souscrit :
    publiés et lus :  12
    publiés, non lus : assure.nom bien.valeur_centimes
```

Sinistres n'a besoin ni de l'ancien plafond ni du nom de l'assuré, ni de la
valeur du bien. Contrats peut les renommer, les retirer, en changer le
format : aucun consommateur connu n'en souffrira. À l'inverse, `courriel`
est lu : le fichier dit aussi quelles données personnelles traversent la
frontière, ce que le chapitre [VII.5](../../../securiser/donnees/) demande
de savoir.

## Un fichier qui se relit en revue

Le jour où Sinistres veut lire un champ de plus, son décodeur change, et
son propre test le rappelle à l'ordre :

```text
== Sinistres veut lire le téléphone de l'assuré
    +		Telephone string `json:"telephone"`
  ses tests :
--- FAIL: TestLesAttentesSontAJour
      contrat.bien-change       v1       3 champs lus, dont 0 facultatifs
      contrat.garantie-ajoutee  v1, v2   9 champs lus, dont 4 facultatifs
      contrat.garantie-retiree  v1       3 champs lus, dont 0 facultatifs
      contrat.plafond-modifie   v1       4 champs lus, dont 0 facultatifs
      contrat.resilie           v1       3 champs lus, dont 0 facultatifs
      contrat.souscrit          v1, v2  14 champs lus, dont 4 facultatifs
    api/attentes-contrats.json n'est plus à jour : UPDATE_ATTENTES=1 go test -run TestLesAttentesSontAJour
FAIL	sinistres/internal/adapters/messaging
  le fichier régénéré (UPDATE_ATTENTES=1), et ce qui change :
    souscrit, champ lu en plus : assure.telephone (string)
```

Le fichier régénéré entre dans la même demande de fusion que le code. Le
relecteur voit, en une ligne de diff, que Sinistres dépend désormais du
téléphone de l'assuré. Il voit aussi, s'il connaît Contrats, que ce champ
n'est pas publié. S'il ne le voit pas, la page suivante montre qui le
verra.
