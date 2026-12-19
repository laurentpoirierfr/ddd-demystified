---
title: "III.1.3 Où investir"
weight: 3
---

# III.1.3 Où investir

## Une stratégie par type

Le type d'un sous-domaine dit comment le traiter ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Tarification                 5     5  cœur       construire, DDD complet
Gestion des sinistres        4     4  cœur       construire, DDD complet
Indemnisation                4     4  cœur       construire, DDD complet
Souscription                 4     3  cœur       construire, DDD complet
Gestion des contrats         3     3  support    construire, modèle sobre
Recours                      2     3  support    construire, modèle sobre
Encaissement des primes      2     2  support    construire en CRUD
Identité et accès            1     4  générique  acheter un logiciel éprouvé
Comptabilité générale        1     4  générique  acheter un logiciel éprouvé
Courriers et SMS             1     1  générique  service externe
Annuaire des agences         1     1  générique  service externe
```

| Type | Construire ? | Avec quel soin | Qui |
|---|---|---|---|
| Cœur | toujours, en interne | DDD complet : ateliers réguliers, modèle riche, tests des règles | la meilleure équipe, avec les experts |
| Support | oui, ou sous-traiter | un modèle sobre, voire un CRUD ; pas d'ateliers lourds | une équipe interne, ou un prestataire |
| Générique | non | intégrer un logiciel, un service, une bibliothèque | une équipe d'intégration |

## Le cœur, là où le DDD paie

Le DDD complet (ateliers, langage omniprésent, agrégats, événements) coûte
cher, on l'a vu au [chapitre I.1](../../../comprendre/pourquoi-ddd/couts/).
C'est sur le cœur qu'il rembourse son coût : les règles y sont nombreuses,
elles changent, et chaque erreur coûte de l'argent ou des clients. La
compagnie y met ses meilleurs développeurs, et leur donne accès aux
meilleurs experts.

C'est pourquoi la suite du livre se concentre sur la gestion des sinistres
et l'indemnisation : ce sont des sous-domaines cœur, et le parcours de
déclaration les traverse. La tarification, plus cœur encore, demanderait un
livre d'actuariat ; elle reste hors du périmètre.

## Le générique, à ne pas construire

Pour les sous-domaines génériques, la meilleure décision est presque
toujours de ne rien construire.

| Sous-domaine | Ce que la compagnie utilise | Dans ce livre |
|---|---|---|
| Identité et accès | Keycloak, un fournisseur OpenID Connect libre | [partie VII](../../../securiser/) |
| Comptabilité générale | un progiciel comptable, alimenté par des écritures | hors périmètre |
| Courriers et SMS | un service d'envoi externe | un adaptateur simulé |
| Annuaire des agences | une table et un écran, ou un service cartographique | hors périmètre |

Le piège est la complexité : l'identité et la comptabilité sont complexes,
et une équipe peut y voir un défi intéressant. Mais leur complexité est la
même pour tout le monde, et d'autres l'ont déjà résolue mieux que la
compagnie ne le fera.

## Le support, entre les deux

Les sous-domaines de support ne différencient pas, mais n'existent pas tout
faits : aucun logiciel du marché ne gère les recours exactement comme la
compagnie les pratique. On les construit, sans y mettre l'effort du cœur.
La gestion des contrats aura un modèle simple, l'encaissement des primes un
CRUD. Le livre les traitera plus vite.

> [!TIP]
> Un sous-domaine de support est un bon candidat à la sous-traitance, ou à
> un logiciel du marché légèrement adapté. Un sous-domaine cœur ne l'est
> jamais : le confier à d'autres, c'est leur confier ce qui fait la
> différence.

## Un cœur qui se déplace

La classification n'est pas définitive. Un sous-domaine cœur devient
générique quand le marché le rattrape : une pratique qui distinguait une
compagnie finit souvent par se généraliser, et ne distingue plus personne. À
l'inverse, un sous-domaine générique peut devenir cœur : si la compagnie
décide de se distinguer par la rapidité de ses indemnisations, le
règlement, jusque-là banal, passe au premier plan.

La carte se refait donc régulièrement, avec la direction, quand la
stratégie de l'entreprise change.

## Ce qu'il faut retenir du chapitre

- **Les sous-domaines appartiennent à l'espace du problème** : ils se
  découvrent dans les ateliers, avant tout découpage du logiciel.
- **Trois types, selon la différenciation** : cœur, support, générique ; la
  question est « perdrions-nous des clients si nous faisions comme nos
  concurrents ? »
- **Le DDD complet se réserve au cœur**, avec la meilleure équipe et les
  meilleurs experts ; c'est là qu'il rembourse son coût.
- **Le générique ne se construit pas**, même complexe : identité, comptabilité,
  envois s'achètent ou s'intègrent.
- **La carte se refait** quand la stratégie change : un cœur peut devenir
  générique, et l'inverse.
