---
title: "V.11.3 Ce que cela coûte, et quand le choisir"
weight: 3
---

# V.11.3 Ce que cela coûte, et quand le choisir

La page précédente a montré que le dossier rangé par ses faits décide
comme avant. Celle-ci mesure ce qu'il en coûte : lire un dossier qui a
beaucoup vécu, refaire une projection, faire évoluer la forme d'un fait,
effacer une donnée personnelle. La démonstration est
[`demo.sh`](demo.sh), sa sortie [`resultats.txt`](resultats.txt).

## Relire un dossier qui a beaucoup vécu

Lire un dossier rangé par ses faits, c'est relire tous ses faits et les
rejouer. Le coût grandit avec leur nombre. Le test gonfle des dossiers en
les relançant chaque jour (un dossier en souffrance, relancé pendant des
années), puis les lit 51 fois, de trois façons : par l'état, par les faits,
et par les faits avec un instantané tous les cent faits.

```text
  1. Lire un dossier : médiane de 51 lectures, en millisecondes
     faits   par l'état   par les faits   faits et instantané
         10         0,23            0,31                  0,37
        100         0,50            0,52                  0,53
      1 000         2,01            2,73                  3,07
     10 000        13,28           14,75                 13,81
     le dossier de 10 000 faits : document 917 ko, instantané 917 ko, faits 145 ko en tout
     dont l'historique, dans le document : 916 ko
```

Les durées varient d'un passage à l'autre, parfois de moitié ; l'ordre
de grandeur, non. Trois constats :

- **Pour un dossier ordinaire, la question ne se pose pas.** Les dossiers
  de six mois ont de 1 à 11 faits (page précédente) : leur lecture prend
  quelques dixièmes de milliseconde, quelle que soit la façon de les
  ranger.
- **Le coût grandit avec le nombre de faits**, mais celui de l'état aussi.
  Le document du dossier porte son historique, une ligne par fait ; à
  10 000 faits, il pèse 917 ko, dont 916 ko d'historique en phrases. Les
  faits, eux, tiennent en 145 ko.
- **L'instantané ne gagne rien ici.** Un instantané est une photo de
  l'état, et l'état de ce dossier contient son historique : la photo pèse
  autant que le document, six fois plus que les faits qu'elle évite de
  relire.

L'instantané paie quand l'état est **petit** et les faits **nombreux** :
le solde d'un compte et ses milliers d'écritures, le stock d'un article et
ses mouvements. Ce n'est pas le cas du dossier de sinistre. Le dépôt sait
en écrire (`ParLesFaits(n)` : un instantané tous les `n` faits), et la
suite de tests tourne aussi avec un instantané tous les deux faits, pour
montrer qu'ils ne changent rien au résultat ; Sinistres n'en a pas besoin.

> [!WARNING]
> Un instantané est un **cache**. Il a sa propre forme
> (`formeInstantane`) : quand le dossier gagne un champ, les instantanés
> d'avant ne le portent pas, et ils doivent être ignorés, puis effacés. Le
> dépôt ne lit qu'un instantané de la forme courante, et rejoue sinon
> depuis le début. Effacer la table `instantanes_sinistres` ne perd rien.

## Refaire la projection

La table `sinistres` est devenue une projection (page précédente). Le test
la casse comme le ferait un bogue, en vidant tous les documents, puis la
refait à partir des seuls faits avec `ReconstruireSinistres`, qui lit les
faits de tous les dossiers par lots, dans l'ordre de `position`, et
réécrit chaque dossier.

```text
  2. La table sinistres abîmée, puis refaite à partir des seuls faits
     552 dossiers ; après le bogue, 0 gardent leur état
     2 341 faits relus, 552 dossiers réécrits, en 0,1 s
     identiques à ceux d'avant le bogue : 552
```

Le résultat est identique au document près, version comprise. C'est la
promesse de l'*event sourcing* : **l'état est une vue**, qui se jette et se
refait, comme le tableau de bord de la page
[V.6.3](../../cqrs/reconstruire/). La démonstration a les mêmes limites que
celle-là : elle refait la table en place, et garde les faits en mémoire.
Sur des millions de dossiers, on construirait une table nouvelle, par
plages de numéros, avant de basculer.

