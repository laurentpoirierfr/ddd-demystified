---
title: "VI.4.3 Où tester quoi"
weight: 3
---

# VI.4.3 Où tester quoi

## Quatre niveaux

L'espace assuré a maintenant quatre niveaux de tests, du plus bas au plus
haut :

| Niveau | Ce qu'il vérifie | Ce qu'il remplace par un faux |
|---|---|---|
| le domaine de Sinistres (chapitre V.7) | les règles : franchise, plafond, cycle de vie | rien : du Go pur |
| le BFF et ses contrats (VI.1, VI.3) | la composition, la traduction, le contrat publié, le langage de Sinistres | Contrats et Sinistres, par des serveurs de test |
| les composants (VI.4.1) | les promesses de l'écran | le BFF, par un faux typé par le contrat |
| les parcours (VI.4.2) | les trajets de l'assuré à travers les contextes | rien : le vrai système |

La règle habituelle, la « pyramide des tests », dit d'en écrire beaucoup en
bas et peu en haut. Elle se justifie mieux qu'elle ne s'affirme. La
démonstration de cette page injecte six bogues plausibles, un par un, dans
une copie jetable du dépôt, et passe les quatre niveaux sur chacun
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)).

## Ce que coûte chaque niveau

```text
== Sans bogue : chaque niveau, ses tests et sa durée (compilation comprise)
  domaine        33/33 tests réussis     0.3 s
  bff            64/64 tests réussis     2.1 s
  composants     18/18 tests réussis     3.0 s
  parcours         3/3 tests réussis    15.5 s
```

Trois parcours prennent cinq fois plus de temps que dix-huit composants, et
cinquante fois plus que trente-trois tests du domaine. Le gros du temps
n'est même pas dans les tests : il faut construire l'application, démarrer
PostgreSQL, Redpanda, NATS et cinq services. Ces durées sont prises sur
une seule machine et varient d'une exécution à l'autre (pour les parcours,
de 15,1 à 18,4 s sur les quatre passages de la mise au point) ; c'est
l'ordre de grandeur qui compte. Et le coût d'un parcours ne
se mesure pas qu'en secondes : il échoue aussi quand un port est pris ou
qu'un service démarre lentement, ce qui n'est pas un bogue de l'espace
assuré.

## Qui attrape quoi

![Six bogues et quatre niveaux de tests : qui attrape quoi](niveaux.svg)

```text
  une clé neuve après une erreur
      domaine      passe
      bff          passe
      composants   ATTRAPÉ (17/18 tests réussis)
      parcours     passe
  les refus restent en bas du formulaire
      domaine      passe
      bff          passe
      composants   ATTRAPÉ (16/18 tests réussis)
      parcours     ATTRAPÉ (2/3 tests réussis)
  le suivi s'arrête après un rechargement
      domaine      passe
      bff          passe
      composants   ATTRAPÉ (17/18 tests réussis)
      parcours     passe
```

Les trois bogues de l'écran sont attrapés par les composants, et deux
d'entre eux échappent aux parcours. La clé neuve après une erreur ne se
voit que si le réseau flanche, et aucun parcours ne coupe le réseau : ce
serait possible, mais lent et fragile, alors que le faux BFF le fait en une
ligne. Le suivi qui s'arrête est plus subtil. Le parcours voit bien
« réglé » : chaque changement d'état relance le suivi, et la saga passe par
plusieurs états en moins d'une seconde chacun. Le bogue ne se montre que
quand un dossier reste dans un état plus longtemps qu'un rechargement,
comme dans le test de composant, dont l'horloge simulée tient le dossier
trois rechargements « en expertise ». Le parcours ne dit pas que l'écran
est juste ; il dit que ce trajet-là, à cette vitesse-là, passe.

