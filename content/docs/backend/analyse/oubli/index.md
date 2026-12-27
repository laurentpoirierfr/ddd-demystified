---
title: "V.14.3 L'oubli jusque dans l'entrepôt"
weight: 3
---

# V.14.3 L'oubli jusque dans l'entrepôt

## La clé oubliée détache les lignes

En décembre, Mme Martin demande l'effacement de ses données. Le chapitre
[VII.5](../../../securiser/donnees/effacer/) y répond en oubliant la clé
de son contrat dans le coffre : ses données scellées, partout où elles
ont été recopiées (événements, projections, sauvegardes), deviennent
illisibles. Restait l'entrepôt.

L'entrepôt n'a jamais eu son nom. Mais ses lignes sont rattachées à elle
par un pseudonyme que le coffre sait recalculer, tant qu'il a la clé. La
démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
oublie la clé de H-1042.

```text
  1. Mme Martin dans l'entrepôt, sous son pseudonyme
     pseudonyme de H-1042 : 468c581738e5094a ; contrat 1 ligne(s), garanties 4, sinistres 1 (1 640,00 €)
  2. Mme Martin demande l'effacement : le coffre oublie la clé de H-1042 (chapitre VII.5)
     le pseudonyme de H-1042, recalculé : coffre : clé oubliée
     les lignes de 468c581738e5094a : contrat 1 ligne(s), garanties 4, sinistres 1 (1 640,00 €)
     la sinistralité de 2026, inchangée : true
```

Rien n'a été retiré de l'entrepôt, et rien n'a besoin de l'être. Les
lignes de `468c581738e5094a` sont toujours là, mais plus personne ne
peut dire qu'elles sont celles de H-1042 : le seul calcul qui relie le
numéro au pseudonyme demande une clé qui n'existe plus. Les statistiques
ne bougent pas d'un centime. C'est la différence entre **supprimer** les
données d'une personne, qui fausse les séries passées, et les
**anonymiser**, qui les garde pour ce qu'elles valent sans désigner
personne.

## L'entrepôt reconstruit

Un entrepôt se reconstruit : un changement de schéma, une erreur de
calcul, une nouvelle table. On le vide, et on relit les journaux depuis
le début. Mais les événements de H-1042 sont toujours dans les journaux,
qui ne se réécrivent pas, et le coffre ne sait plus leur donner un
pseudonyme.

```go
	p, err := e.coffre.Pseudonyme(ctx, contrat, Usage, valeur)
	if !errors.Is(err, coffre.ErrOubliee) {
		return p, err
	}
	// … sinon : un pseudonyme tiré au hasard, gardé en mémoire le temps
	// du chargement, pour relier entre eux les événements de ce contrat.
```

L'entrepôt ne crée jamais de clé. Pour un sujet oublié, il tire un
pseudonyme **éphémère**, qui relie les événements de ce contrat le temps
du chargement, et qui n'est écrit nulle part ailleurs que dans les
lignes : le prochain chargement en tirera un autre.

```text
  3. L'entrepôt reconstruit depuis le début des journaux
     7 021 messages rangés ; 6 pseudonymes demandés pour un contrat oublié, tirés au hasard, gardés nulle part
     les lignes de 468c581738e5094a : contrat 0 ligne(s), garanties 0, sinistres 0 (0,00 €)
     le dégât des eaux du 08/09 (1 640,00 €) est toujours là, sous un autre pseudonyme : true
     la sinistralité de 2026, inchangée : true
```

Quatre événements sont concernés : la souscription, la garantie ajoutée,
et les deux messages du sinistre, qui demandent chacun deux pseudonymes
(le contrat et le dossier) : six en tout. Le dégât des eaux du 8 septembre compte toujours dans la
fréquence de 2026 ; il ne se rattache plus à personne, ni à l'ancien
pseudonyme, ni à un nouveau qu'on pourrait recalculer.

> [!WARNING]
> Un pseudonyme qui ne se recalcule plus ne rend pas les lignes anonymes
> à coup sûr : leurs autres colonnes restent des quasi-identifiants
> (page [V.14.2](../pseudonymes/)). La tranche plutôt que la valeur
> exacte, et des cases qu'on ne publie pas en dessous d'un seuil, restent
> nécessaires après l'oubli comme avant. L'oubli de la clé coupe le lien
> direct ; la minimisation empêche de le refaire.

## Ce qu'il faut retenir du chapitre

- **L'analyse a son propre contexte.** Les actuaires ne lisent pas les
  bases des services : un entrepôt à part, nourri par les événements
  publiés, avec des tables faites pour compter. Les événements sont un
  contrat public et versionné ; la capture des changements recopie un
  schéma interne et tout ce qu'il contient.
- **Un consommateur d'analyse reste un consommateur.** Il lit en lecteur
  tolérant, chaque message une fois, et sait dire ce qu'il ignore : ici,
  les suspensions et les avenants rétroactifs, une limite à connaître.
- **Une empreinte n'est pas un pseudonyme.** Un identifiant à petit
  espace se retrouve en essayant toutes ses valeurs. Le pseudonyme est un
  HMAC, dérivé d'une clé secrète, et propre à un usage pour que deux jeux
  de données ne se croisent pas.
- **Ce qui identifie n'est pas que le nom.** Une valeur exacte, une
  petite case d'un tableau, un total publié à côté d'un détail désignent
  quelqu'un. Minimiser (la tranche plutôt que la valeur), masquer les
  petites cases, et se méfier des différences entre tableaux.
- **Les clés du coffre portent l'oubli jusque dans l'entrepôt.**
  Pseudonymes dérivés de la clé du contrat : la clé oubliée, les lignes
  restent et les statistiques avec elles, mais plus rien ne les rattache
  à la personne, même après une reconstruction depuis les journaux.
