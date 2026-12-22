---
title: "VII.5.2 Sceller les données personnelles"
weight: 2
---

# VII.5.2 Sceller les données personnelles

## D'abord, ne pas les garder

La meilleure protection d'une donnée est de ne pas l'avoir. Avant de
chiffrer, chaque contexte se demande, champ par champ, s'il en a besoin.
L'inventaire de la page précédente en a déjà tranché plusieurs :

- Sinistres ne garde pas le **nom** de l'assuré : il ne s'en sert pas.
- Le topic `sinistres` ne publie pas l'**IBAN** ; l'historique du dossier
  et le journal d'audit ne l'écrivent que masqué (`FR76 **** **** 0189`).
- Le **journal d'audit** de Contrats écrivait le courriel de l'assuré dans
  l'entrée de souscription. Ce chapitre l'a retiré : le numéro du contrat
  désigne déjà l'assuré. Surtout, ce journal ne se réécrit pas, et une
  donnée personnelle n'a rien à faire dans un lieu dont on ne pourra pas
  l'effacer.

```go
// Ni le nom ni le courriel de l'assuré : le contrat le désigne déjà, et
// le journal d'audit ne s'efface pas (chapitre VII.5).
quoi := fmt.Sprintf("%d garantie(s), effet %s", len(cmd.Garanties), cmd.Effet.Format(time.DateOnly))
```

Reste ce qui est nécessaire : le nom, le courriel et l'adresse dans
l'événement de souscription, que d'autres contextes lisent ; le courriel et
l'adresse dans la couverture de Sinistres ; l'IBAN dans le dossier, pour
payer. Ce qui reste, on le **scelle**.

## Une clé par contrat, dans un coffre

Le paquet `coffre` (dans `internal/adapters/coffre` de Contrats et de
Sinistres) garde une clé AES-256 par **sujet** : ici, le numéro de contrat,
qui désigne une personne, son assuré. Sceller une valeur, c'est la chiffrer
avec cette clé, en AES-GCM :

```go
nonce := make([]byte, aead.NonceSize())
if _, err := rand.Read(nonce); err != nil {
	return "", err
}
scelle := aead.Seal(nonce, nonce, []byte(clair), []byte(sujet))
return Prefixe + base64.RawStdEncoding.EncodeToString(scelle), nil
```

Trois détails comptent. Un **nonce neuf** à chaque scellement : la même
adresse scellée deux fois ne donne pas deux fois le même texte, et l'on ne
peut pas reconnaître deux valeurs égales. Le **sujet est lié au texte
chiffré** (données associées de GCM) : une valeur recopiée dans le
document d'un autre contrat ne s'ouvre pas. Un **préfixe versionné**
(`coffre:v1:`) annonce une valeur scellée, et permettra de changer
d'algorithme sans relire tout l'historique.

Chaque contexte scelle là où ses données sortent de lui :

- **Contrats**, dans son outbox (`messaging.AvecCoffre`) : le nom et le
  courriel de l'assuré, et l'adresse du bien, de `contrat.souscrit.v1` et
  de `contrat.bien-change.v1`. Les garanties, les montants et les dates
  restent lisibles de tous : ils ne désignent personne.
- **Sinistres**, dans ses dépôts PostgreSQL (`postgres.AvecCoffre`) : le
  courriel et l'adresse de la couverture, l'IBAN du dossier, tous sous la
  clé du contrat. Il les ouvre à la lecture : le domaine, lui, ne voit que
  des valeurs en clair, et ne sait rien du coffre.

La base de Contrats, elle, reste en clair. Elle est la source de ces
données, et elle se réécrit : c'est là qu'on les corrige, et qu'on les
efface. Elle porte aussi la recherche des contrats d'un assuré par son
courriel, qu'une valeur scellée, différente à chaque fois, rendrait
impossible.