```text
  le BFF perd le motif d'un refus
      domaine      passe
      bff          ATTRAPÉ (63/64 tests réussis)
      composants   passe
      parcours     ATTRAPÉ (2/3 tests réussis)
  le BFF renomme un champ, sans régénérer
      domaine      passe
      bff          ATTRAPÉ (63/64 tests réussis)
      composants   passe
      parcours     ATTRAPÉ (2/3 tests réussis)
  Sinistres oublie la franchise
      domaine      ATTRAPÉ (28/33 tests réussis)
      bff          passe
      composants   passe
      parcours     ATTRAPÉ (2/3 tests réussis)
```

Les trois autres sont hors de l'écran, et les composants n'y peuvent
rien : leur faux BFF répond ce qu'on lui dit, motif et franchise compris.
Le domaine attrape la franchise, par cinq de ses tests (chapitre V.7) ; le
BFF attrape le champ renommé, par le test de son contrat (VI.3). Les
parcours attrapent les trois, sans savoir où chercher : un parcours rouge
dit qu'un trajet est cassé, le niveau bas dit pourquoi.

## Le trou que les parcours ont trouvé

Le premier passage de cette démonstration ne donnait pas tout à fait ce
résultat. Le BFF qui perdait le motif d'un refus passait ses 63 tests :
aucun ne regardait le motif, et seuls les parcours voyaient le bogue. Le
test du BFF vérifiait la traduction d'un dossier réglé, qui n'a pas de
motif.

C'est l'usage le plus précieux d'un parcours qui échoue sans qu'un niveau
plus bas échoue avec lui : il désigne un **trou** dans les tests rapides.
On ne le comble pas par un parcours de plus, mais par le test qui manquait,
au niveau où le bogue vit. Ici, un test du BFF qui vérifie chaque champ
traduit, sur un dossier refusé :

```go
attendu := Sinistre{Numero: "S-000002", Nature: "vol", Survenu: "2026-04-02", Etat: "refuse",
	Motif: "contrat H-1042, vol : garantie non souscrite", Depuis: time.Date(2026, 4, 2, 9, 0, 0, 0, time.UTC)}
if got := e.Sinistres[0]; got != attendu {
	t.Errorf("le BFF traduit\n  %+v\nau lieu de\n  %+v", got, attendu)
}
```

Le BFF compte désormais 64 tests, et le motif perdu est attrapé en deux
secondes au lieu de quinze, avec le champ en cause sous les yeux.

## Une règle pour l'espace assuré

Le tableau donne la règle, pour ce système :

- **chaque règle au niveau où elle vit** : la franchise dans le domaine, la
  traduction dans le BFF, la clé d'idempotence dans le composant ;
- **peu de parcours**, un par trajet qui traverse des contextes, pour
  vérifier que les niveaux s'emboîtent, pas pour refaire leurs tests ;
- **un parcours rouge sans test bas rouge est un trou** : écrire le test
  qui manquait, en bas ;
- **un contrat typé relie les niveaux** : le faux BFF des composants et le
  vrai BFF obéissent au même contrat, ce qui rend le faux digne de
  confiance.

## Ce qu'il faut retenir du chapitre

- **Tester ce que voit l'assuré** : chercher par libellé et par rôle, pas
  par classe CSS. Le test du refus a ainsi révélé un message que le lecteur
  d'écran ne reliait pas à son champ.
- **Un faux BFF typé par le contrat** : les données de test cessent de
  compiler avec l'écran quand le contrat change. Avec une horloge simulée,
  les 60 s du suivi passent en millisecondes ; 18 tests en 2 s.
- **Peu de parcours, devant le vrai système** : trois, un par trajet qui
  traverse les contextes, avec des expectations qui se répètent au lieu
  d'attentes fixes.
- **Chaque niveau a ses angles morts** : les composants ne voient ni la
  franchise ni le motif ; les parcours ne voient ni la clé neuve après une
  erreur, ni le suivi qui s'arrête. Aucun niveau ne suffit seul.
- **Un parcours rouge sans test bas rouge désigne un trou** : on le comble
  en bas. Le motif perdu, vu d'abord par les seuls parcours, est attrapé
  aujourd'hui en deux secondes par le BFF.
