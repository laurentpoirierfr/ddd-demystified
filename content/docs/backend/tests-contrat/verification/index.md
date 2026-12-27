---
title: "V.10.3 Le producteur vérifie, la construction casse"
weight: 3
---

# V.10.3 Le producteur vérifie, la construction casse

## Les vrais messages, confrontés aux attentes

Côté Contrats, le test `TestLesAttentesDesConsommateurs`
([`consommateurs_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/messaging/consommateurs_test.go))
fait trois choses :

1. il lit les attentes déposées par chaque consommateur,
   `*/api/attentes-contrats.json` : Sinistres aujourd'hui, un autre
   demain, sans changer le test ;
2. il encode un **échantillon** de chaque événement, celui de H-1042 et de
   Mme Martin, avec le vrai encodeur, `Encode`, celui de l'outbox ;
3. il confronte chaque message à chaque attente : la version est-elle
   comprise, les en-têtes lus sont-ils posés, chaque champ requis est-il
   présent, chaque champ présent a-t-il la sorte attendue ?

Pour les tableaux, la vérification porte sur chaque élément :
`garanties[].nature` doit être présent dans chacune des trois garanties de
la souscription, pas seulement dans la première. La démonstration,
[`demo.sh`](demo.sh), le lance sur le code tel qu'il est :

```text
== le code tel qu'il est : chaque événement publié, confronté aux attentes
    contrat.souscrit.v2            sinistres : 13 champs lus, 4 facultatifs, tous conformes
    contrat.garantie-ajoutee.v2    sinistres : 9 champs lus, 4 facultatifs, tous conformes
    contrat.garantie-retiree.v1    sinistres : 3 champs lus, 0 facultatifs, tous conformes
    contrat.plafond-modifie.v1     sinistres : 4 champs lus, 0 facultatifs, tous conformes
    contrat.bien-change.v1         sinistres : 3 champs lus, 0 facultatifs, tous conformes
    contrat.resilie.v1             sinistres : 3 champs lus, 0 facultatifs, tous conformes
    contrat.suspendu.v1            sinistres : nom inconnu, ignoré
    contrat.remis-en-vigueur.v1    sinistres : nom inconnu, ignoré
    contrat.avenant-retroactif.v1  sinistres : nom inconnu, ignoré
--- PASS: TestLesAttentesDesConsommateurs
PASS
```

Les trois derniers événements sont ceux des avenants datés
(chapitre [V.8](../../avenants/)) : Sinistres ne les connaît pas encore, et
les ignore, ce que son fichier déclare. Le test le dit au lieu de le
cacher : le jour où Sinistres apprendra la suspension, la ligne changera.

## Cinq changements, cinq verdicts

La démonstration applique ensuite, sur la copie jetable, cinq changements
qu'un développeur pourrait faire un mardi après-midi.

**Le renommage du fil rouge.** Cette fois, il casse là où il doit casser,
dans la construction de Contrats, avec un message qui dit qui en souffre et
pourquoi :

```text
== 1. Contrats renomme nouveau_centimes en plafond_centimes
    -	NouveauCentimes int64     `json:"nouveau_centimes"`
    +	NouveauCentimes int64     `json:"plafond_centimes"`
--- FAIL: TestLesAttentesDesConsommateurs
    contrat.plafond-modifie.v1 : sinistres lit nouveau_centimes (number), absent du message
FAIL	contrats/internal/adapters/messaging
```

**Retirer ce que personne ne lit.** L'ancien plafond et la valeur du bien
disparaissent des messages. Aucune attente n'est trahie : le producteur
sait qu'il peut le faire, ce qu'aucun schéma complet ne lui aurait dit.

```text
== 2. Contrats cesse de publier ancien_centimes et la valeur du bien
    -	ValeurCentimes int64  `json:"valeur_centimes"`
    +	ValeurCentimes int64  `json:"-"`
    -	AncienCentimes  int64     `json:"ancien_centimes"`
    +	AncienCentimes  int64     `json:"-"`
ok  	contrats/internal/adapters/messaging
```

**Une nouvelle version d'un événement connu.** Sinistres refuse une
version qu'il ne connaît pas, et c'est voulu (chapitre VIII.7) : elle peut
changer le sens des données. Publier une v3 seule enverrait chaque
souscription dans sa file de messages morts.

```text
== 3. Contrats publie contrat.souscrit en v3
    -func (ContratSouscrit) Type() string { return "contrat.souscrit.v2" }
    +func (ContratSouscrit) Type() string { return "contrat.souscrit.v3" }
--- FAIL: TestLesAttentesDesConsommateurs
    contrat.souscrit.v3 : sinistres lit souscrit en v1, v2 seulement : un v3 irait dans sa file de messages morts
FAIL	contrats/internal/adapters/messaging
```

Le test ne dit pas « ne publiez jamais de v3 ». Il dit : pas avant que
Sinistres la comprenne. C'est la procédure du chapitre VIII.7, que le test
rend obligatoire : Sinistres apprend la v3 et l'ajoute à ses attentes,
puis Contrats la publie.

**Le consommateur qui attend un champ jamais publié.** Sinistres veut le
téléphone de l'assuré ; ses attentes régénérées entrent dans le dépôt, et
c'est la construction de **Contrats** qui échoue :

```text
== 4. Sinistres se met à lire le téléphone de l'assuré
    +		Telephone string `json:"telephone"`
  ses attentes régénérées, Contrats vérifie :
--- FAIL: TestLesAttentesDesConsommateurs
    contrat.souscrit.v2 : sinistres lit assure.telephone (string), absent du message
FAIL	contrats/internal/adapters/messaging
```

Dans un seul dépôt, l'échec bloque la demande de fusion de Sinistres, ce
qui est le bon endroit. Avec deux dépôts, c'est le rôle du courtier de
contrats décrit plus bas : Sinistres ne peut pas être déployé tant que
Contrats ne publie pas le champ.

**Un nouvel événement sans échantillon.** Un test qui ne vérifie que les
événements qu'il connaît laisserait passer le prochain. Celui-ci lit les
types déclarés dans le code du domaine (les méthodes `Type()` de
`evenements.go`) et exige un échantillon pour chacun :

```text
== 5. Contrats ajoute un événement, sans l'échantillon qui le vérifierait
    +type ContratRenouvele struct{ Contrat Numero }
    +func (ContratRenouvele) Type() string       { return "contrat.renouvele.v1" }
    +func (e ContratRenouvele) Concerne() Numero { return e.Contrat }
--- FAIL: TestLesAttentesDesConsommateurs
    contrat.renouvele.v1 : publié par Contrats, sans échantillon dans ce test
FAIL	contrats/internal/adapters/messaging
```

## Où vit le contrat

Ici, les deux services sont dans le même dépôt, et le test de Contrats lit
le fichier de Sinistres par un chemin relatif. Le flux de travail GitHub
des exemples lance `go test` dans chaque module à chaque poussée : la
construction casse avant la production. Avec un dépôt par équipe, il faut
un lieu commun pour les attentes, et un outil pour dire si une version peut
partir.

| Approche | Qui écrit le contrat | Ce qu'elle vérifie | Ce qu'il faut en plus |
|---|---|---|---|
| Ce chapitre | le consommateur, déduit de son code | ce qui est lu, à la construction du producteur | un dépôt commun, ou une copie des fichiers |
| Pact (messages) | le consommateur, dans ses tests | la même chose, plus les exemples de messages | le Pact Broker et sa commande `can-i-deploy`, une bibliothèque par langage |
| Registre de schémas (Redpanda, Confluent) | le producteur | la compatibilité d'un schéma avec le précédent, à la publication | des sérialiseurs qui consultent le registre ; ne sait pas ce que lit chaque consommateur |

Les deux dernières se complètent plus qu'elles ne s'opposent : le registre
interdit au producteur de casser la compatibilité qu'il a déclarée, le
contrat piloté par le consommateur lui dit ce qu'il peut retirer. La
version de ce chapitre tient en deux fichiers de Go et un JSON ; elle
suffit tant que les consommateurs se comptent sur les doigts d'une main et
partagent un dépôt.

> [!NOTE]
> Le test vérifie la forme des messages, pas leur sens. Si Contrats se met
> à publier des euros dans `nouveau_centimes`, le nombre reste un nombre,
> et la vérification passe. Le sens se protège par le nom du champ (le
> suffixe `_centimes`), par les tests de chaque côté, et par les revues.

## Ce qu'il faut retenir du chapitre

- **Deux suites vertes ne font pas une intégration** : chaque côté teste
  sa copie du format. Un renommage passe les deux, et le lecteur tolérant
  en fait un zéro silencieux.
- **Le consommateur dit ce qu'il lit** : ses attentes se déduisent de ses
  structures de décodage, se versionnent à côté de son code, et se
  relisent en revue. Un champ lu en plus est une ligne de diff.
- **Le producteur vérifie ses vrais messages** : un échantillon par
  événement, encodé par l'encodeur de l'outbox, confronté aux attentes de
  chaque consommateur. Un écart casse sa construction, avec le nom du
  consommateur et du champ.
- **Le contrat dit aussi ce qui est libre** : un champ que personne ne lit
  se retire sans risque, une nouvelle version attend que les consommateurs
  la comprennent.
- **Le lieu du contrat dépend des dépôts** : un chemin relatif dans un seul
  dépôt, un courtier (Pact Broker) ou un registre de schémas entre
  plusieurs. Le principe ne change pas.