> [!NOTE]
> `position` est attribuée à l'insertion, mais les transactions ne
> valident pas forcément dans cet ordre : une transaction lente peut
> rendre visible la position 1 041 après la 1 042. Une reconstruction
> complète, comme ici, n'y est pas sensible. Une projection **en continu**,
> qui retiendrait « j'ai lu jusqu'à 1 042 », sauterait la 1 041 : elle doit
> relire avec une marge, ou s'appuyer sur l'outbox, comme le tableau de
> bord du chapitre V.6.

## Les faits changent de forme

Un fait est écrit pour toujours, mais le code qui le lit change. L'expertise
en donne l'exemple : la vétusté du chapitre
[VIII.7](../../../deployer/evolution/) ajoute au calcul un montant
**retenu**, après vétusté. Si le dépôt avait existé avant elle, ses
expertises n'auraient pas ce champ. On ne les réécrirait pas (le
déclencheur l'interdit, et c'est voulu) : c'est leur **lecture** qui
s'adapte. Chaque fait porte sa forme, et le dépôt monte une
forme ancienne jusqu'à la courante (« *upcasting* ») :

```go
func monter(t sinistre.TypeEvenement, forme int32, d *faitDoc) error {
	courante := formeDe(t)
	for ; forme < courante; forme++ {
		switch {
		case t == sinistre.EvtExpertise && forme == 1:
			// Avant la vétusté, tout le dommage était retenu.
			d.Retenus = d.Dommages
		default:
			return fmt.Errorf("fait %s : pas de passage de la forme %d à la suivante", t, forme)
		}
	}
	return nil
}
```

Le test écrit dans la table, à la main, ce qu'aurait écrit un programme
d'avant la vétusté : une expertise de forme 1. Puis, sur un autre dossier,
ce qu'écrirait un programme plus récent : une forme 3.

```text
  3. Un fait d'une forme ancienne, un fait d'une forme inconnue
     S-000001, expertise v1 : expertise : dommages 2 000,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 1 700,00 €
     S-000001, état reglement_demande, indemnité 1 700,00 €
     S-000002, expertise v3, écrite par un programme plus récent : sinistre S-000002, fait 2 : fait expertise : forme 3, inconnue de ce programme (il connaît la 2)
```

La forme 1 se relit comme une forme 2 : la ligne d'historique est celle
qu'aurait écrite le programme d'aujourd'hui. La forme 3 est refusée, et
c'est le seul choix honnête : ce programme ne sait pas ce qu'elle veut
dire, et un dossier à moitié compris décide mal. L'erreur dit quoi faire :
déployer d'abord les programmes qui **lisent** la forme nouvelle, ensuite
ceux qui l'**écrivent**. C'est l'ordre déjà suivi pour les événements
publiés, au chapitre [VIII.7.2](../../../deployer/evolution/versions/).

La différence avec les événements publiés est la **durée**. Un événement
publié n'est relu que par les lecteurs en retard, pendant quelques jours ;
un fait sera relu à chaque lecture du dossier, pendant des années. Chaque
forme ancienne reste dans `monter` tant qu'un fait de cette forme existe :
pour toujours, sauf à réécrire tout le dépôt dans un nouveau, ce qui est
une migration lourde.

## Effacer ce qui ne se modifie pas

Mme Martin demande l'effacement de ses données, une fois le délai de
conservation passé. Rangé par son état, le dossier pourrait se réécrire
sans l'IBAN ; rangé par ses faits, il ne se réécrit pas. La réponse est
celle du chapitre [VII.5.3](../../../securiser/donnees/effacer/), pour
les sauvegardes et les journaux qu'on ne réécrit pas non plus : l'IBAN est
**scellé** dans chaque fait sous la clé du contrat, et oublier la clé
l'efface de tous les faits à la fois, sans en modifier aucun.

```text
  4. L'IBAN effacé de faits qui ne se modifient pas
     7 faits ; IBAN scellés : 4, en clair : 0
     la clé du contrat H-1042 oubliée :
     S-000001 rejoué : état regle, indemnité 1 700,00 €, IBAN ""
       17/03 règlement S-000001/R1 demandé : 1 700,00 € sur (IBAN effacé)
       02/04 coordonnées rectifiées : (IBAN effacé)
       02/04 règlement S-000001/R2 demandé : 1 700,00 € sur (IBAN effacé)
     faits en base : 7, inchangés
```

L'IBAN apparaît dans quatre faits sur sept : la déclaration, la
rectification, et les deux demandes de règlement. Les quatre sont
illisibles ; les montants, les dates et les états restent. L'historique,
qui n'est plus qu'une conséquence des faits, dit `(IBAN effacé)` : il ne
peut pas en dire plus que les faits.

