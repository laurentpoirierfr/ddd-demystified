---
title: "V.13.2 Le sceau de la compagnie"
weight: 2
---

# V.13.2 Le sceau de la compagnie

## Signer l'empreinte

Un PDF se retouche en quelques secondes. Pour qu'un destinataire sache
qu'une attestation vient de la compagnie et n'a pas changé d'un octet, la
compagnie la **scelle** : elle signe son empreinte avec une clé privée
qu'elle seule détient, et publie la clé publique qui permet à chacun de
vérifier.

Le
[sceau](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/document/sceau.go)
de l'exemple est une signature Ed25519, de la bibliothèque standard de Go,
sur un message qui réunit l'empreinte du document, la date et le nom de la
clé :

```go
func message(empreinte string, le time.Time, kid string) []byte {
	return []byte(strings.Join([]string{"document", empreinte, le.UTC().Format(time.RFC3339), kid}, "\x1f"))
}
```

La signature accompagne le document, elle ne le contient pas : elle
s'archive à côté de lui. Le mot `document` en tête du message empêche
qu'une signature faite pour autre chose, avec la même clé, passe pour le
sceau d'un document.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
scelle l'attestation du 15 mars, puis essaie de la tromper.

```text
  1. L'attestation du 15/03 et son sceau
     clé sceau-2026, publique 07af0a8243e248f0… (32 octets)
     signée le 15/03/2026 10:00, signature fb81d49386a69053… (64 octets)
     vérifiée : valide
  2. Ce que le sceau refuse
     le plafond porté à 9 000 € dans le PDF (1630 octets, même taille) : sceau invalide : le document ou sa date ont changé depuis la signature
     la date de la signature avancée au 10/03 : sceau invalide : le document ou sa date ont changé depuis la signature
     vérifiée avec une autre clé publique : sceau invalide : le document ou sa date ont changé depuis la signature
```

Un seul octet changé, `2` devenu `9` dans le plafond, et le sceau tombe.
La date est couverte elle aussi : on ne fait pas passer une attestation
de mars pour une attestation d'une autre date. Quant à la clé publique,
c'est elle que le destinataire doit obtenir par un canal sûr, le site de
la compagnie par exemple : une clé publique trouvée dans le document
même ne prouverait rien.

## La clé qui change

Une clé de sceau ne sert pas éternellement : on la change par
précaution, chaque année ou quand un détenteur s'en va. Mais une
attestation de mars doit rester vérifiable en 2030. Le **trousseau** garde
donc les clés retirées, chacune avec la période où elle signait.

```go
	case s.Le.Before(c.Du) || (!c.Au.IsZero() && !s.Le.Before(c.Au)):
		return fmt.Errorf("%w : la clé %s ne signait pas le %s", ErrSceau, s.Kid, s.Le.Format("02/01/2006"))
```

```text
  3. Le 01/07, la clé change : sceau-2026b ; sceau-2026 ne signe plus, mais reste au trousseau
     l'attestation du 15/03 : valide
     signée le 15/09 avec sceau-2026b : valide
     signée le 15/09 avec sceau-2026 : sceau invalide : la clé sceau-2026 ne signait pas le 15/09/2026
```

Le nom de la clé (`kid`, *key identifier*, le même champ que dans
l'en-tête des jetons OpenID Connect du chapitre
[VII.2](../../../securiser/authentifier/)) voyage avec la signature : le
vérificateur sait quelle clé publique prendre.

## La clé volée

Le 20 octobre, on apprend que l'ancienne clé a fuité. Elle est révoquée :
toute signature datée d'après le 20 octobre est refusée. Le faussaire,
lui, n'est pas pressé.

```text
  4. Le 20/10, on apprend que sceau-2026 a fuité ; elle est révoquée au 20/10
     une attestation fabriquée avec la clé volée, plafond dégât des eaux 50 000,00 €,
     datée par le faussaire du 10/03 : valide
     la même, datée du 25/10 : sceau invalide : la clé sceau-2026 ne signait pas le 25/10/2026
```

La signature antidatée au 10 mars est **valide**. Rien dans les
mathématiques ne peut l'éviter : la date d'une signature est celle que
déclare le signataire, et le faussaire a la clé. La révocation n'arrête
que les signatures qu'on date honnêtement d'après elle.

C'est la limite du sceau seul : il prouve **l'origine** (qui détenait la
clé) et **l'intégrité** (rien n'a changé), jamais **la date**. Pour la
date, il faut un témoin que le signataire ne contrôle pas. C'est ce que
fait un **horodatage** par un tiers (le protocole RFC 3161 : une autorité
d'horodatage signe l'empreinte et l'heure qu'elle lit à sa propre
horloge), et c'est ce que fera, à l'intérieur de la compagnie, le journal
d'audit de la page suivante.

## Ce qu'est une signature qualifiée

Le règlement européen eIDAS distingue la **signature électronique**
d'une personne et le **cachet électronique** d'une organisation ; le
sceau de ce chapitre est, dans l'esprit, un cachet. Le niveau **qualifié**,
celui dont la valeur juridique est présumée, demande :

- un certificat délivré par un prestataire de confiance qualifié, qui a
  vérifié l'identité de la compagnie ;
- une clé gardée dans un dispositif qualifié (un module matériel), d'où
  elle ne sort pas ;
- une signature **dans** le PDF, au format PAdES, que les lecteurs de PDF
  savent vérifier, avec un horodatage qualifié.

Rien de cela ne se code dans un exemple : cela s'achète, à un prestataire.
Ce que montre ce chapitre reste vrai sous un cachet qualifié : on signe
une empreinte, la clé change, une clé peut fuir, et la date se prouve par
un tiers.

> [!WARNING]
> La clé privée du sceau est le bien le plus précieux de ce chapitre :
> qui la détient fait des attestations que personne ne distingue des
> vraies. Elle ne vit ni dans le dépôt de code, ni dans une variable
> d'environnement lisible par tous les conteneurs. Dans le cluster, elle
> irait dans un service de gestion de clés qui signe sans la livrer,
> comme le coffre du chapitre [VII.5](../../../securiser/donnees/chiffrer/).
> L'exemple la tire de son nom, pour que la démonstration donne les
> mêmes signatures à chaque passage : à ne jamais reproduire.
