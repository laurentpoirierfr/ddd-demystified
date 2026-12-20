---
title: "V.7.1 Le domaine en given-when-then"
weight: 1
---

# V.7.1 Le domaine en given-when-then

## Où sont écrites les règles ?

Une développeuse arrive dans l'équipe Sinistres. Elle doit retoucher le
calcul de l'indemnité. Elle ouvre les tests du dossier de sinistre, tels
qu'ils étaient à la fin du chapitre V.6 :

```go
func TestSagaJusquAuReglement(t *testing.T) {
	s := declarer(t, "degat-des-eaux")
	_, ech, _ := s.Effets()
	if s.Etat() != sinistre.EnExpertise || len(ech) != 2 || ech[0].Le != t0.Add(sinistre.DelaiRelanceExpert) {
		t.Fatal(s.Etat(), ech)
	}
	...
```

Ces tests étaient justes et ils passaient, mais on ne pouvait pas les lire
comme des règles. Un seul test enchaînait cinq règles, et il fallait lire le
code pour savoir lesquelles. Quand l'un d'eux échouait, il affichait un
état et une liste d'échéances brute : on savait qu'un test cassait, pas
quelle règle.

Au chapitre II.4.3, les exemples de l'atelier étaient déjà devenus des
tests. Mais il s'agissait d'une fonction, sans mémoire : on lui donnait une
estimation, elle répondait « expert » ou « sans expert ». Le dossier de
sinistre, lui, a un passé. Ce qu'il décide dépend de ce qui lui est arrivé.

## Given, when, then

La forme *given-when-then* vient du BDD (*behaviour-driven development*).
Un exemple y tient en trois parties :

- **given** : ce qui s'est déjà passé (le sinistre est déclaré, l'expert a
  chiffré les dommages) ;
- **when** : ce qui arrive aujourd'hui (une commande, une réponse
  d'Indemnisation, une échéance qui tombe) ;
- **then** : ce que le dossier décide (son nouvel état, les événements qu'il
  publie, les ordres envoyés à Indemnisation, les délais à surveiller, ou le
  refus de la commande).

Ces trois parties ont une correspondance directe dans le modèle des
chapitres IV et V. Le given, ce sont des événements passés. Le when, une
commande ou une échéance. Le then, les effets que le sinistre rend par
`Effets()` : ce que l'application emporte dans la transaction.

Il faut seulement une petite grammaire, écrite en Go dans le test
([`scenario_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/scenario_test.go)).
Chaque pas est une phrase du métier accompagnée de ce qu'elle fait au
dossier. Chaque attendu est une phrase accompagnée de sa vérification :

```go
func expertise(euros int64) pas {
	m := valeur.Euros(euros)
	return pas{fmt.Sprintf("l'expert chiffre les dommages à %s", m), func(d *dossier) error {
		return d.s.EnregistrerExpertise(m, d.maintenant)
	}}
}
```

Les règles, elles, s'écrivent avec les mots de l'atelier
([`regles_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/regles_test.go)) :

```go
{"l'indemnité est le dommage moins la franchise, dans la limite du plafond", []scenario{
	{nom: "au-delà du plafond, on règle le plafond",
		given: []pas{declaration("degat-des-eaux")},
		when:  expertise(3450),
		then: []attendu{reglementDemande(1, 2000), etat(sinistre.ReglementDemande),
			evenements(sinistre.EvtExpertise, sinistre.EvtReglementDemande), echeances(sinistre.RelanceReglement),
			echeanceLe(sinistre.RelanceReglement, 19, 3)}},
```

Le test rejoue le given et en jette les effets. Il applique ensuite le when
et compare ses effets, et seulement ceux-là, au then. Un scénario ne vérifie
donc que ce que le when a produit : les délais planifiés à la déclaration ne
gênent pas un scénario sur le règlement.

> [!NOTE]
> Il n'y a ni Cucumber, ni fichier `.feature`, ni dépendance nouvelle :
> une centaine de lignes de Go suffisent. Le chapitre II.4.3 le disait
> déjà : l'important, ce sont les mots du métier dans les exemples, pas
> l'outil. Un outil se justifie quand le métier écrit lui-même les
> scénarios, ce qui n'est pas le cas ici.

## Les règles, en clair

Lancés avec `-spec`, les scénarios s'écrivent eux-mêmes, règle par règle
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)). Voici un extrait :

```text
règle : l'indemnité est le dommage moins la franchise, dans la limite du plafond
  au-delà du plafond, on règle le plafond
    given un dégât des eaux survenu le 14/03 est déclaré sur H-1042
    when  l'expert chiffre les dommages à 3 450,00 €
    then  le règlement R1 de 2 000,00 € est demandé à Indemnisation
    and   le dossier est reglement_demande
    and   il publie expertise, reglement-demande
    and   il surveille relance_reglement
    and   l'échéance relance_reglement tombe le 19/03
  en deçà du plafond, on retire la franchise
    given un dégât des eaux survenu le 14/03 est déclaré sur H-1042
    when  l'expert chiffre les dommages à 1 000,00 €
    then  le règlement R1 de 700,00 € est demandé à Indemnisation
```

