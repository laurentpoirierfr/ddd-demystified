---
title: "V.2.3 Un agrégat par transaction"
weight: 3
---

# V.2.3 Un agrégat par transaction

## La règle

Vaughn Vernon la formule ainsi : **une transaction ne modifie qu'un
agrégat**. Le chapitre IV.2 a tracé les frontières de l'agrégat `Contrat`
pour qu'il garde seul ses invariants ; la transaction est la traduction
technique de cette frontière. Dans le service, elle tient dans
`ContratService.tenter` : lire un contrat, lui passer la commande,
l'enregistrer avec ses événements, et rien d'autre.

Trois conséquences :

- **Le verrou est l'agrégat entier** : la version porte sur la ligne
  racine ; deux commandes sur deux garanties différentes du même contrat se
  gênent, parce qu'elles pourraient ensemble enfreindre un invariant (le
  plafond de l'une, la valeur du bien de l'autre).
- **Deux contrats ne se gênent jamais** : aucune transaction ne touche deux
  agrégats, donc aucune ne verrouille les deux.
- **L'événement est dans la même transaction** : une commande refusée par
  le verrou n'a rien publié.

## Huit conseillers sur un même contrat

Le test de la démonstration lance huit conseillers en même temps,
vingt-cinq commandes chacun ; chaque commande ajoute 10 € au plafond dégât
des eaux. Sur un même contrat d'abord, puis chacun sur le sien
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== 8 conseillers × 25 commandes « plafond + 10 € »
  contrats modifiés           : 1
  commandes                   : 200
  réussies / refusées (409)   : 82 / 118
  écritures tentées           : 502, dont 420 en conflit
  plafonds = départ + 10 € × réussies : true
  versions gagnées = réussies         : true
  événements = réussies               : true
  contrats modifiés           : 8
  commandes                   : 200
  réussies / refusées (409)   : 200 / 0
  écritures tentées           : 200, dont 0 en conflit
  plafonds = départ + 10 € × réussies : true
  versions gagnées = réussies         : true
  événements = réussies               : true
```

Les nombres de conflits changent d'un passage à l'autre (de 79 à 84
commandes réussies sur cinq autres passages) ; les trois invariants, jamais :

- **aucune modification perdue** : le plafond final vaut exactement le
  départ plus 10 € par commande réussie ;
- **aucune version sautée** : la version a gagné un point par commande
  réussie ;
- **aucun événement fantôme** : l'outbox contient exactement un événement
  par commande réussie, aucun pour les centaines d'écritures refusées.

Sur huit contrats distincts, les mêmes 200 commandes passent toutes, sans
un seul conflit. La contention n'est pas une propriété de la base ; elle
vient de huit personnes qui écrivent le même agrégat.

## Relancer la commande, pas la requête

Quand `EnregistrerContrat` ne touche aucune ligne, le service relance la
commande jusqu'à trois fois. Il ne rejoue pas l'écriture : il **relit** le
contrat et **redemande au domaine** de décider, sur l'état à jour. Dans la
démonstration, la commande « plafond + 10 € » relue s'applique au nouveau
plafond ; une commande que l'état nouveau rendrait invalide (une garantie
retirée entre-temps) serait refusée par le domaine, et non écrite à
l'aveugle.

La relance n'a lieu que si l'appelant n'a pas fondé sa demande sur une
version précise. Avec `If-Match: "3"`, la conseillère a décidé en voyant la
version 3 ; si le contrat est en version 4, c'est à elle de revoir sa
décision, et l'API répond 412 sans relancer. Le service distingue donc
deux erreurs : `ErrConflit`, une course entre deux écritures que le service
peut absorber, et `ErrVersionPerimee`, une décision humaine prise sur un
état dépassé.

Trois essais suffisent quand les conflits sont rares, ce qui est le cas
normal : un contrat d'assurance n'est pas modifié par huit personnes dans la
même seconde. Si une démonstration comme celle-ci reflétait la réalité, le
remède ne serait pas plus d'essais mais un autre découpage : un agrégat
plus petit, ou des demandes mises en file et traitées une à une.

## Ce qui ne tient pas dans une transaction

Quand Mme Martin résilie son contrat, les dossiers de sinistre encore
ouverts doivent être signalés au gestionnaire. La tentation est de le
faire dans la même transaction : résilier le contrat **et** marquer les
dossiers. Ce serait modifier deux agrégats, et même deux contextes : les
dossiers appartiennent au contexte Sinistres, avec sa propre base.

La règle impose l'autre chemin : la transaction résilie le contrat et
écrit `contrat.resilie.v1` dans l'outbox ; le contexte Sinistres reçoit
l'événement et met à jour ses dossiers, dans sa propre transaction, un peu
plus tard. C'est la **cohérence à terme** entre agrégats, la cohérence
immédiate restant réservée à l'intérieur d'un agrégat. Le chapitre V.4
construit ce chemin, et la question de ce qui se passe s'il échoue.

## Ce qu'il faut retenir du chapitre

- **Un agrégat se lit et s'écrit d'un bloc** : deux tables, une ligne
  racine qui porte la version, les garanties réécrites ensemble, les
  invariants revérifiés à la lecture.
- **Une liste charge les enfants en une requête** : `ANY($1)` sur les
  numéros de la page, 2 requêtes au lieu de 40 pour vingt contrats.
- **Le SQL est écrit, le Go est généré** : migrations embarquées et
  jamais modifiées, requêtes nommées vérifiées par sqlc contre le schéma,
  mais exécutées quand même par les tests, car sqlc ne voit pas tout.
- **Une transaction ne modifie qu'un agrégat** : sous concurrence, aucune
  modification perdue et aucun événement sans modification ; la contention
  ne naît que d'écritures sur le même agrégat.
- **Un conflit relance la commande sur l'état relu**, pas l'écriture ; une
  décision prise sur une version dépassée revient à la personne (412), et
  ce qui touche un autre agrégat passe par un événement.
