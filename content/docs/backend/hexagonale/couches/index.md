---
title: "V.1.1 Le domaine au centre"
weight: 1
---

# V.1.1 Le domaine au centre

## D'une bibliothèque à un service

Au chapitre IV.5, la règle de tarification enfouie dans un gestionnaire HTTP
lisait le formulaire, interrogeait la base et calculait la prime dans la
même fonction. Elle était juste, mais introuvable et intestable sans
serveur. Un service mal rangé fait la même chose à toutes ses règles : le
plafond vérifié dans le gestionnaire de `PUT /plafond`, oublié dans le
worker ; la garantie catastrophe naturelle exigée par l'écran, pas par
l'import de nuit.

L'architecture hexagonale range le code en cercles, du métier vers la
technique :

![Le domaine au centre, les cas d'usage et leurs ports autour, les adaptateurs à l'extérieur : ceux qui appellent le centre (API HTTP, consommateur de messages) à gauche, ceux qu'il appelle (PostgreSQL, outbox, mémoire) à droite ; toutes les dépendances pointent vers le centre, et cmd assemble le tout](hexagone.svg)

| Cercle | Dossier | Ce qu'il contient | Ce qu'il ignore |
|---|---|---|---|
| Domaine | `internal/domain` | l'agrégat `Contrat`, ses invariants, ses événements, les objets-valeurs ; puis le tarif, l'encaissement, les documents et les règles d'accès | tout le reste |
| Cas d'usage | `internal/app` | ce que le service sait faire (souscrire, modifier, écrire à l'assuré) et les **ports** dont il a besoin | HTTP, SQL, broker |
| Adaptateurs | `internal/adapters` | la traduction entre le monde et les ports : JSON, SQL, messages | les autres adaptateurs |
| Programmes | `cmd/api`, `cmd/worker`, et trois outils d'exploitation | l'assemblage : quels adaptateurs, branchés sur quels cas d'usage | — |

`internal/platform` range à part ce qui n'a rien de métier : configuration,
journaux, traces, sondes de santé. Les adaptateurs s'en servent ; le centre,
jamais.

## La règle de dépendance

Une seule règle tient l'ensemble : **les imports pointent vers le centre**.
Le domaine n'importe rien ; les cas d'usage n'importent que le domaine ; un
adaptateur importe les cas d'usage et le domaine, jamais l'inverse.
`go list` le montre pour chaque paquet du service, du centre vers
l'extérieur ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
paquet               importe du module                                tierces
domain/acces         domain/valeur                                    0
domain/contrat       domain/valeur                                    0
domain/document      domain/contrat                                   0
domain/encaissement  domain/contrat domain/valeur                     0
domain/tarif         domain/contrat domain/valeur                     0
domain/valeur        —                                                0
app                  app/audit domain/acces domain/contrat domain/document domain/encaissement domain/tarif domain/valeur 0
app/audit            —                                                0
adapters/coffre      —                                                1
adapters/httpapi     app domain/acces domain/contrat domain/tarif domain/valeur 1
adapters/memory      app domain/contrat domain/tarif                  0
adapters/messaging   app domain/contrat domain/valeur platform        6
adapters/pdf         domain/document                                  0
adapters/postgres    adapters/postgres/db app app/audit domain/contrat domain/document domain/encaissement domain/tarif domain/valeur 4
adapters/psp         domain/encaissement domain/valeur                0
…
cmd/api              adapters/coffre adapters/httpapi adapters/messaging adapters/postgres app domain/tarif platform 3
cmd/audit            adapters/postgres app/audit                      0
cmd/cles             adapters/messaging                               0
cmd/oubli            adapters/coffre adapters/postgres                0
cmd/worker           adapters/messaging adapters/postgres app platform 2
```

Le domaine et les cas d'usage n'importent **aucune bibliothèque tierce** :
ni Huma, ni pgx, ni Watermill. Ils se compilent, se lisent et se testent
avec la seule bibliothèque standard. Toutes les bibliothèques tierces du
service vivent à l'extérieur, chacune dans l'adaptateur qui la justifie. Seuls les programmes de `cmd` assemblent les couches :
c'est leur rôle.

Le tableau a grandi avec le livre, et la règle a tenu. Le domaine compte
cinq paquets : le contrat, le tarif ([V.9](../../tarif/)), l'encaissement
([V.12](../../encaissement/)), les documents ([V.13](../../documents/)) et
les règles d'accès ([VII.3](../../../securiser/autoriser/)) ; aucun
n'importe autre chose que le domaine. Les nouveaux adaptateurs (le
prestataire de paiement `psp`, l'imprimeur `pdf`, le coffre des clés)
n'importent que le domaine, ou rien du tout du service. Les trois nouveaux programmes, `cmd/audit`,
`cmd/cles` et `cmd/oubli`, sont des outils d'exploitation du chapitre VII :
ils assemblent, eux aussi, et ne décident rien.

## Une règle vérifiée, pas seulement dessinée

Un schéma d'architecture ne résiste pas longtemps à un vendredi soir. La
règle devient donc un test, `internal/architecture_test.go`, qui lit les
imports avec `go list` et les confronte à une table :

```go
var regles = []regle{
	{"internal/domain/", []string{"internal/domain/"}, false, "le domaine ne dépend de rien"},
	{"internal/app/", []string{"internal/domain/", "internal/app"}, false, "les cas d'usage ne dépendent que du domaine"},
	{"internal/platform/", []string{"internal/platform/"}, true, "la plateforme ignore le métier"},
	{"internal/adapters/", []string{"internal/domain/", "internal/app", "internal/platform/", "internal/adapters/"}, true,
		"un adaptateur ne dépend pas des programmes"},
}
```

Il passe sur le service tel qu'il est. La démonstration ajoute ensuite un
fichier au domaine, qui importe le pilote PostgreSQL « pour se charger
lui-même », et relance le test ([`resultats.txt`](resultats.txt)) :

```text
== un domaine qui importe le pilote PostgreSQL
architecture_test.go:49: internal/domain/contrat importe github.com/jackc/pgx/v5 : le domaine ne dépend de rien
FAIL
```

Le refus arrive dans la revue de code ou dans la CI, avec la règle enfreinte
en toutes lettres, et pas six mois plus tard quand il faut tester une règle
sans base.

## Où est le code

La même démonstration compte les lignes de Go de chaque couche, hors tests
et code généré ([`resultats.txt`](resultats.txt)) :

```text
== lignes de Go par couche (hors tests et code généré)
domain      2059
app         1431
adapters    3788
platform     987
cmd          610
```

Le domaine fait 2 059 lignes, pour cinq paquets : le contrat et ses
versions datées, le tarif, l'échéancier, l'attestation et son sceau, les
règles d'accès. C'est là que se prennent toutes les décisions du métier.
Les adaptateurs pèsent près de deux fois plus : traduire du JSON, du SQL,
des messages, un relevé de prestataire ou un PDF coûte des lignes, mais
aucune ne décide de rien. Une revue qui
cherche une règle n'a qu'un dossier à ouvrir ; une revue qui cherche un
bogue de sérialisation sait qu'il n'est pas dans le domaine.
