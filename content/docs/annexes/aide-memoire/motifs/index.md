---
title: "C.2 Les motifs tactiques"
weight: 2
---

# C.2 Les motifs tactiques

Pour chaque motif : la question qu'il règle, le signe qu'il manque dans un
code, et où le voir dans les exemples du livre.

## À l'intérieur d'un contexte

| Motif | La question qu'il règle | Le signe qu'il manque | Dans les exemples | Où |
|---|---|---|---|---|
| **Objet-valeur** | cette valeur a-t-elle des règles ? | un `int64` de centimes passé partout, la même vérification recopiée chez chaque appelant | [`franchise.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/valeur/franchise.go), [`montant.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/valeur/montant.go) | [IV.1](../../../modeliser/objets-valeurs/) |
| **Entité** | cet objet reste-t-il lui-même quand ses attributs changent ? | deux copies du même dossier, qu'on compare champ par champ | [`sinistre.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/sinistre.go) | [IV.2.1](../../../modeliser/agregats/entites/) |
| **Agrégat** | qu'est-ce qui doit rester cohérent dans la même transaction ? | une règle entre deux objets vérifiée par le service, et oubliée par le suivant | [`contrat.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/contrat/contrat.go) | [IV.2](../../../modeliser/agregats/) |
| **Racine** | par où passe-t-on pour modifier l'agrégat ? | du code qui modifie une garantie sans passer par le contrat | `Contrat.AjouterGarantie`, `Sinistre.Missionner` | [IV.2.2](../../../modeliser/agregats/racine/) |
| **Verrou optimiste** | que se passe-t-il quand deux personnes modifient le même agrégat ? | la dernière écriture gagne, sans que personne le sache | [`contrats.sql`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/queries/contrats.sql) | [IV.3.2](../../../modeliser/concurrence/verrou/) |
| **Événement du domaine** | qu'est-ce qui s'est passé, que d'autres doivent savoir ? | un appel direct à un autre service au milieu d'une commande | [`evenements.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/evenements.go) | [IV.4](../../../modeliser/evenements/) |
| **Spécification** | cette règle sert-elle à valider et à sélectionner ? | la même condition écrite en Go pour refuser, et en SQL pour chercher | [`specification.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/modele/regles/specification.go) | [IV.5.2](../../../modeliser/regles/specifications/) |
| **Politique** | que doit-il se passer quand tel fait arrive ? | un `if` au fond d'un gestionnaire HTTP, que personne ne retrouve | [`politique.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/modele/regles/politique.go) | [IV.5.3](../../../modeliser/regles/politiques/) |
| **Historique daté** | qu'est-ce qui s'appliquait tel jour, selon ce qu'on savait alors ? | un avenant rétroactif qui écrase l'état d'hier | [`historique.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/contrat/historique.go) | [IV.6](../../../modeliser/temps/), [V.8](../../../backend/avenants/) |

## Autour du domaine

| Motif | La question qu'il règle | Le signe qu'il manque | Dans les exemples | Où |
|---|---|---|---|---|
| **Port** | de quoi le domaine a-t-il besoin, sans dire comment ? | un `*pgx.Conn` dans le paquet du domaine | [`ports.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/app/ports.go) | [V.1.2](../../../backend/hexagonale/ports/) |
| **Dépôt** | comment charger et enregistrer un agrégat entier ? | des requêtes qui lisent la moitié d'un agrégat, et le modifient à moitié | [`ports.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/app/ports.go) | [V.2.1](../../../backend/persistance/depot/) |
| **Unité de travail** | qu'est-ce qui est enregistré ensemble, ou pas du tout ? | un agrégat enregistré, son événement perdu | [`uow.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/postgres/uow.go) | [V.2.3](../../../backend/persistance/transaction/) |
| **Outbox** | comment publier un fait sans le perdre ni l'inventer ? | une publication sur le bus juste après le `COMMIT`, ou juste avant | [`publication.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/modele/publication/publication.go) | [IV.4.3](../../../modeliser/evenements/publication/) |
| **Inbox** | que faire d'un message reçu deux fois ? | une indemnité versée deux fois après une relance du bus | [`ports.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/app/ports.go) | [V.4.3](../../../backend/integration/idempotence/) |
| **Couche anticorruption** | comment parler à un modèle qui n'est pas le nôtre ? | `end_to_end_id` ou un code `AM04` dans le paquet du domaine | [`psp.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/psp/psp.go) | [III.5](../../../decouper/anticorruption/), [V.12.2](../../../backend/encaissement/prestataire/) |
| **Saga** | comment mener un processus réparti entre contextes ? | une transaction qu'on voudrait ouvrir sur deux bases | [`sinistre.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/sinistre.go) | [V.5](../../../backend/indemnisation/) |
| **Projection** | comment répondre à une question que le modèle d'écriture sert mal ? | une jointure de six tables pour afficher un tableau de bord | [`tableau.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/postgres/tableau.go) | [V.6](../../../backend/cqrs/) |
| **Event sourcing** | faut-il garder chaque fait, et en tirer l'état ? | un journal d'audit qui contredit l'état de la base | [`faits.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/domain/sinistre/faits.go) | [V.11](../../../backend/event-sourcing/) |

## Entité ou objet-valeur ?

| Question | Si oui | Si non |
|---|---|---|
| Deux exemplaires aux mêmes attributs sont-ils la même chose ? | objet-valeur | entité |
| Le métier lui donne-t-il un numéro, et le suit-il dans le temps ? | entité | objet-valeur |
| Peut-on le remplacer par un autre, égal, sans que personne le remarque ? | objet-valeur | entité |

Le bien assuré est un objet-valeur pour le contrat : on ne le suit pas dans
le temps, on le remplace par un autre. Le même logement serait une entité
pour un cadastre : le choix dépend du modèle, pas de la chose. Un dossier de
sinistre est une entité : il garde son numéro de la déclaration à la
clôture ([IV.2.1](../../../modeliser/agregats/entites/)).

## La taille d'un agrégat

Les quatre règles de Vaughn Vernon, et ce que la compagnie en fait
([IV.2.3](../../../modeliser/agregats/taille/)) :

| Règle | À la compagnie |
|---|---|
| **Protéger les vrais invariants** dans l'agrégat | les garanties sont dans le contrat, parce que la catastrophe naturelle et les plafonds les lient |
| **Concevoir de petits agrégats** | le dossier de sinistre et l'échéancier sont des agrégats à part |
| **Référencer les autres agrégats par leur identité** | le dossier garde le numéro du contrat, et une copie datée de ses garanties, pas un pointeur vers le contrat |
| **Cohérence à terme entre agrégats** | un paiement manqué suspend le contrat plus tard, par un événement, pas dans la même transaction |
