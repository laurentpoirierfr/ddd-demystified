# DDD Demystified

Le Domain-Driven Design par une démarche complète, sur une compagnie
d'assurance fictive : explorer le métier en atelier (Event Storming), le
découper en contextes, le modéliser en Go, construire le backend, le BFF et le
frontend React, puis déployer dans Kubernetes.

Lire en ligne : <https://laurentpoirierfr.github.io/ddd-demystified/>
(le livre en PDF y est aussi).

## Construire

```bash
make serve      # prévisualisation sur http://localhost:1313/ddd-demystified/
make verifie    # construction, liens, numérotation, licence, exemples, historique
make pdf        # public/ddd-demystified.pdf (Docker ou Podman)
make exemples   # gofmt, go vet et go test sur les modules de go.work
```

Hugo extended et Go sont nécessaires ; le thème
[hugo-book](https://github.com/alex-shpak/hugo-book) est un module Hugo.

## Démonstrations

Chaque chapitre a une démonstration reproductible : un `demo.sh` dans le
dossier de la page, dont la sortie est recopiée dans `resultats.txt`.

| Chapitre | Script | Ce qu'il démontre | Prérequis |
|---|---|---|---|

## Licence

Le livre est sous licence CC BY-NC-ND 4.0, le code sous licence MIT : voir
[`LICENSE.md`](LICENSE.md).
