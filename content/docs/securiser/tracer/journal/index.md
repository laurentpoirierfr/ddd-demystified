---
title: "VII.4.2 Un journal d'audit métier"
weight: 2
---

# VII.4.2 Un journal d'audit métier

## Une entrée par décision

Contrats et Sinistres reçoivent chacun un journal d'audit : une table
`audit` dans leur base, et un paquet `internal/app/audit` qui décrit une
entrée.

```go
type Entree struct {
	Seq      int64     // rang dans le journal, à partir de 1
	Le       time.Time // à la microseconde, en UTC (la précision de PostgreSQL)
	ActeurID string    // le sub du jeton : stable, même si le nom change
	Acteur   string    // l'identifiant, lisible
	Roles    []string
	Geste    string // l'operationId : modifier-plafond
	Objet    string // H-1042
	Decision Decision
	Motif    string // le motif d'un refus
	Quoi     string // ce que le geste a fait, ou voulait faire
	Version  int    // la version de l'objet après le geste (0 : inchangé)

	Precedente []byte // l'empreinte de l'entrée précédente
	Empreinte  []byte // SHA-256(Precedente || Forme())
}
```

Chaque champ répond à une question de l'audit. **Qui** : l'identifiant
stable du jeton (`sub`), le nom lisible, et les **rôles au moment du
geste**. Ce sont eux, la base de la décision : si Mme Garnier perd demain
le rôle de gestionnaire senior, son geste d'aujourd'hui reste justifié.
**Quoi** et **sur quoi** : le geste (le nom de l'opération dans le contrat
OpenAPI, celui du registre des menaces), l'objet, et ce qui était demandé,
en clair. **La décision** : permis, refusé (avec le motif du domaine), ou
introuvable. **Quand**, et la **version** de l'objet que le geste a
produite, pour la retrouver dans son historique.

Les deux derniers champs, les empreintes, sont pour la page suivante.

## Écrit par le service qui décide, dans la transaction du geste

Le service applicatif inscrit l'entrée là où il décide, à côté du
contrôle d'accès du chapitre VII.3. Un geste permis est inscrit **dans la
transaction du geste** : la modification du contrat, l'événement de
l'outbox et l'entrée d'audit sont validés ensemble, ou pas du tout. Il ne
peut pas y avoir de plafond changé sans auteur, ni d'auteur pour un
plafond qui n'a pas changé.

```go
if err := r.Contrats.Enregistrer(ctx, c); err != nil {
	return err
}
if err := s.inscrire(ctx, r, cmd.Geste, n, cmd.Quoi, c.Version()+1); err != nil {
	return err
}
return r.Outbox.Add(ctx, c.RetirerEvenements()...)
```

Un geste refusé pose un problème : sa transaction est annulée, et
l'entrée avec elle. Le contrôle rend donc un refus qui **porte son
entrée** (`refusConsigne`). Une fois la transaction annulée, le service
l'inscrit dans une transaction à elle (`consigner`). Si le journal ne peut
pas l'écrire, la requête échoue : un refus ne disparaît pas en silence.

Trois choix délimitent le journal :

- **Les lectures permises ne sont pas consignées.** M. Lefebvre lit un
  dossier pour le suivre : ce n'est pas une décision. Une lecture
  *refusée*, si : M. Durand qui cherche le dossier d'un autre est
  exactement ce qu'un audit veut voir. (Tracer qui a consulté des données
  personnelles est une autre question, celle du chapitre VII.5.)
- **Les décisions du système ne sont pas consignées.** La saga qui
  redemande un virement, ses échéances, les réponses d'Indemnisation
  agissent pour le compte d'un geste déjà inscrit ; leur trace est l'historique du dossier.
- **Pas d'IBAN en clair, pas de jeton.** Le journal se garde longtemps et
  se lit par d'autres personnes que les gestionnaires : il ne contient que
  l'IBAN masqué, comme l'historique.

Les tests et les démonstrations des parties V et VI s'en passent :
l'unité de travail PostgreSQL ne fournit le journal que sur demande
(`postgres.NewUnitOfWork(…).AvecAudit()`), et l'API le demande toujours.
Leurs traces SQL restent ainsi celles que montrent les pages du chapitre
V.2.

## Ce qu'en retient l'audit

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue le scénario de la page
précédente, puis lit les deux journaux avec la commande `audit` de chaque
service (`cmd/audit`) :

```text
== Le journal d'audit de Contrats
  1  15:09:10  lefebvre  souscrire             H-1042   permis       pour martin@example.com, 3 garantie(s), effet 2026-01-01  (v1)
  2  15:09:10  lefebvre  souscrire             H-2077   permis       pour durand@example.com, 2 garantie(s), effet 2026-02-01  (v1)
  3  15:09:11  lefebvre  modifier-plafond      H-1042   refusé       « un plafond de 200 000,00 € dépasse la délégation d'un gestionnaire (150 000,00 €) : il faut un gestionnaire senior »
  4  15:09:11  garnier   modifier-plafond      H-1042   permis       incendie : 200 000,00 €  (v2)
  5  15:09:11  lefebvre  modifier-plafond      H-1042   permis       incendie : 180 000,00 €  (v3)
```

L'audit a sa réponse. M. Lefebvre a bien tenté 200 000 €, et le système
l'a refusé ; Mme Garnier les a accordés ; M. Lefebvre a ensuite ramené le
plafond à 180 000 €, ce que sa délégation permet. Une requête SQL suffit
pour poser la question de l'audit, et lire la base de la décision :

```text
== Qui a porté le plafond incendie de H-1042 à 200 000 €, et sur quelle base ?
  lefebvre  [gestionnaire] refusé : un plafond de 200 000,00 € dépasse la délégation d'un gestionnaire (150 000,00 €) : il faut un gestionnaire senior
  garnier   [gestionnaire-senior, gestionnaire] permis : incendie : 200 000,00 €
```

Le journal de Sinistres raconte le dossier S-000001 du point de vue des
décisions, tentatives comprises :

```text
== Le journal d'audit de Sinistres
  1  15:09:11  martin    declarer-sinistre     S-000001 permis       degat-des-eaux du 2026-04-02 sur H-1042, IBAN FR76 **** **** 0143  (v1)
  2  15:09:11  durand    lire-sinistre         S-000001 introuvable
  3  15:09:11  lefebvre  missionner-expert     S-000001 permis       expert roussel  (v2)
  4  15:09:11  martin    expertiser-sinistre   S-000001 refusé       « l'assuré n'expertise pas son propre dossier »
  5  15:09:11  roussel   expertiser-sinistre   S-000001 permis       dommages 3 450,00 €  (v3)
  6  15:09:11  lefebvre  rectifier-coordonnees S-000001 refusé       « seul le titulaire du contrat change l'IBAN de l'indemnité »
  7  15:09:11  martin    rectifier-coordonnees S-000001 permis       IBAN FR76 **** **** 0189  (v5)
```

M. Durand n'a reçu qu'un 404 ; le journal, lui, sait qu'il a cherché un
dossier qui existe, et qui n'est pas le sien. Les versions sautent de 3 à
5 : la version 4 est le rejet du virement par Indemnisation, une décision
du système, que l'historique du dossier raconte.

```text
== Ce que le journal ne garde pas : ni les jetons, ni l'IBAN en clair
  entrées avec un IBAN complet ou un jeton : 0
```

Reste la troisième question de l'audit : peut-on croire ce journal ? Il
est dans la base du service. Quiconque administre la base pourrait
remplacer « garnier » par « lefebvre ».
