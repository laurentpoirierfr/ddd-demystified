---
title: "V.13.3 L'archive à valeur probante"
weight: 3
---

# V.13.3 L'archive à valeur probante

## Garder tel quel, et dire quand

Une archive **à valeur probante** est une archive dont on peut démontrer,
à quelqu'un qui n'a aucune raison de croire la compagnie, trois choses :
le document est celui qui a été remis (**intégrité**), il vient de la
compagnie (**origine**), et il a été remis à telle date (**date**). La
page précédente a montré que le sceau prouve les deux premières, pas la
troisième.

Le service d'attestation range donc chaque document remis, dans la
**même transaction** que l'inscription du geste au journal d'audit du
chapitre [VII.4](../../../securiser/tracer/journal/) :

```go
	err = s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		if _, err := r.Archives.Deposer(ctx, arch); err != nil {
			return err
		}
		quoi := fmt.Sprintf("attestation du %s, sha256 %s, sceau %s", a.Jour.Format(time.DateOnly), arch.Empreinte, arch.Signature.Kid)
		return s.contrats.inscrire(ctx, r, "attester", n, quoi, 0)
	})
```

L'archive garde le document ; le journal garde **son empreinte**, dans
une chaîne dont chaque entrée scelle la précédente, et dont la tête est
publiée hors de la base (page [VII.4.3](../../../securiser/tracer/chaine/)).
L'une sans l'autre ne prouve rien : un journal sans le document ne dit
pas ce qu'il contenait, un document sans journal ne dit pas quand il a
été remis.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
reprend l'attestation du 15 mars.

```text
  1. Le 15/03, l'attestation est remise : archivée, et le geste inscrit au journal d'audit
     demandée deux fois dans la même seconde : 1 ligne(s) dans archives
     archive 2153c5cc0082a23e… : attestation, H-1042, conservée jusqu'au 15/03/2031
     journal n° 2 : martin, attester H-1042, attestation du 2026-03-15, sha256 2153c5cc0082a23e…, sceau sceau-2026
     journal n° 3 : martin, attester H-1042, attestation du 2026-03-15, sha256 2153c5cc0082a23e…, sceau sceau-2026
```

L'archive est nommée par l'empreinte : demandée deux fois dans la même
seconde, l'attestation donne les mêmes octets, et une seule ligne. Le
journal, lui, inscrit **deux gestes** : Mme Martin a bien demandé deux
fois. L'archive compte les documents, le journal compte les actes.

## Ce que la base refuse

La table `archives` refuse elle-même ce qui la modifierait, comme les faits
du chapitre [V.11](../../event-sourcing/etat/) : un déclencheur par ligne
contre `UPDATE` et `DELETE`, un par instruction contre `TRUNCATE`. La
suppression n'est permise qu'une fois la **conservation** échue, pour la
purge.

```sql
CREATE FUNCTION archives_garder() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.conserver_jusqua < current_date THEN
            RETURN OLD;
        END IF;
    END IF;
    RAISE EXCEPTION 'archives : % refusé, un document archivé ne change pas et se garde jusqu''à la fin de sa conservation', TG_OP
        USING ERRCODE = 'restrict_violation';
END $$;
```

```text
  2. Ce que la base refuse, à tout compte qui écrit dans la table
     UPDATE archives SET objet = 'H-9999' → archives : UPDATE refusé, un document archivé ne change pas et se garde jusqu'à la fin de sa conservation
     DELETE FROM archives               → archives : DELETE refusé, un document archivé ne change pas et se garde jusqu'à la fin de sa conservation
     TRUNCATE archives                  → archives : TRUNCATE refusé, un document archivé ne change pas et se garde jusqu'à la fin de sa conservation
```

Le service, et tout compte qui écrit dans la table, se heurtent au
déclencheur : un bogue, une requête de maintenance mal ciblée, un geste
malveillant d'un compte applicatif. Dans le cluster, le compte du service perd
en plus `UPDATE`, `DELETE` et `TRUNCATE` sur la table, comme sur `audit`
à la page [VIII.3.2](../../../deployer/dependances/comptes/) : le
fichier `droits.sql` le fait après les migrations, et la purge reste
l'affaire du propriétaire de la base.

## L'effacement qui ne s'applique pas

Le 10 septembre, Mme Martin demande l'effacement de ses données. Le
chapitre [VII.5](../../../securiser/donnees/effacer/) a montré comment
oublier sa clé rend illisibles toutes ses données scellées, jusque dans
les journaux. L'attestation archivée porte son nom et son adresse.

```text
  3. Le 10/09, Mme Martin demande l'effacement de ses données
     l'attestation, qui porte son nom et son adresse : archives : DELETE refusé, un document archivé ne change pas et se garde jusqu'à la fin de sa conservation
```

