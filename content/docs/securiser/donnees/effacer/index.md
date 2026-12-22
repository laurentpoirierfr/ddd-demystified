---
title: "VII.5.3 Effacer ce qu'on ne peut pas réécrire"
weight: 3
---

# VII.5.3 Effacer ce qu'on ne peut pas réécrire

## Oublier la clé

Puisque chaque copie de l'adresse de Mme Martin est scellée sous la clé de
H-1042, il suffit d'une chose pour les effacer toutes : **détruire la
clé**. Le journal `contrats` garde ses messages, intacts, mais plus
personne ne peut les lire. La couverture et le dossier de Sinistres aussi.
Les sauvegardes aussi, sans qu'il faille les restaurer pour les corriger.
C'est l'effacement par la clé (*crypto-shredding*).

![L'effacement par la clé : la base de Contrats se réécrit ; les copies scellées sous la clé de H-1042 deviennent illisibles quand le coffre oublie la clé ; Indemnisation, les journaux des sidecars et le journal d'audit ont leurs propres règles](oubli.svg)

La commande `oubli` de Contrats (`cmd/oubli`) fait les deux gestes, dans
cet ordre :

1. elle vide le nom, le courriel et l'adresse de l'assuré dans la base de
   Contrats, qui se réécrit ;
2. elle détruit la clé du contrat dans le coffre.

L'ordre compte. Si le second geste échoue, on recommence, et la base est
déjà vide. Dans l'autre ordre, un échec laisserait des données en clair
dans la base, et plus de clé pour savoir qu'il reste quelque chose à
effacer.

En production, ce geste est un cas d'usage comme un autre : réservé à un
rôle (le délégué à la protection des données, ou un traitement planifié à
la fin de la durée de conservation), et inscrit au journal d'audit. Ici,
l'outil montre le mécanisme.

## L'oubli de Mme Martin

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue le scénario avec le coffre, puis
oublie l'assurée de H-1042 :

```text
== L'oubli de Mme Martin, assurée du contrat H-1042
  contrat H-1042 : nom, courriel et adresse de l'assuré effacés de la base de Contrats
  contrat H-1042 : clé oubliée dans le coffre ; ses copies scellées ne se liront plus
```

L'inventaire ne trouve plus rien dans les lieux que le système maîtrise :

```text
== Les données personnelles de Mme Martin, lieu par lieu, après l'oubli
  lieu (lignes trouvées)                      nom  courriel   adresse      IBAN
  base indemnisation, table reglements           0         0         0         2
  Redpanda, topic contrats                       0         0         0         0
  Redpanda, topic sinistres                      0         0         0         0
  NATS, fichiers des streams                     0         0         0         0
  journaux des services                          0         0         0         0
  journaux des sidecars                          0         3         0         0
```

Le journal d'événements, lui, n'a pas bougé. Ses messages sont toujours
là, et se rejouent toujours ; leurs valeurs personnelles ne s'ouvrent
plus :

```text
== Le journal contrats n'a pas été réécrit
  messages de H-1042 : 3 avant l'oubli, 3 après
  {"contrat":"H-1042","assure":{"nom":"coffre:v1:eigmPMs5KjVw…","courriel":"coffre:v1:NVyXPWneGeRO…"}}
```

Le métier, lui, reste entier. Le contrat garde ses garanties, la
couverture aussi, et le dossier son règlement, son indemnité et ses huit
faits. Seule la personne a disparu :

```text
== Ce que lisent les services : le contrat et le dossier, sans la personne
  contrat H-1042 (200) : assuré «  », 3 garanties, version 3
  couverture H-1042 (200) : courriel «  », adresse «  », 3 garanties
  dossier S-000001 (200) : regle, indemnité 2000 €, IBAN «  », 8 faits
  le même, demandé par Mme Martin : 404
```

La dernière ligne est une conséquence à assumer. Sinistres reconnaissait
Mme Martin à son courriel ; sans courriel, elle n'est plus la titulaire du
dossier, et le domaine répond qu'il n'existe pas. On n'efface donc pas
l'assuré d'un dossier encore ouvert : on efface à la fin, quand plus
personne n'a besoin de le reconnaître. Les statistiques et les tableaux
de bord, eux, ne perdent rien : ils ne comptaient pas des personnes.

