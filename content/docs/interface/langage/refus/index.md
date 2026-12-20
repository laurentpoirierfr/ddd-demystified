---
title: "VI.3.3 Les refus du métier"
weight: 3
---

# VI.3.3 Les refus du métier

## Une phrase en bas du formulaire

Au chapitre VI.2, quand Sinistres refusait une déclaration, l'écran
affichait le `detail` du problème en bas du formulaire : « IBAN invalide :
clé de contrôle fausse ». La phrase était juste, mais l'écran ne savait
rien d'autre. Pour l'afficher sous le champ IBAN, il aurait fallu chercher
« IBAN » dans le texte : un écran qui lit les messages du domaine pour
deviner leur sens se casse dès qu'on les reformule.

Le chapitre V.3 a posé la règle côté Contrats ([V.3.3](../../../backend/api/erreurs/)) :
**un code par règle**, dans le `type` du problème RFC 9457, pour les
programmes ; le `detail` pour les personnes. Sinistres l'applique
maintenant à ses refus de déclaration, et y ajoute ce dont un formulaire a
besoin : **le champ en cause**.

## Un type par règle, un champ par refus

Le domaine nomme ses règles. Une date dans le futur et un IBAN manquant
étaient deux messages formatés à la volée ; ce sont maintenant deux erreurs
du domaine, qui restent des `ErrDeclaration` pour qui ne veut pas entrer
dans le détail :

```go
// ErrSurvenuFutur : le sinistre serait survenu après sa déclaration.
// C'est une ErrDeclaration.
ErrSurvenuFutur = fmt.Errorf("%w : survenu dans le futur", ErrDeclaration)
// ErrIBANManquant : pas de compte où verser l'indemnité. C'est une
// ErrDeclaration.
ErrIBANManquant = fmt.Errorf("%w : IBAN manquant", ErrDeclaration)
```

L'adaptateur HTTP de Sinistres fait correspondre chaque règle à un code et
à un champ. La table est dans l'adaptateur, pas dans le domaine : le
domaine ne sait pas qu'il existe un corps JSON, ni que la date s'y appelle
`survenu_le`.

```go
var refusDeclaration = []struct {
	err      error
	code     string
	location string
}{
	{valeur.ErrIBANInvalide, "iban-invalide", "body.iban"},
	{sinistre.ErrIBANManquant, "iban-manquant", "body.iban"},
	{sinistre.ErrSurvenuFutur, "survenu-dans-le-futur", "body.survenu_le"},
	{app.ErrCleReutilisee, "cle-reutilisee", "header.Idempotency-Key"},
	{sinistre.ErrDeclaration, "declaration-invalide", "body"},
}
```

L'ordre compte : `ErrSurvenuFutur` est aussi une `ErrDeclaration`, et la
règle la plus précise doit être trouvée la première. Le BFF relaie le
problème tel quel (chapitre VI.1) ; voici ce que reçoit le navigateur
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== Un IBAN dont la clé est fausse : la réponse du BFF
422
{
  "type": "urn:sinistres:regle:iban-invalide",
  "title": "Déclaration refusée",
  "status": 422,
  "detail": "IBAN invalide : clé de contrôle fausse",
  "errors": [
    {
      "message": "IBAN invalide : clé de contrôle fausse",
      "location": "body.iban"
    }
  ]
}
```

```text
== Un sinistre survenu dans le futur : le type et le champ
422 {"type":"urn:sinistres:regle:survenu-dans-le-futur","errors":["body.survenu_le"]}
```

Le format n'est pas inventé pour l'occasion : `errors[].location` est celui
qu'Huma produit pour ses propres refus de schéma. Une saisie que le BFF
refuse lui-même, avant même d'appeler Sinistres, arrive donc sous la même
forme, et l'écran n'a qu'un cas à traiter :

```text
== Une saisie que le contrat du BFF refuse lui-même (nature inconnue) : le même format
422 {"title":"Unprocessable Entity","errors":[{"location":"body.nature","message":"expected value to be one of \"incendie, degat-des-eaux, vol, bris-de-glace, catastrophe-naturelle\""}]}
```

## Le message sous son champ

Le formulaire range chaque refus sous le champ que `location` nomme. Il
compare `body.iban` aux champs de la `Declaration`, dont le type est généré
(page 1) : il ne lit jamais le texte du message.

```ts
function parChamp(err: ApiError, form: Declaration): { champs: ErreursParChamp; general?: string } {
  const champs: ErreursParChamp = {}
  for (const e of err.problem.errors ?? []) {
    const champ = e.location?.replace(/^body\./, '')
    if (champ && champ in form) champs[champ as Champ] = e.message
  }
  return Object.keys(champs).length ? { champs } : { champs, general: err.message }
}
```

Ce qui ne nomme aucun champ de la saisie reste en bas du formulaire, comme
avant : une clé d'idempotence réutilisée (`header.Idempotency-Key`), une
panne, une réponse perdue (chapitre VI.2). Modifier le champ efface son
message.

La démonstration remplit le formulaire dans Chromium et regarde où chaque
message s'affiche :

```text
== Dans le formulaire : ce que l'écran affiche, et où
  un IBAN dont la clé est fausse
      sous le champ iban : « IBAN invalide : clé de contrôle fausse »
  un sinistre survenu dans le futur
      sous le champ survenu_le : « déclaration invalide : survenu le 2099-01-01, dans le futur »
```

![Le formulaire de déclaration : le refus de l'IBAN s'affiche sous le champ IBAN](refus.png)

## Un refus n'est pas une erreur

Le troisième cas de la démonstration est d'une autre nature. Un vol, sur
un contrat qui ne couvre pas le vol, n'est pas une saisie à corriger :
c'est une déclaration recevable, que Sinistres **décide** de refuser
(chapitre VI.2.1). La réponse est un succès, `201`, et le dossier existe,
avec son état et son motif :

```text
  un vol, que le contrat ne couvre pas
      en bas du formulaire : « Sinistre S-000003 déclaré. »
  et dans la liste des sinistres : S-000003 | Vol | 2026-04-02 | refusé — contrat H-1042, vol : garantie non souscrite | 0,00 €
```

La différence n'est pas cosmétique. Une erreur de saisie (422) ne laisse
aucune trace : Mme Martin corrige et renvoie. Une décision du domaine est un
fait : le dossier refusé est dans l'historique, un gestionnaire peut le
revoir, Mme Martin peut le contester. Le langage du métier les distingue ;
les codes HTTP et l'écran aussi.

## Ce qu'il faut retenir du chapitre

- **Produire les contrats, pas les recopier** : le contrat du BFF est
  produit par son code, les types de l'application par ce contrat. Zéro
  type écrit à la main ; un champ renommé arrête le test du contrat, puis
  `tsc` à la ligne de l'écran, là où la copie affichait « NaN € ».
- **Conformiste, mais vérifié** : l'espace assuré reprend le langage
  publié par Sinistres, et un test compare ses listes au contrat de
  Sinistres. Un état ajouté là-bas fait échouer le test ici, sans qu'on y
  touche.
- **Le compilateur exige le sens, il ne l'écrit pas** : `Record<Etat, …>`
  refuse un état sans mot ni explication ; l'explication reste une question
  de métier. En production, un état inconnu s'affiche tel quel, en
  attendant que l'écran rattrape le contexte.
- **Un code par règle, un champ par refus** : `type` pour les programmes,
  `detail` pour les personnes, `errors[].location` pour le formulaire. Le
  même format pour les refus du schéma et ceux du domaine.
- **Une erreur de saisie n'est pas une décision** : la première se corrige
  et ne laisse rien ; la seconde est un dossier, avec son motif.
