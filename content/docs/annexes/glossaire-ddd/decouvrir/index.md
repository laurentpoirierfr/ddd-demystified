---
title: "A.1 Découvrir et découper"
weight: 1
---

# A.1 Découvrir et découper

Les termes des parties I à III : comprendre le domaine, l'explorer en
atelier, et le découper en contextes.

## Le domaine

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Domaine** | *domain* | le champ d'activité que le logiciel sert, avec ses règles et ses mots : ici, l'assurance habitation | [I.1](../../../comprendre/pourquoi-ddd/) |
| **Expert du métier** | *domain expert* | celui qui connaît les règles parce qu'il les applique : gestionnaire, expert, actuaire ; il valide les définitions du glossaire | [II.5.2](../../../explorer/langage/glossaire/) |
| **Espace du problème**, **espace de la solution** | *problem space*, *solution space* | ce que le métier doit faire, et la manière dont le logiciel le fait ; les sous-domaines sont dans le premier, les contextes délimités dans le second | [III.1.1](../../../decouper/sous-domaines/espaces/) |
| **Sous-domaine** | *subdomain* | une partie du domaine, assez cohérente pour être étudiée à part | [III.1](../../../decouper/sous-domaines/) |
| **Sous-domaine cœur** | *core domain* | ce qui distingue l'entreprise de ses concurrents ; là où l'on investit le plus | [III.1.2](../../../decouper/sous-domaines/types/) |
| **Sous-domaine de support** | *supporting subdomain* | nécessaire au cœur, propre à l'entreprise, sans avantage concurrentiel | [III.1.2](../../../decouper/sous-domaines/types/) |
| **Sous-domaine générique** | *generic subdomain* | le même dans toutes les entreprises : il s'achète plutôt qu'il ne se construit | [III.1.2](../../../decouper/sous-domaines/types/) |
| **DDD stratégique**, **DDD tactique** | *strategic design*, *tactical design* | découper le domaine et organiser les équipes ; puis modéliser l'intérieur d'un contexte | [I.1.2](../../../comprendre/pourquoi-ddd/apports/) |

## Les ateliers

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Event Storming** | *Event Storming* | un atelier où le métier et les développeurs racontent le domaine en événements, sur un long mur, avec des post-it de couleur | [II.1](../../../explorer/vue-ensemble/) |
| **Vue d'ensemble** | *big picture* | le premier format de l'Event Storming : tout le domaine, sur une ligne de temps, sans détail | [II.1](../../../explorer/vue-ensemble/) |
| **Event Storming de processus** | *process modelling* | un processus, avec sa grammaire : acteur, lecture, commande, événement, politique, système externe | [II.2](../../../explorer/processus/) |
| **Event Storming de conception** | *software design* | le format qui place les agrégats et leurs invariants, avant d'écrire le code | [II.3](../../../explorer/conception/) |
| **Événement** (post-it orange) | *domain event* | un fait passé, qui intéresse le métier : « Sinistre déclaré » | [II.2.1](../../../explorer/processus/grammaire/) |
| **Commande** (post-it bleu) | *command* | une décision d'agir : « Déclarer le sinistre » | [II.2.1](../../../explorer/processus/grammaire/) |
| **Acteur** (post-it jaune) | *actor* | la personne qui décide de la commande | [II.2.1](../../../explorer/processus/grammaire/) |
| **Lecture** (post-it vert) | *read model* | l'information dont l'acteur a besoin pour décider | [II.2.1](../../../explorer/processus/grammaire/) |
| **Politique** (post-it violet) | *policy* | ce qui doit se passer ensuite : « dès qu'un sinistre est déclaré, ouvrir le dossier » | [II.2.1](../../../explorer/processus/grammaire/) |
| **Système externe** (post-it rose) | *external system* | ce qui exécute une commande hors de chez nous : le cabinet d'expertise, le prestataire de paiement | [II.2.1](../../../explorer/processus/grammaire/) |
| **Point chaud** (post-it rouge) | *hotspot* | une question, un désaccord, un problème connu, noté sans être résolu en séance | [II.1.1](../../../explorer/vue-ensemble/atelier/) |
| **Domain Storytelling** | *Domain Storytelling* | raconter un cas réel, acteur par acteur, en pictogrammes numérotés | [II.4.1](../../../explorer/recits-exemples/recit/) |
| **Example Mapping** | *Example Mapping* | préciser une règle par des exemples, et noter les questions, avant de l'écrire | [II.4.2](../../../explorer/recits-exemples/carte/) |

