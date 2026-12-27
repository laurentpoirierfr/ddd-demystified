---
title: "V.9.2 Corriger une grille sans réécrire le passé"
weight: 2
---

# V.9.2 Corriger une grille sans réécrire le passé

## La version suivante, plutôt que la correction en place

Le 5 janvier, l'actuaire découvre l'erreur : la zone 3 de la grille 2027
vaut 140 % au lieu de 135 %. Le geste naturel est un `UPDATE` sur la ligne
de la grille. Il corrige les devis de demain, et rend faux tous ceux
d'hier : le devis de M. Garnier dit 286,81 €, et plus rien dans la base ne
donne 286,81 €.

Une grille publiée est un **fait** : à tel instant, la compagnie a annoncé
tels nombres pour les contrats qui prennent effet à partir de telle date.
On ne corrige pas un fait, on en publie un autre. `Corriger` prépare la
**version suivante** de la même grille, avec le même `Depuis`, d'autres
paramètres, et la raison de la correction :

```go
func Corriger(publiees []Grille, depuis time.Time, p Parametres, motif string, maintenant time.Time) (Grille, error) {
	…
	return Grille{Nom: nom, Version: derniere + 1, Depuis: depuis, PublieeLe: maintenant.UTC(), Motif: motif, Parametres: p}, nil
}
```

`Choisir` fait le reste : pour un effet au 1er janvier, la version 2 l'emporte
sur la version 1, mais seulement pour un calcul fait **après** sa
publication. La démonstration, [`demo.sh`](demo.sh), le montre d'abord dans
le domaine :

```text
== une correction ne refait pas le passé (le domaine)
  le 05/01/2027, correction publiée : habitation 2027, version 2 (zone 3 : 135 % et non 140 %)
    devis du voisin, le 06/01, même risque : habitation 2027, version 2, 279,17 €
  le 10/01, le prospect demande pourquoi son devis du 20/12 vaut plus :
    grille du devis            : habitation 2027, version 1
    prime du devis             : 286,81 €
    refaite avec cette grille  : 286,81 €, à l'identique : true
    grille d'aujourd'hui       : habitation 2027, version 2, 279,17 €
    devis encore valable       : true (jusqu'au 19/01/2027)
--- PASS: TestUneCorrectionNeRefaitPasLePasse
PASS
```

Le voisin, le 6 janvier, obtient 279,17 € avec la version 2. Le devis de
M. Garnier n'a pas bougé : il garde l'identifiant de sa grille, et
`Expliquer` refait son calcul avec elle.

## Expliquer un devis après coup

L'explication répond aux trois questions du téléphone : quelle grille a
calculé ce devis, le calcul se refait-il, et que dirait-on aujourd'hui ?

```go
func Expliquer(d Devis, g Grille, grilles []Grille, maintenant time.Time) (Explication, error) {
	if g.ID != d.GrilleID {
		return Explication{}, fmt.Errorf("devis %s : grille %d, pas %d", d.ID, d.GrilleID, g.ID)
	}
	refait, lignes := g.Calculer(d.Risque)
	e := Explication{Devis: d, Refait: refait, AIdentique: refait == d.Prime && egales(lignes, d.Lignes)}
	if actuelle, err := Choisir(grilles, d.Effet, maintenant); err == nil {
		e.Aujourdhui = actuelle.Ref()
		e.PrimeAujour, _ = actuelle.Calculer(d.Risque)
	}
	return e, nil
}
```

`AIdentique` compare la prime **et** chaque ligne. Un écart ne devrait
jamais arriver : il voudrait dire que le code du calcul a changé sans que
la grille change, ce qui est exactement le bogue qu'on veut voir. La règle
qui en découle : **un changement de calcul est une nouvelle grille**. Si
le minimum de prime devient un plancher par zone, c'est un nouveau
paramètre, et une nouvelle version.

