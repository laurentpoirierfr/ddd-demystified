---
title: "IV. Modéliser en Go"
bookCollapseSection: true
weight: 4
---

# Partie IV — Modéliser en Go

Le DDD tactique : objets-valeurs, agrégats, invariants, événements, règles et
temps, écrits en Go et testés.

- **IV.1** [Les objets-valeurs](objets-valeurs/) : le piège des types
  primitifs, le montant et la période, la franchise qui calcule.
- **IV.2** [Entités et agrégats](agregats/) : l'identité, la racine qui garde
  les invariants, et la taille d'un agrégat.
- **IV.3** [Invariants et concurrence](concurrence/) : deux modifications
  simultanées, le verrou optimiste sur PostgreSQL, migrations et sqlc.
- **IV.4** [Les événements du domaine](evenements/) : des faits au passé,
  l'enveloppe et le contenu, publier sans perdre ni inventer.
- **IV.5** [Règles et politiques](regles/) : la tarification extraite, les
  spécifications, les politiques et leurs tests.
- **IV.6** [Le temps dans le domaine](temps/) : date d'effet et date de
  saisie, l'avenant rétroactif, la bitemporalité.