## Ce que la clé n'atteint pas

Trois lieux ont leur propre règle, et la démonstration les montre
volontairement.

**Indemnisation** garde les deux IBAN, un par demande de règlement. Un
virement se justifie, souvent pendant des années ; ce contexte a son
propre registre de traitements et sa propre durée de conservation. Le
coffre de Contrats et de Sinistres ne le gouverne pas : chaque contexte
répond de ce qu'il garde.

**Les journaux des sidecars** nomment chaque personne qui appelle. Ce sont
des journaux techniques : ils se gardent peu de temps (quelques semaines),
et leur rotation est leur effacement.

**Le journal d'audit** garde qui a décidé, et ne s'efface pas :

```text
== Le journal d'audit de Sinistres, toujours intact
  chaîne intacte : 8 entrées, tête ff9dc3e26af5…
    1  15:35:18  martin    declarer-sinistre     S-000001 permis       degat-des-eaux du 2026-04-02 sur H-1042, IBAN FR76 **** **** 0143  (v1)
    4  15:35:18  martin    expertiser-sinistre   S-000001 refusé       « l'assuré n'expertise pas son propre dossier »
    7  15:35:18  martin    rectifier-coordonnees S-000001 permis       IBAN FR76 **** **** 0189  (v5)
    8  15:35:21  martin    lire-sinistre         S-000001 introuvable
```

C'est voulu. Le droit à l'effacement cède devant une obligation légale, ou
devant la défense de droits en justice (RGPD, article 17, paragraphe 3) :
un journal d'audit sert à prouver qui a décidé, et il ne prouve rien si on
peut en retirer quelqu'un. Il ne garde que le minimum (un identifiant de
connexion, un IBAN masqué), et sa durée de conservation est la seule règle
qui l'efface.

> [!NOTE]
> **Une clé détruite vaut-elle effacement ?** Les données scellées restent
> là, et un algorithme d'aujourd'hui pourrait céder demain. La destruction
> de la clé est largement pratiquée pour les journaux d'événements et les
> sauvegardes, mais qu'elle vaille effacement au sens du RGPD reste
> l'appréciation du délégué à la protection des données, au cas par cas.
> Elle suppose aussi que la clé n'existe plus **nulle part** : ni dans les
> sauvegardes du coffre (qui doivent expirer plus vite que la durée qu'on
> s'engage à respecter), ni dans un cache, ni dans les journaux d'un
> service qui l'aurait affichée.

## Ce qu'il faut retenir du chapitre

- **D'abord l'inventaire** : chercher les données d'une personne dans
  chaque base, chaque topic, chaque stream et chaque journal. Chaque copie
  vient d'un choix fait plus tôt, et chaque lieu a sa nature : état qui se
  réécrit, journal qui ne se réécrit pas, sauvegarde, file de travail qui
  oublie d'elle-même.
- **Minimiser avant de protéger** : un contexte ne lit que les champs dont
  il a besoin, publie sans ce que les autres n'ont pas à savoir, et n'écrit
  aucune donnée personnelle dans un lieu dont il ne pourra pas l'effacer.
- **Sceller ce qui reste, une clé par personne** : AES-GCM, un nonce neuf
  par valeur, le sujet lié au texte chiffré. Le domaine ne voit que du
  clair ; les adaptateurs scellent en sortant et ouvrent en entrant.
- **Effacer par la clé** : la base qui se réécrit se vide, la clé du coffre
  se détruit, et toutes les copies scellées (journal d'événements,
  projections des autres contextes, sauvegardes) deviennent illisibles,
  sans réécrire l'histoire.
- **Chaque lieu a sa règle** : le coffre ne gouverne ni le contexte qui
  paie, ni les journaux techniques, ni le journal d'audit. Ceux-là ont
  leur registre et leur durée de conservation. Le coffre lui-même aussi.