## Le langage et les contextes

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Langage omniprésent** | *ubiquitous language* | les mots du métier, employés tels quels par tous, du post-it au code, à l'API et à l'écran, dans un contexte donné | [II.5](../../../explorer/langage/) |
| **Glossaire vivant** | *living glossary* | le langage écrit, dans le dépôt du code, et vérifié par un programme | [II.5.2](../../../explorer/langage/glossaire/) |
| **Contexte délimité** | *bounded context* | la frontière à l'intérieur de laquelle un modèle et ses mots ont un sens unique ; d'un contexte à l'autre, le même mot peut changer de sens | [III.2](../../../decouper/contextes/) |
| **Modèle** | *domain model* | la représentation du domaine que le code met en œuvre, propre à un contexte | [III.2.1](../../../decouper/contextes/unique/) |
| **Carte des contextes** | *context map* | les contextes et les relations entre eux, entre leurs équipes | [III.3](../../../decouper/carte/) |
| **Amont**, **aval** | *upstream*, *downstream* | l'amont fournit un modèle, l'aval en dépend ; un changement amont se propage en aval | [III.3.1](../../../decouper/carte/motifs/) |
| **Partenariat** | *partnership* | deux équipes qui réussissent ou échouent ensemble, et planifient ensemble | [III.3.1](../../../decouper/carte/motifs/) |
| **Noyau partagé** | *shared kernel* | un petit morceau de modèle et de code commun à deux contextes, modifié d'un commun accord | [III.3.1](../../../decouper/carte/motifs/) |
| **Client-fournisseur** | *customer-supplier* | l'aval pèse sur les priorités de l'amont ; les changements se négocient | [III.3.1](../../../decouper/carte/motifs/) |
| **Conformiste** | *conformist* | l'aval adopte le modèle de l'amont tel quel | [III.3.1](../../../decouper/carte/motifs/) |
| **Couche anticorruption** | *anticorruption layer* (ACL) | l'aval traduit, à sa frontière, le modèle de l'amont dans le sien | [III.5](../../../decouper/anticorruption/) |
| **Hôte ouvert** | *open host service* | l'amont publie un service pensé pour plusieurs clients | [III.3.1](../../../decouper/carte/motifs/) |
| **Langage publié** | *published language* | un format d'échange documenté et versionné : un schéma d'événements, un contrat d'API | [III.3.1](../../../decouper/carte/motifs/) |
| **Chemins séparés** | *separate ways* | deux contextes qui renoncent à s'intégrer, chacun faisant ce qu'il lui faut | [III.3.1](../../../decouper/carte/motifs/) |
| **Étrangleur** | *strangler fig* | remplacer un système existant morceau par morceau, un aiguillage envoyant chaque cas vers l'ancien ou le nouveau | [III.6](../../../decouper/etrangleur/) |

## Les équipes

| Terme | En anglais | Ce que c'est | Où |
|---|---|---|---|
| **Loi de Conway** | *Conway's law* | un système reproduit la structure de communication de l'organisation qui le construit | [III.4.1](../../../decouper/equipes/conway/) |
| **Manœuvre inverse de Conway** | *inverse Conway maneuver* | organiser les équipes selon l'architecture voulue, pour que le système la suive | [III.4.1](../../../decouper/equipes/conway/) |
| **Team Topologies** | *Team Topologies* | quatre types d'équipes et trois modes d'interaction, pour organiser les équipes autour des flux de valeur | [III.4.2](../../../decouper/equipes/topologies/) |
| **Équipe alignée sur un flux** | *stream-aligned team* | livre de bout en bout la valeur d'un domaine métier ; ici, une équipe par contexte | [III.4.2](../../../decouper/equipes/topologies/) |
| **Équipe plateforme** | *platform team* | offre des services internes qui allègent les autres : identité, cluster, observabilité | [III.4.2](../../../decouper/equipes/topologies/) |
| **Équipe facilitatrice** | *enabling team* | aide un temps les autres à acquérir une compétence | [III.4.2](../../../decouper/equipes/topologies/) |
| **Équipe sous-système complexe** | *complicated-subsystem team* | porte une partie qui demande une expertise rare | [III.4.2](../../../decouper/equipes/topologies/) |
| **Charge cognitive** | *cognitive load* | ce qu'une équipe peut garder en tête ; un contexte trop grand la dépasse | [III.4.3](../../../decouper/equipes/proprietaire/) |
