---
title: "VI.1.2 Composer pour l'écran"
weight: 2
---

# VI.1.2 Composer pour l'écran

## Un écran, deux contextes

L'écran « mon contrat » montre le contrat de Mme Martin et ses sinistres. Le
contrat vient de Contrats, les sinistres de Sinistres : deux contextes, deux
services, deux langues (chapitre III.2). Aucun des deux ne sert cet écran tel
quel, et c'est voulu : Contrats ne sait rien des sinistres, Sinistres ne
garde du contrat que sa couverture (chapitre V.4).

Quelqu'un doit assembler. Si c'est le navigateur, l'écran fait deux appels,
attend les deux, combine leurs formats et traite deux familles d'erreurs. Le
BFF le fait à sa place, avec une **API de composition** propre à l'espace
assuré : `GET /api/espace/{contrat}`.

![Diagramme de séquence : le navigateur envoie une requête au BFF ; le BFF appelle Contrats et Sinistres en parallèle, chacun dans le délai de sa route ; il garde ce que l'écran affiche et répond 1 024 octets. En dessous, deux cas d'échec : sans Sinistres, une réponse 200 partielle ; sans Contrats, une erreur 502.](composition.svg)

## En parallèle, chacun dans son délai

Le BFF lance les deux appels ensemble et attend les deux. Un échec de l'un
n'annule pas l'autre : il faut savoir ce qui manque pour décider de la
réponse.

```go
done := make(chan struct{}, 2)
go func() { contratErr = c.get(r.Context(), c.contrats, "/"+numero, &ct, false); done <- struct{}{} }()
go func() {
	sinistrErr = c.get(r.Context(), c.sinistres, "?contrat="+url.QueryEscape(numero), &ss, true)
	done <- struct{}{}
}()
<-done
<-done
```

Chaque appel garde le délai de sa route (`timeout: 2s` dans la table de
routage) : un service lent ne retient pas l'écran au-delà. Sinistres offre
pour cela une lecture par contrat, `GET /v1/sinistres?contrat=H-1042`, ajoutée
dans ce chapitre : une requête de lecture, sans règle, que l'API du chapitre
V.3 n'avait pas.

La démonstration déclare trois sinistres depuis l'espace : un dégât des eaux
expertisé puis réglé, un vol, un second dégât des eaux en attente de
l'expert. Puis elle charge l'écran ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== GET /api/espace/H-1042 : une requête du navigateur, deux appels du BFF
200
{"numero":"H-1042","titulaire":"Claire Martin","statut":"en-cours","garanties":["incendie","degat-des-eaux","catastrophe-naturelle"]}
{"numero":"S-000001","nature":"degat-des-eaux","etat":"regle","indemnite_centimes":170000}
{"numero":"S-000002","nature":"vol","etat":"refuse","motif":"contrat H-1042, vol : garantie non souscrite","indemnite_centimes":0}
{"numero":"S-000003","nature":"degat-des-eaux","etat":"en_expertise","indemnite_centimes":0}
{"partial":false}
```

L'application React affiche cette réponse telle quelle : les garanties en
haut, les sinistres avec leur état, et le formulaire de déclaration, qui
passe lui aussi par le BFF (page suivante). Capture de l'écran servi par le
BFF, sur des données de démonstration :

<picture>
  <source srcset="ecran-sombre.png" media="(prefers-color-scheme: dark)">
  <img src="ecran.png" alt="L'écran « mon contrat » de l'espace assuré : le contrat H-1042 de Claire Martin, trois garanties (incendie, dégât des eaux, catastrophe naturelle) avec franchise et plafond, trois sinistres (S-000001 réglé, 1 700 €, S-000002 refusé, avec son motif, S-000003 en expertise), et le formulaire de déclaration." width="1000" height="780" style="max-width:100%;height:auto">
</picture>

## Ce qu'on y gagne

Le navigateur fait une requête au lieu de deux, et reçoit moins :

```text
== Sans BFF, le navigateur ferait lui-même les deux appels
  GET Contrats /v1/contrats/H-1042              691 octets
  GET Sinistres /v1/sinistres?contrat=H-1042   1523 octets
  GET BFF /api/espace/H-1042                   1024 octets
```

Et l'écran attend le plus lent des deux, pas leur somme :

```text
== Durée de l'écran, médiane de 200 chargements (même machine, cache chaud)
  Contrats seul                    1.27 ms
  Sinistres seul                   1.11 ms
  les deux, l'un après l'autre     3.96 ms
  le BFF, les deux en parallèle    1.84 ms
```

Ces durées sont prises sur une seule machine, sans réseau entre les
services, et varient d'un passage à l'autre : elles montrent l'ordre des
choses, pas un temps de réponse à promettre. Sur un vrai réseau, entre un
téléphone et le centre de données, chaque aller-retour évité compte bien
davantage que ces quelques millisecondes ; un navigateur peut aussi lancer
deux appels en parallèle, mais il paie alors deux fois la latence de son
réseau à lui, et garde la logique d'assemblage.

## Quand un service tombe

Une composition doit décider, pour chaque source, ce que devient l'écran
sans elle. Il n'y a que deux réponses honnêtes :

- **une réponse dégradée**, quand l'écran reste utile sans cette partie :
  elle le dit (`partial`, `warnings`), et l'écran l'affiche ;
- **une erreur**, quand l'écran serait faux ou vide de sens sans elle.

Les sinistres manquent, l'assuré voit toujours son contrat et ses
garanties :

```text
== Sinistres arrêté : l'écran reste utile
200
{"contrat":"H-1042","sinistres":null,"partial":true,"warnings":["backend sinistres unavailable"]}
```

`sinistres` vaut `null`, et non une liste vide : une liste vide dirait
« aucun sinistre », ce qui serait faux. L'écran affiche un avertissement à
la place.

Le contrat manque, il n'y a plus d'écran :

```text
== Contrats arrêté aussi : sans contrat, pas d'écran
502
{"detail":"backend contrats unavailable","status":502,"title":"Bad Gateway"}
```

La réponse ne dit ni l'adresse du service, ni l'erreur réseau : c'est le
journal du BFF qui les garde, pour l'exploitation.

```text
  WARN partial espace : backend sinistres unavailable: Get "http://127.0.0.1:…/v1/sinistres?contrat=H-1042": dial tcp 127.0.0.1:…: connect: connection refused
  WARN composition failed : backend contrats unavailable: Get "http://127.0.0.1:…/v1/contrats/H-1042": dial tcp 127.0.0.1:…: connect: connection refused
```

> [!NOTE]
> Une composition qui ne tolère aucune panne additionne les indisponibilités
> de ses sources. Choisir, source par source, ce qui est indispensable à
> l'écran est une décision de produit autant que technique : elle se prend
> avec ceux qui dessinent l'écran.

## Composer, oui ; une composition par écran

La composition est le cœur d'un BFF, et sa pente naturelle : chaque nouvel
écran en demande une. C'est le prix d'une passerelle par interface, et
c'est aussi sa protection : ces API appartiennent à l'équipe de l'espace
assuré, qui les change avec ses écrans, sans négocier avec les autres
interfaces. Elles ne deviennent pas un contrat public.
