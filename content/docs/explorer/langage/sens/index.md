---
title: "II.5.1 Un mot, un sens, par contexte"
weight: 1
---

# II.5.1 Un mot, un sens, par contexte

## Le langage omniprésent

Le langage omniprésent est un vocabulaire **commun** au métier et aux
développeurs, **précis** (chaque mot a une définition), et **employé
partout** : dans les ateliers, les tickets, les tests, le code, l'API, les
écrans. Ce n'est pas un jargon technique imposé au métier, ni le jargon du
métier recopié tel quel : c'est un langage construit ensemble, pendant les
ateliers, et corrigé chaque fois qu'un malentendu apparaît.

Son effet se voit à la conversation. Quand la gestionnaire dit « la prise en
charge est décidée », le développeur sait quel événement, quelle méthode et
quel test sont en jeu. Il n'a rien à traduire, donc rien à mal traduire.

## Les synonymes

Le premier travail est de choisir **un** mot par notion. Sur le mur de la vue
d'ensemble, « Contrat souscrit » et « Police émise » désignaient le même fait ;
dans le code, `Couverture` et `Garantie` la même chose. Le groupe en garde un,
et note l'autre comme **interdit** : on ne l'emploie plus pour cette notion.

Les interdits ne sont pas des fautes de langue. « Police » est un mot correct
de l'assurance ; la compagnie choisit simplement « contrat » pour éviter que
deux mots circulent. Le choix compte moins que son application partout.

## Le piège de la traduction

L'anglais pose un piège particulier. Le mot *claim*, très courant dans les
logiciels d'assurance, se traduit spontanément par « réclamation ». Or, à la
compagnie comme dans la plupart des assurances françaises, une
**réclamation** est la contestation d'une décision par l'assuré : une
plainte, presque un litige. Un écran « Mes réclamations » qui liste les
dossiers de sinistre annonce à l'assuré un conflit qui n'existe pas.

Le glossaire tranche : le dossier de sinistre s'appelle `DossierSinistre`,
*claim* est interdit, et « réclamation » garde son sens métier, avec son
propre terme.

## Les homonymes, et le contexte

Le glossaire de la compagnie contient un mot défini deux fois
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Glossaire : 12 termes dans 4 contextes
Homonyme « Contrat » :
  - contrats : l'engagement en vigueur, avec ses conditions particulières et ses avenants
  - souscription : le devis accepté, au moment de la signature
```

Ce n'est pas une erreur du glossaire. Pour la souscription, le contrat est
l'aboutissement d'un devis : un tarif accepté, une signature. Pour la gestion
des contrats, c'est un engagement qui vit des années, avec ses avenants et
ses échéances. Les deux sens sont justes, chacun dans son métier.

Le DDD ne cherche donc pas un langage unique pour toute la compagnie : ce
serait impossible, et le chercher produit des définitions si générales
qu'elles ne disent plus rien. Il cherche un langage **par contexte** : à
l'intérieur d'une frontière, chaque mot a un seul sens ; d'un contexte à
l'autre, le même mot peut changer de sens, et c'est même un indice qu'on a
franchi une frontière. Ce sont les **contextes délimités** de la
[partie III](../../../decouper/).

> [!TIP]
> Quand deux experts se disputent la définition d'un mot, demandez d'abord
> s'ils parlent du même contexte. Souvent, les deux ont raison, et le
> désaccord révèle une frontière.

Suite : [Le glossaire vivant](../glossaire/).