Ce que la compagnie fait de l'écart de 7,64 € n'est pas l'affaire du
code : honorer le devis signé, appliquer la grille corrigée au contrat,
faire un geste commercial. Le service donne les faits qui permettent de
décider, et la date jusqu'à laquelle la compagnie s'est engagée sur le
prix (`ExpireLe`, trente jours).

## Les grilles et les devis en base

La migration [`000006_tarif`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/migrations/000006_tarif.up.sql)
ajoute deux tables. `grilles` range chaque version sur sa ligne, avec
une contrainte d'unicité sur `(nom, depuis, version)` et les paramètres en
`jsonb` : leur forme est celle du domaine, et une grille se lit toujours
entière. `devis` garde le risque, la clé étrangère vers la grille, la
prime en centimes et les lignes du calcul :

```text
== les grilles et le devis en base
  les grilles :
    id 1  version 1  depuis le 01/01/2026  publiée le 15/12/2025 09h  zone 3 : 130 %  « grille de l'année »
    id 2  version 1  depuis le 01/01/2027  publiée le 15/12/2026 09h  zone 3 : 140 %  « grille de l'année »
    id 3  version 2  depuis le 01/01/2027  publiée le 05/01/2027 14h  zone 3 : 135 %  « zone 3 : 135 % et non 140 % »
  le devis du 20/12/2026 :
    effet le 01/01/2027  grille_id 2  prime 28681 centimes  4 lignes  expire le 19/01/2027
  le 10/01/2027, son explication : habitation 2027, version 1 refaite 286,81 €, à l'identique true ; aujourd'hui habitation 2027, version 2, 279,17 €
--- PASS: TestLesGrillesEtLesDevisEnBase
PASS
```

Le devis cite la grille 2 ; la grille 3 est venue après, et ne le touche
pas. Les montants sont en centimes, comme partout en base : la conversion
se fait dans l'adaptateur ([`tarif.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/tarif.go)),
qui a sa propre forme JSON plutôt que celle des types du domaine, pour
qu'un renommage dans le code ne casse pas les documents déjà écrits.

## Une grille publiée ne bouge plus

Le domaine ne modifie jamais une grille ; un script de maintenance, si.
La base ferme cette porte avec un déclencheur :

```sql
CREATE FUNCTION grille_immuable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'grille % publiée : elle ne se modifie pas, publiez une nouvelle version', OLD.id
        USING ERRCODE = 'restrict_violation';
END;
$$;

CREATE TRIGGER grilles_immuables BEFORE UPDATE OR DELETE ON grilles
    FOR EACH ROW EXECUTE FUNCTION grille_immuable();
```

```text
== une grille publiée ne bouge plus
  UPDATE grilles SET parametres = jsonb_set(parametres, '{zones,3}', '135') WHERE version = 1 AND depuis = '2027-01-01'
    refusé (23001) : grille 2 publiée : elle ne se modifie pas, publiez une nouvelle version
  DELETE FROM grilles WHERE depuis = '2027-01-01'
    refusé (23001) : grille 2 publiée : elle ne se modifie pas, publiez une nouvelle version
--- PASS: TestUneGrillePublieeNeBougePas
PASS
```

Le message dit quoi faire à la place. Le déclencheur arrête une erreur, pas
un administrateur décidé : le propriétaire du schéma peut le désactiver. Le
chapitre [VII.4](../../../securiser/tracer/) applique la même idée au journal
d'audit avec des droits retirés au compte du service ; les deux se
complètent.

## Les grilles de référence, avec le schéma

Une base neuve n'a aucune grille, et sans grille aucun devis ne se fait.
Les grilles de référence sont des **données de référence** : elles sont
publiées par la même étape que les migrations (`-migrate`, ou la migration
automatique en développement), par le compte propriétaire du schéma, et
seulement si la base n'en a aucune. Le service, au démarrage, ne les écrit
pas : son compte n'a pas à publier de tarif.

Les corrections suivantes passent par l'API, réservées aux gestionnaires,
et chacune garde son motif et son instant : la table des grilles est
l'historique du tarif.