Sans `COFFRE_URL`, rien n'est scellé : les démonstrations des chapitres
précédents gardent leurs résultats. Sinistres refuse en revanche d'ouvrir
une valeur scellée sans coffre : un service mal configuré échoue au lieu de
servir un courriel illisible.

## Le même scénario, avec le coffre

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue les gestes de la page précédente,
le coffre activé (une base `coffre` à part, dans le même PostgreSQL), et
refait l'inventaire :

```text
== Les données personnelles de Mme Martin, lieu par lieu, avec le coffre
  lieu (lignes trouvées)                      nom  courriel   adresse      IBAN
  base contrats, table contrats                  1         1         1         0
  base indemnisation, table reglements           0         0         0         2
  Redpanda, topic contrats                       0         0         0         0
  Redpanda, topic sinistres                      0         0         0         0
  NATS, fichiers des streams                     0         0         0         0
  journaux des services                          0         0         0         0
  journaux des sidecars                          0         3         0         0
```

Le topic `contrats` et la base de Sinistres ne contiennent plus rien de
lisible. Le fait publié garde sa forme ; seules les valeurs personnelles
ont changé :

```text
== Le fait publié contrat.souscrit.v1 de H-1042, dans le journal contrats
  {"contrat":"H-1042","assure":{"nom":"coffre:v1:bcsKnyMnuBHE…","courriel":"coffre:v1:jr455F2VrTfY…"},"bien":{"adresse":"coffre:v1:QkROLJx69IyB…","valeur_centimes":30000000},"effet":"2026-01-01"}
```

```text
== La base de Sinistres : la couverture et le dossier, tels qu'écrits
  couverture : H-1042|coffre:v1:CwWAghQdWd25…|coffre:v1:dcS2gW4ney0V…
  dossier    : S-000001|coffre:v1:5oyLeeqS0lb1…
```

Les services, eux, travaillent comme avant. Le dossier a été réglé sur le
nouvel IBAN, et Mme Martin est reconnue comme titulaire, son courriel
ouvert avec la clé du contrat :

```text
== Ce que lisent les services, eux, avec la clé du contrat
  couverture H-1042 (200) : martin@example.com, 12 rue des Lilas, Lyon
  dossier S-000001, lu par Mme Martin (200) : regle, IBAN FR76 **** **** 0189
```

Une sauvegarde de la base de Sinistres, seule, ne livre plus rien :

```text
== La base de Sinistres seule, sans le coffre (une sauvegarde volée)
  700 lignes ; IBAN complets : 0 ; courriels de Mme Martin : 0
  clés dans la base coffre : 2 (H-1042, H-2077)
```

## Ce que le scellement ne fait pas

Le scellement déplace le secret : de chaque base vers le coffre. Il vaut
ce que vaut la séparation entre les deux. Ici, le coffre est une base du
même PostgreSQL, pour la démonstration ; qui a les deux a tout. En
production, c'est un service de gestion de clés (un KMS, Vault) :

- **ses propres droits** : qui crée une clé, qui la lit (ici, les deux
  contextes créent la clé d'un contrat au premier besoin), et l'outil
  d'effacement, seul à pouvoir la détruire ;
- **ses propres sauvegardes**, gardées ailleurs, et moins longtemps : la
  page suivante dit pourquoi ;
- **sa propre trace** : chaque lecture de clé est un accès à une donnée
  personnelle, et se journalise.

Le scellement a aussi un coût. Chaque lecture d'une couverture ou d'un
dossier demande ses clés au coffre : une requête de plus par valeur, et
une dépendance de plus pour que le service réponde. Le paquet ne garde
volontairement aucune clé en cache. Un cache devrait expirer vite : la
page suivante oublie une clé, et une copie gardée en mémoire survivrait à
l'oubli.

Enfin, une donnée scellée reste une donnée personnelle : elle est
**pseudonymisée**, pas anonyme, puisque la clé existe. Le scellement
protège contre la fuite. Il ne dispense ni de l'inventaire, ni de la durée
de conservation.