Ce refus n'est pas un oubli. Le RGPD (article 17, paragraphe 3) écarte
le droit à l'effacement quand le traitement est nécessaire au respect
d'une obligation légale, ou à la constatation, à l'exercice ou à la
défense de droits en justice : c'est exactement l'usage d'une archive
probante. L'attestation n'est donc pas scellée avec la clé de Mme Martin
dans le coffre : l'oublier détruirait la preuve. Elle est gardée, pour
cet usage seul, jusqu'à la date de fin de conservation, puis purgée par
un traitement planifié que le déclencheur laisse passer.

Ce qui en découle, et qu'il faut écrire dans le registre des traitements :
la durée de conservation (ici cinq ans, une politique à fixer avec les
juristes), la finalité (la preuve), et qui peut lire l'archive.

## La fausse attestation

Le 25 octobre, l'attestation à 50 000 €, scellée avec la clé volée et
antidatée au 10 mars, est présentée. Son sceau est valide.

```text
  4. Le 25/10, une attestation fabriquée avec la clé volée, datée du 10/03, est présentée
     son sceau : valide
     dans l'archive : archive 683a51b1a05f… : introuvable
     au journal d'audit, une remise de sha256 683a51b1a05f6fd0… : 0
     le journal : 3 entrées, chaîne intacte : true, tête 5e398a4c2030…
```

Elle n'est pas dans l'archive, et aucune remise de son empreinte n'est
inscrite au journal. Le journal est intact, et sa tête a été publiée hors
de la base bien avant le 25 octobre : la compagnie n'aurait pas pu y
retirer une remise sans que la chaîne le montre. La compagnie peut donc
dire, et démontrer : ce document n'a jamais été remis. Le sceau dit « la
clé a signé » ; l'archive et le journal disent « la compagnie a remis »,
et quand.

## L'administrateur

Reste celui qui a tous les droits sur la base : il peut désactiver les
déclencheurs. La démonstration le fait, et retouche le PDF archivé.

```text
  5. Un administrateur désactive les déclencheurs et retouche le PDF archivé
     le contenu seul : sceau invalide : le contenu archivé n'a plus l'empreinte 2153c5cc0082… (il a 5f927311e3b9…)
     le contenu et son nom : sceau invalide : le document ou sa date ont changé depuis la signature
     l'empreinte inscrite au journal le 15/03 dans l'archive : 0 ligne(s)
```

Retoucher le contenu, et le document ne porte plus son nom. Renommer la
ligne avec la nouvelle empreinte, et le sceau tombe : sans la clé
privée, qui n'est pas dans la base, on ne re-signe pas. Et l'empreinte
inscrite au journal le 15 mars ne se retrouve plus dans l'archive. Pour
effacer ses traces, l'administrateur devrait réécrire aussi le journal,
ce qui change sa tête, que la page [VII.4.3](../../../securiser/tracer/chaine/)
compare à celle publiée ailleurs.

Les déclencheurs n'empêchent pas tout : ils empêchent l'accident, et
obligent l'attaquant à des gestes qui se voient. La preuve ne repose
pas sur la base seule, mais sur des maillons qu'aucun acteur ne tient
tous : la clé du sceau dans son coffre, la tête du journal publiée hors de
la base, et, pour aller plus loin, un horodatage par un tiers ou un
**coffre-fort numérique** d'un prestataire, qui garde une copie
hors de portée de la compagnie elle-même.

## Ce qu'il faut retenir du chapitre

- **Un document est un fait, pas une lecture.** Une fois remis, il ne
  change plus. Le refaire plus tard donne la vérité d'aujourd'hui, et
  même la bitemporalité ne le reproduit que tant que le code ne change
  pas : on ne prouve pas un document en le refaisant, on le garde.
- **Les mêmes faits doivent donner les mêmes octets.** Une empreinte ne
  désigne un document que si l'impression ne dépend que de son contenu :
  pas de date du jour, pas d'identifiant tiré au hasard dans le fichier.
- **Le sceau prouve l'origine et l'intégrité, jamais la date.** Il signe
  l'empreinte et la date déclarée ; un octet changé le fait tomber, une
  clé retirée vérifie encore ce qu'elle a signé, mais une clé volée
  antidate ses faux.
- **L'archive et le journal se complètent.** L'archive garde le document
  sous son empreinte, sans modification ni suppression avant la fin de
  sa conservation ; le journal chaîné, dont la tête est publiée hors de
  la base, dit quand il a été remis, et ce qui ne l'a jamais été.
- **La preuve s'appuie sur des maillons qu'aucun acteur ne tient tous.**
  Les déclencheurs arrêtent l'accident, pas l'administrateur ; c'est
  l'ensemble (clé hors de la base, tête publiée, et au besoin un tiers
  horodateur) qui rend la retouche visible. Et l'effacement ne s'applique
  pas à ce qu'on garde pour se défendre en justice, le temps de la
  conservation.
