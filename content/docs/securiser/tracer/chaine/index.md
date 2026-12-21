---
title: "VII.4.3 Un journal qu'on ne réécrit pas sans le voir"
weight: 3
---

# VII.4.3 Un journal qu'on ne réécrit pas sans le voir

## Trois défenses, trois adversaires

Le journal d'audit de la page précédente est une table. Quiconque peut y
écrire peut aussi la modifier. Rendre une table *impossible* à modifier
n'est pas à la portée d'une application : l'administrateur de la base
garde la main sur tout. L'objectif est plus modeste, et atteignable :
qu'une modification **se voie**. Trois défenses s'empilent, chacune contre
un adversaire différent.

**Un déclencheur** refuse `UPDATE`, `DELETE` et `TRUNCATE` sur la table
(migration `000003_audit` de Contrats, `000005_audit` de Sinistres). Il
arrête l'erreur, le script de maintenance trop large, le développeur qui
« corrige » une ligne. Il n'arrête pas qui peut le désarmer.

**Une chaîne d'empreintes** lie chaque entrée à la précédente. L'empreinte
d'une entrée est le SHA-256 de l'empreinte précédente suivie du contenu de
l'entrée, sous une forme canonique : ses champs, dans un ordre fixe,
séparés par un caractère qui ne se saisit pas.

```go
func Empreinte(precedente []byte, e Entree) []byte {
	h := sha256.New()
	h.Write(precedente)
	h.Write([]byte(e.Forme()))
	return h.Sum(nil)
}
```

Modifier une entrée change son empreinte. L'entrée suivante ne la
désigne plus : la chaîne est rompue **à cet endroit**, et la commande
`audit -verifier` le dit. Retirer, ajouter ou permuter une entrée se voit
de la même façon (test `TestChaine`).

Deux écritures concurrentes ne doivent pas s'accrocher à la même entrée :
la chaîne fourcherait. La tête du journal (le dernier rang et sa dernière
empreinte) tient donc dans une table d'une ligne, `audit_tete`, que chaque
inscription verrouille (`SELECT … FOR UPDATE`) jusqu'à la fin de sa
transaction. Les inscriptions passent l'une après l'autre
(`TestAuditConcurrent`). C'est un point de passage obligé : il limite le
débit des gestes à celui des inscriptions. C'est acceptable pour des
décisions humaines, pas pour un flux de capteurs.

**Une ancre** répond au dernier adversaire. La chaîne est publique dans
son principe : qui la réécrit peut aussi tout recalculer après l'entrée
modifiée, et elle redevient cohérente. Il faut donc qu'une empreinte ait
été **vue ailleurs**, avant la réécriture. `audit -publier FICHIER` écrit
la tête (rang et empreinte, 67 octets) ; `audit -ancre FICHIER` vérifie
plus tard que la chaîne passe toujours par elle.