Le sceau ne protège que ce qu'on a pensé à sceller. La description du
sinistre, texte libre que l'assurée saisit, ne l'est pas, ni dans le
document du dossier ni dans le fait de déclaration. Rangé par l'état, un
oubli de ce genre se rattrape par une mise à jour ; rangé par les faits, il
se rattrape par une réécriture du dépôt. **L'inventaire des données
personnelles se fait avant le premier fait**, pas après.

## Ce que cela coûte, pour Sinistres

| | Ce qu'on gagne | Ce qu'on paie |
|---|---|---|
| Le passé | toutes les questions, à toute date, en données et non en phrases | rien de plus : les faits pèsent moins que l'historique |
| L'agrégat | une séparation nette : décider, puis appliquer | un fait par changement, et un cas d'`appliquer` pour chacun |
| La lecture | un état qui se refait, des projections qui se reconstruisent | relire et rejouer à chaque fois ; un instantané si l'état est petit |
| L'évolution | les faits ne mentent jamais sur ce qui a été décidé | chaque forme ancienne d'un fait se relit pour toujours |
| Les données personnelles | un effacement par l'oubli de la clé, sans réécriture | rien d'oublié dans l'inventaire, sinon une réécriture du dépôt |
| L'équipe | un modèle proche du métier quand le métier pense en mouvements | une façon de penser à apprendre, et des outils à écrire (la reconstruction, la montée de forme) |

## Quand le choisir

L'*event sourcing* paie quand **le métier pense déjà en faits** : une
comptabilité, où un solde n'est que la somme des écritures et où une
écriture fausse se contre-passe ; un compte client, des mouvements de
stock ; une piste d'audit qu'un régulateur veut pouvoir relire à une date
donnée. Il coûte sans rapporter quand l'agrégat est surtout un formulaire
qu'on corrige, quand personne ne pose de question sur le passé, ou quand
l'équipe découvre en même temps le DDD, les agrégats et la messagerie.

Pour Sinistres, le verdict est entre les deux. Le code est prêt, les tests
passent sur les deux dépôts, les mesures n'interdisent rien. Mais les
questions du médiateur sont rares, et l'historique, le journal publié et
le journal d'audit du chapitre [VII.4](../../../securiser/tracer/) (qui a
décidé quoi, et quand) répondent à presque toutes. Le service de ce livre
garde donc le rangement par l'état ; `ParLesFaits` reste une option,
vérifiée par la suite de tests.

Une chose doit peser dans la décision, et elle n'apparaît dans aucune
mesure : **le passé ne se rattrape pas**. Le jour où Sinistres basculerait,
les dossiers déjà ouverts n'auraient pas de faits, seulement leur état et
leurs phrases d'historique. On pourrait en fabriquer un fait de reprise
(« dossier repris dans cet état, à cette date »), pas retrouver le premier
IBAN de Mme Martin. Choisir l'*event sourcing* tard, c'est le choisir
pour l'avenir seulement.

## Ce qu'il faut retenir du chapitre

- **L'état oublie, les faits non** : une ligne réécrite à chaque commande
  ne garde que le présent ; les outbox s'effacent, le journal publié ne
  porte pas tout. Les faits répondent aux questions de date, et le dossier
  se refait tel qu'il était le 25 mars.
- **Décider, puis appliquer** : la commande décide et enregistre un fait ;
  `appliquer` change l'état sans rien décider. Un fait porte le
  **résultat** de la décision (l'indemnité), pas de quoi la refaire avec
  les règles de demain.
- **Une table suffit** : `(numero, sequence)` pour clé primaire fait le
  verrou optimiste, des déclencheurs interdisent la réécriture, l'état
  devient une projection qui se refait à l'identique (1 808 dossiers sur
  1 808, 552 sur 552).
- **Le coût est ailleurs que dans la lecture** : un dossier ordinaire se
  relit en moins d'une milliseconde, et un instantané n'aide que si l'état
  est petit. Le vrai prix est dans le temps long : chaque forme d'un fait
  se relit pour toujours, et une donnée personnelle non scellée ne
  s'efface plus.
- **C'est une option, à prendre tôt ou pas du tout** : elle paie quand le
  métier pense en mouvements. Sinistres garde son état, l'option testée ;
  et le passé d'avant une bascule resterait en phrases.
