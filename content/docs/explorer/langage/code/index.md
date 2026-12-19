---
title: "II.5.3 Le même mot dans le code, l'API et l'écran"
weight: 3
---

# II.5.3 Le même mot dans le code, l'API et l'écran

## Le dossier d'avant les ateliers

Voici le dossier de sinistre tel que l'équipe l'avait écrit avant les
ateliers (`exemples/langage/avant/dossier.go`). Chaque développeur a pris le
mot qui lui venait :

```go
// Claim est une déclaration de sinistre.
type Claim struct {
	ID           string    `json:"claimId"`
	Client       string    `json:"client"`
	DateSinistre time.Time `json:"dateSinistre"`
	Couverture   string    `json:"couverture"`
	Validation   bool      `json:"validated"`
	Montant      int64     `json:"montant"`
}
```

Et les libellés de l'écran de l'espace assuré (`avant/ecran/libelles.json`) :

```json
{
  "liste.titre": "Mes polices",
  "dossier.titre": "Suivi de ma demande de remboursement",
  "dossier.date": "Date de l'incident",
  "statut.valide": "Validation accordée"
}
```

## La vérification

Le programme lit le glossaire, puis parcourt le code Go (noms déclarés et
étiquettes JSON, qui sont les noms de l'API) et les libellés de l'écran. Il
découpe chaque nom en mots (`DateSinistre` donne « date », « sinistre »), et
cherche les mots interdits des contextes concernés. L'écran de l'espace
assuré parle de sinistres, de contrats et d'indemnités : on vérifie les trois
contextes ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Langage de sinistres, contrats, indemnisation dans ./avant :
  code   dossier.go:8          Claim                    « claim » → Dossier de sinistre
  api    dossier.go:9          claimId                  « claim » → Dossier de sinistre
  code   dossier.go:10         Client                   « client » → Assuré
  api    dossier.go:10         client                   « client » → Assuré
  code   dossier.go:11         DateSinistre             « date sinistre » → Survenance
  api    dossier.go:11         dateSinistre             « date sinistre » → Survenance
  code   dossier.go:12         Couverture               « couverture » → Garantie
  api    dossier.go:12         couverture               « couverture » → Garantie
  code   dossier.go:13         Validation               « validation » → Prise en charge
  écran  dossier.date          Date de l'incident       « date incident » → Survenance
  écran  dossier.titre         Suivi de ma demande de … « remboursement » → Indemnité
  écran  liste.titre           Mes polices              « police » → Contrat
  écran  statut.valide         Validation accordée      « validation » → Prise en charge
  ÉCHEC   13 mots interdits
```

Treize écarts, sur les trois couches. Le champ JSON `validated` n'est pas
relevé : « validated » n'est pas dans la liste des interdits. Le programme ne
comprend pas les mots, il les compare ; c'est le glossaire qui porte
l'intelligence, et il se complète à chaque oubli découvert.

## Le dossier réécrit

```go
// DossierSinistre est le travail de la compagnie sur un sinistre.
type DossierSinistre struct {
	Numero        string         `json:"numero"`
	Assure        string         `json:"assure"`
	Survenance    time.Time      `json:"survenance"`
	Garantie      string         `json:"garantie"`
	PriseEnCharge *PriseEnCharge `json:"priseEnCharge,omitempty"`
}
```

```json
{
  "liste.titre": "Mes contrats",
  "dossier.titre": "Suivi de mon dossier de sinistre",
  "dossier.date": "Date de survenance",
  "statut.pris-en-charge": "Pris en charge"
}
```

```text
Langage de sinistres, contrats, indemnisation dans ./apres :
  ok      aucun mot interdit
```

La réécriture n'a pas seulement changé des noms. Le booléen `Validation` est
devenu une `PriseEnCharge` qui porte un montant et le nom du gestionnaire :
en cherchant le bon mot, l'équipe a compris que la décision était un objet du
métier, pas un drapeau. Et la règle « une seule prise en charge par
dossier », trouvée au [chapitre II.3](../../conception/invariants/), a trouvé
sa place dans la méthode `DeciderPriseEnCharge`.

## Le langage dans la chaîne de construction

Une vérification comme celle-ci se lance à chaque modification, comme les
tests. Elle a ses limites, qu'il faut connaître :

| Elle repère | Elle ne repère pas |
|---|---|
| un mot interdit dans un nom, une étiquette JSON, un libellé | un mot correct employé dans le mauvais sens |
| les pluriels simples (« polices ») | un synonyme que le glossaire n'a pas encore listé |
| les mots composés (`DateSinistre`) | un nom inventé sans équivalent dans le glossaire |

Elle ne s'applique qu'au **code du domaine**, à son API et à ses écrans. Les
mots techniques (`Repository`, `Handler`, `Config`) ne sont pas du langage du
métier, et n'ont pas à être traduits : l'architecture hexagonale de la
[partie V](../../../backend/) sépare justement le domaine, qui parle le
langage du métier, des adaptateurs, qui parlent celui de la technique.

## Ce qu'il faut retenir du chapitre

- **Le langage omniprésent est un vocabulaire construit avec le métier**, et
  employé tel quel dans les conversations, le code, l'API et les écrans.
- **Un mot par notion** : les synonymes sont choisis, les autres mots notés en
  interdits ; et une traduction de l'anglais est un piège (*claim* n'est pas
  une réclamation).
- **Le langage est propre à un contexte** : un homonyme comme « contrat »
  n'est pas une erreur, mais l'indice d'une frontière.
- **Le glossaire vit dans le dépôt**, change avec le code, et chaque
  définition est validée par un expert du métier.
- **Un programme peut vérifier le langage du code**, de l'API et de l'écran ;
  il ne comprend pas les mots, et c'est le glossaire, tenu à jour, qui porte
  le sens.