![Le journal chaîné : modifier l'entrée 4 casse le lien avec l'entrée 5 ; tout recalculer après elle donne une chaîne cohérente, mais sa tête n'est plus celle publiée hors de la base](chaine.svg)

## Effacer la décision de Mme Garnier

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue le scénario du chapitre, puis
prend le rôle d'un administrateur de la base de Contrats qui veut que
M. Lefebvre porte la décision des 200 000 €. Le journal, d'abord, et sa
tête publiée :

```text
== Le journal de Contrats, tel que les gestes l'ont écrit
  chaîne intacte : 5 entrées, tête 4b0c0b399832…
  tête publiée : entrée 5, 4b0c0b399832…
  (la tête est publiée hors de la base : le rang et l'empreinte, 67 octets)
```

Modifier l'entrée directement échoue :

```text
== Réécrire une entrée : le déclencheur refuse
  refusé : le journal d'audit ne se réécrit pas (UPDATE refusé)
  refusé : le journal d'audit ne se réécrit pas (DELETE refusé)
  refusé : le journal d'audit ne se réécrit pas (TRUNCATE refusé)
```

L'administrateur désarme alors le déclencheur, le temps d'une
transaction, et change le nom. Le journal se lit comme il le souhaite,
mais il ne se vérifie plus :

```text
== Un administrateur désarme le déclencheur, et met l'entrée 4 au nom de M. Lefebvre
    3  15:09:48  lefebvre  modifier-plafond      H-1042   refusé       « un plafond de 200 000,00 € dépasse la délégation d'un gestionnaire (150 000,00 €) : il faut un gestionnaire senior »
    4  15:09:48  lefebvre  modifier-plafond      H-1042   permis       incendie : 200 000,00 €  (v2)
    5  15:09:48  lefebvre  modifier-plafond      H-1042   permis       incendie : 180 000,00 €  (v3)
  chaîne rompue : entrée 4 : contenu modifié après coup
```

Il va plus loin. Le calcul n'a rien de secret : la forme canonique se
recalcule en SQL ([`reecrire.sql`](reecrire.sql)), et il réécrit toutes
les empreintes après l'entrée 4, puis la tête. La chaîne redevient
cohérente. Seule l'ancre le trahit :

```text
== Il recalcule toute la chaîne après l'entrée 4, et la tête
  chaîne intacte : 5 entrées, tête 2a924b4f325f…
  confrontée à la tête publiée avant la réécriture :
  ancre 5 4b0c0b399832… : absente de la chaîne, le journal a été réécrit
```

La chaîne seule ne prouve donc rien contre qui tient la base : elle prouve
que le journal n'a pas changé **depuis la dernière ancre**. Tout dépend
alors de l'endroit où l'ancre est publiée, et de sa fréquence :

- **hors de portée** des administrateurs de la base : un autre système, un
  stockage en écriture unique (le verrouillage d'objets d'un stockage S3,
  par exemple), un horodatage signé par un tiers (RFC 3161) ;
- **souvent** : ce qui a été inscrit après la dernière ancre peut encore
  être réécrit sans trace. Publier la tête toutes les heures, c'est
  accepter une heure de doute.

La démonstration publie dans un fichier à côté ; c'est le principe, pas
encore le déploiement. La partie VIII donnera aussi à l'API un rôle
PostgreSQL qui n'a sur `audit` que `INSERT` et `SELECT`. Désarmer le
déclencheur demandera alors un autre compte que celui du service.

> [!NOTE]
> **Pourquoi pas un journal spécialisé ?** Il existe des bases faites pour
> cela : des registres en ajout seul, des services de journalisation
> vérifiable. Ils déplacent la confiance vers un tiers, ce qui est
> précisément le rôle de l'ancre. Le journal reste ici dans la base du
> service, parce qu'il doit être écrit dans la transaction du geste ; seule
> la preuve de son intégrité sort.

## Ce qu'il faut retenir du chapitre

- **Les traces existantes ne répondent pas à « qui a décidé ? »** : le
  fait publié n'a pas d'auteur, et c'est voulu ; l'historique ignore les
  tentatives ; les journaux techniques n'ont ni le contenu, ni le motif,
  et sont faits pour être jetés.
- **Un journal d'audit métier, par contexte** : qui (identifiant stable et
  rôles au moment du geste), quel geste, sur quoi, quelle décision, quel
  motif, quelle version. Il est écrit par le service qui décide.
- **Dans la transaction du geste** : une modification et son entrée sont
  validées ensemble. Un refus est consigné dans sa propre transaction, et
  jamais en silence.
- **Une chaîne d'empreintes** : une entrée modifiée rompt la chaîne à cet
  endroit. Une tête verrouillée évite les fourches, au prix d'un point de
  passage.
- **La chaîne ne suffit pas** : recalculée de bout en bout, elle se vérifie
  à nouveau. Seule une ancre publiée hors de portée, et souvent, révèle la
  réécriture.
