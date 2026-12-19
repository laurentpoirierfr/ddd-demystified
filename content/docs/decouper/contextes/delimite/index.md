---
title: "III.2.2 Le contexte délimité"
weight: 2
---

# III.2.2 Le contexte délimité

## Une frontière, un modèle, un langage

Eric Evans définit le **contexte délimité** comme la frontière explicite à
l'intérieur de laquelle un modèle s'applique. À l'intérieur, chaque terme du
langage a un seul sens, chaque règle s'applique sans exception, et une seule
équipe fait évoluer le modèle. À l'extérieur, d'autres contextes ont leurs
propres modèles, éventuellement avec les mêmes mots.

Un contexte délimité est à la fois :

- une frontière **linguistique** : le glossaire du
  [chapitre II.5](../../../explorer/langage/) est rangé par contexte ;
- une frontière **de modèle** : les types, les règles, les invariants ;
- une frontière **d'équipe** : une équipe en est propriétaire
  (chapitre III.4) ;
- souvent une frontière **technique** : un module, un service, une base,
  sans que ce soit obligatoire.

## Le contrat, contexte par contexte

Sans modèle unique, chaque contexte écrit le contrat dont il a besoin, avec
ses mots ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Modèle unique : 1 type, 23 champs
Modèle par contexte :
  souscription  Contrat           6 champs
      Numero, Souscripteur, Risque, Devis, Tarif, Intermediaire
  souscription  Risque            4 champs
      Adresse, Bien, Surface, Score
  contrats      Contrat          10 champs
      Numero, Assure, Adresse, Garanties, PrimeAnnuelle,
      Fractionnement, Effet, Echeance, Avenants, Resiliation
  contrats      Avenant           2 champs
      Effet, Objet
  contrats      Resiliation       2 champs
      Fin, Motif
  sinistres     ContratCouvrant   6 champs
      Numero, Assure, Bien, Debut, Fin, Garanties
  sinistres     Garantie          2 champs
      Franchise, Plafond
  comptabilite  Engagement        5 champs
      Contrat, Compte, Prime, Commission, Provision
```

Chaque modèle est petit, et dit des choses que le modèle unique taisait :

- pour la **souscription**, le contrat porte un *souscripteur* et un
  *risque* évalué ; le mot « assuré » n'y apparaît pas encore ;
- pour les **contrats**, la résiliation est un objet (`Resiliation`, avec
  sa date et son motif), absent tant que le contrat court, au lieu de trois
  champs dont deux restaient vides ;
- pour les **sinistres**, le contrat s'appelle `ContratCouvrant` : c'est la
  copie datée des garanties décidée au
  [chapitre II.3](../../../explorer/conception/frontieres/), avec la
  franchise et le plafond de chaque garantie ;
- pour la **comptabilité**, ce n'est même plus un contrat, c'est un
  `Engagement`, qui ne connaît du contrat que son numéro.

## Ce qui relie les contextes

Les quatre modèles partagent une seule chose : le **numéro de contrat**,
l'identifiant qui permet de dire « nous parlons du même contrat ». Le reste
circule entre les contextes par des moyens explicites : un événement
(« contrat souscrit », « avenant émis »), un appel d'API, une copie datée.
La carte des contextes du chapitre III.3 décrit ces relations.

> [!TIP]
> Le même nom de type dans deux contextes (`souscription.Contrat`,
> `contrats.Contrat`) n'est pas un doublon à factoriser. Ce sont deux
> modèles différents qui portent le même mot, chacun dans son contexte.
> Les fusionner recréerait le modèle unique.

## Le contexte n'est pas le service

Un contexte délimité est une frontière de modèle, pas forcément une
frontière de déploiement. Les quatre paquets de la démonstration vivent dans
un même module Go ; ils pourraient être quatre modules d'un monolithe, ou
quatre services. Ce qui compte, c'est que chacun ait son modèle, et que les
autres ne puissent pas y toucher directement. En Go, des paquets distincts,
des champs non exportés et des dépendances à sens unique suffisent à faire
respecter la frontière dans un seul binaire.

Suite : [Trouver les frontières](../frontieres/).