La développeuse lit ces lignes sans ouvrir le code du domaine, et une
gestionnaire aussi. Il y a cinq règles : la couverture à la déclaration, le
calcul de l'indemnité, les réponses d'Indemnisation, la résiliation
rétroactive et les délais. Elles réunissent 25 scénarios, qui tournent en
quelques millisecondes sans base ni réseau :

```text
25 scénarios réussis
couverture du paquet sinistre : 82.1%
durée du paquet, compilation exclue : 0.003s
```

Les anciens tests couvraient 73,1 % du paquet (mesure faite au moment de la
réécriture). Le gain ne vient pas de la forme, mais des cas qu'elle a fait
écrire. En passant les règles en revue une à une, on s'aperçoit vite qu'il
manque un exemple : « on ne rectifie pas un IBAN que la banque n'a pas
rejeté », « une échéance devenue sans objet ne fait rien ».

## Un scénario rouge dit la règle cassée

Un test vaut par ce qu'il attrape. La démonstration glisse donc trois
erreurs dans le domaine, une à la fois. Elle utilise `go test -overlay`, qui
remplace un fichier par une copie modifiée le temps de la compilation : le
dépôt n'est jamais touché. La première erreur applique le plafond avant la
franchise :

```text
== Erreur : le plafond avant la franchise
   internal/domain/valeur/franchise.go
   - return dommages.AuDela(f.Sur(dommages)).AuPlus(plafond)
   + return dommages.AuPlus(plafond).AuDela(f.Sur(dommages))
1 scénario(s) en échec
règle : l'indemnité est le dommage moins la franchise, dans la limite du plafond
  au-delà du plafond, on règle le plafond
    given un dégât des eaux survenu le 14/03 est déclaré sur H-1042
    when  l'expert chiffre les dommages à 3 450,00 €
    then  le règlement R1 de 2 000,00 € est demandé à Indemnisation   ✗ obtenu : regler S-000001/R1 1 700,00 €
```

Le message ne dit pas seulement « 1 700 au lieu de 2 000 ». Il dit quelle
règle n'est plus tenue, dans quel cas, et ce que le dossier a fait à la
place. La développeuse sait ce qu'elle a cassé avant d'ouvrir le code.

La deuxième erreur fait oublier au dossier quelle demande est en cours.
C'est l'idempotence du chapitre V.5 qui tombe :

```text
  une réponse à une demande remplacée est ignorée
    given un dégât des eaux survenu le 14/03 est déclaré sur H-1042
    and   l'expert chiffre les dommages à 1 000,00 €
    and   la banque rejette le virement R1 : compte clos
    and   l'assuré donne un nouvel IBAN
    when  Indemnisation confirme le virement R1
    then  rien ne change : ni événement, ni commande, ni échéance   ✗ obtenu : événements [regle], commandes [], 0 échéances
    and   le dossier est reglement_demande   ✗ obtenu : regle
```

La troisième retire la mémoire de l'escalade. Une échéance livrée deux fois
escalade alors deux fois, et le scénario « une échéance livrée deux fois ne
compte qu'une fois » échoue.

## L'erreur qu'aucun scénario ne voyait

Une quatrième erreur allonge le délai de relance de l'expert de 10 à 12
jours. Dans la première version des scénarios, **aucun n'échouait**. Le
scénario « sans rapport après 10 jours, l'expert est relancé » portait le
bon nom, mais faisait échoir l'échéance à la date planifiée, quelle qu'elle
soit. Il vérifiait la relance, pas le délai. Son nom promettait plus que ce
qu'il vérifiait.

Une erreur qui survit signale un exemple manquant. On a donc ajouté à la
déclaration l'attendu « l'échéance relance_expert tombe le 26/03 », et la
même erreur est désormais trouvée :

```text
== Erreur : le délai de relance allongé
   internal/domain/sinistre/sinistre.go
   - DelaiRelanceExpert    = 10 * 24 * time.Hour
   + DelaiRelanceExpert    = 12 * 24 * time.Hour
1 scénario(s) en échec
```

Glisser des erreurs exprès et regarder lesquelles survivent, c'est le
**test par mutation** (*mutation testing*). Des outils le font en grand
(go-mutesting, par exemple), sur des centaines de variantes. Quatre
variantes choisies à la main, sur les règles qui coûtent cher (l'argent
versé, le virement payé deux fois, les délais), en disent déjà beaucoup.
Elles en disent plus que le pourcentage de couverture : avec l'erreur sur
le délai, les lignes concernées étaient couvertes, et pourtant rien ne la
voyait.
