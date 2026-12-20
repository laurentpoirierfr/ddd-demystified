---
title: "VI.4.1 Tester ce que voit l'assuré"
weight: 1
---

# VI.4.1 Tester ce que voit l'assuré

## Ce qu'un écran promet

Le chapitre VI.2 a donné à l'écran des comportements précis, et le
chapitre VI.3 en a ajouté : un double clic n'envoie qu'une déclaration ;
après une coupure, le nouvel essai garde sa clé d'idempotence ; un refus
s'affiche sous le champ qu'il nomme ; chaque état se dit avec son mot et
son explication ; le suivi recharge à 1, 3 et 7 s tant qu'un dossier
avance, et plus du tout ensuite. Jusqu'ici, ces promesses n'étaient
vérifiées que par les démonstrations, dans Chromium, devant le système
complet : une minute pour le suivi, et rien qui tourne à chaque
modification.

Un **test de composant** vérifie une promesse de l'écran sans navigateur ni
système. Le composant est rendu dans jsdom, une implémentation du DOM en
JavaScript, par Vitest et Testing Library ; le réseau est remplacé par un
faux BFF.

## Chercher comme l'assuré

Testing Library impose une discipline : on trouve les éléments **comme
l'assuré les trouve**, par leur libellé, leur rôle et leur texte, jamais
par une classe CSS ou la structure du DOM.

```tsx
async function remplir(date = '2026-04-02') {
  const u = userEvent.setup()
  render(<Declarer contrat="H-1042" natures={naturesDeclarables} onDeclare={() => {}} />)
  await u.selectOptions(screen.getByLabelText('Nature'), 'Dégât des eaux')
  await u.type(screen.getByLabelText('Survenu le'), date)
  await u.type(screen.getByLabelText('IBAN'), IBAN)
  return u
}
```

Le test survit ainsi à un changement de mise en page, mais pas à un champ
qui perd son libellé ; et un champ sans libellé est un défaut réel, pour
les personnes qui utilisent un lecteur d'écran. Le test du refus sous son
champ l'a montré : la première version affichait le message sous le champ,
mais sans le **relier** au champ. Un voyant le voyait, un lecteur d'écran
ne le lisait pas avec l'IBAN, et le test n'avait aucun moyen honnête de le
trouver. Le composant `Champ` relie désormais le refus à son champ
(`aria-invalid`, `aria-describedby`), et le test vérifie ce lien, celui
qu'un lecteur d'écran suit :

```tsx
it('affiche un refus du métier sous le champ qu’il nomme', async () => {
  fauxBFF({ status: 422, corps: ibanFaux })
  await declarer(await remplir())
  await screen.findByRole('alert')
  const iban = screen.getByLabelText('IBAN')
  expect(iban.getAttribute('aria-invalid')).toBe('true')
  expect(description(iban)).toBe('IBAN invalide : clé de contrôle fausse')
  expect(screen.getByLabelText('Survenu le').getAttribute('aria-invalid')).toBeNull()
})
```

## Un faux BFF, typé par le contrat

Le faux BFF remplace `fetch`. Il reçoit une liste de réponses, une par
requête, et garde les requêtes reçues pour qu'on les examine. Deux réponses
spéciales jouent le réseau qui flanche : `coupure` (la connexion tombe sans
réponse) et `attente` (la réponse n'arrive jamais).

```ts
type Reponse = { status: number; corps: Espace | Sinistre | Problem } | 'coupure' | 'attente'
```

Le point important est dans ce type : `Espace`, `Sinistre` et `Problem` sont
les types **générés du contrat** du chapitre VI.3. Les données de test sont
du code TypeScript comme l'écran ; si le contrat change, elles cessent de
compiler en même temps que lui. Un faux qui continuerait de répondre
l'ancien contrat ferait passer des tests sur un monde qui n'existe plus :
c'est le défaut classique des doublures écrites à la main.

Avec lui, les promesses de l'écran deviennent des tests de quelques
lignes. La réponse perdue du chapitre VI.2.3, qui demandait Chromium et un
script pour couper une réponse au vol :

```tsx
it('renvoie la même clé après une coupure : un seul dossier', async () => {
  const requetes = fauxBFF('coupure', { status: 201, corps: sinistre() })
  const u = await remplir()
  await declarer(u)
  expect((await screen.findByRole('alert')).textContent).toContain('peut-être été reçue')
  await declarer(u)
  await screen.findByRole('status')
  expect(requetes).toHaveLength(2)
  expect(requetes[0].cle).toBeTruthy()
  expect(requetes[1].cle).toBe(requetes[0].cle)
})
```

## Le temps, simulé

Le suivi d'un dossier (chapitre VI.2.2) dépend du temps : des
rechargements à 1, 3, 7 s, puis plus rien pendant une minute. Vitest
remplace l'horloge par une horloge simulée, que le test avance à volonté ;
la minute passe en quelques millisecondes :

```tsx
render(<EspacePage contrat="H-1042" />)
// Le premier chargement d'abord : sans minuteur en attente, l'horloge
// sauterait les 7 s avant que le suivi n'ait commencé.
await act(() => vi.advanceTimersByTimeAsync(0))
await act(() => vi.advanceTimersByTimeAsync(7_000))
expect(screen.getByRole('row', { name: /S-000001/ }).textContent).toContain('réglé')
await act(() => vi.advanceTimersByTimeAsync(60_000))
expect(requetes.map((r) => r.a - debut)).toEqual([0, 1000, 3000, 7000])
```

Ce test a demandé deux corrections, toutes deux instructives. Le suivi
appelait `window.setTimeout`, qui sous jsdom n'est pas la fonction que
l'horloge simulée remplace : il appelle maintenant `setTimeout`, ce qui ne
change rien dans un navigateur. Et le faux BFF ne rend pas un vrai
`Response`, dont la lecture du corps passe par des minuteurs que l'horloge
simulée arrêterait. Simuler le temps oblige à savoir qui, dans le code,
attend quoi.

## Ce qu'ils disent, et en combien de temps

Les dix-huit tests, joués par [`demo.sh`](demo.sh)
([`resultats.txt`](resultats.txt)) :

```text
== Les tests de composants
  ✓ src/espace/EspacePage.test.tsx > Suivre un dossier qui avance seul > recharge à 1, 3 et 7 s tant qu’un dossier avance, puis plus du tout
  ✓ src/espace/Sinistres.test.tsx > Mes sinistres > dit l’état en_expertise avec son mot et son explication
…
  ✓ src/espace/Sinistres.test.tsx > Mes sinistres > affiche tel quel un état que l’écran ne connaît pas encore
  ✓ src/espace/Sinistres.test.tsx > Mes sinistres > distingue « Sinistres n’a pas répondu » de « aucun sinistre »
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > envoie la saisie au BFF, et dit le numéro du dossier
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > affiche un refus du métier sous le champ qu’il nomme
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > efface le refus quand l’assuré corrige le champ
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > n’envoie qu’une déclaration sur un double clic
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > renvoie la même clé après une coupure : un seul dossier
  ✓ src/espace/Declarer.test.tsx > Déclarer un sinistre > tire une nouvelle clé pour une autre saisie
  Tests  18 passed (18)
  Duration  2.02s (environment 49%, tests 35%, setup 8%, transform 5%, import 2%)
```

Deux secondes, dont la moitié à préparer jsdom : de quoi les lancer à
chaque enregistrement d'un fichier (`vitest` sans `run` les relance tout
seul). Le nom de chaque test est une phrase sur ce que voit l'assuré ; la
liste se lit comme la spécification de l'écran.

La démonstration renomme ensuite `indemnite_centimes` dans le contrat du
BFF, régénère les types, et compile l'application **avec ses tests** :

```text
== Le contrat renomme indemnite_centimes en indemnite (types régénérés)
  tsc, sur l'application et ses tests :
    src/espace/EspacePage.test.tsx(12,75): error TS2353: Object literal may only specify known properties, and 'indemnite_centimes' does not exist …
    src/espace/Sinistres.tsx(39,44): error TS2339: Property 'indemnite_centimes' does not exist …
    src/test/faux-bff.ts(44,3): error TS2353: Object literal may only specify known properties, and 'indemnite_centimes' does not exist …
```

L'écran, le faux BFF et un test : trois erreurs pour un changement de
contrat, et aucune donnée de test qui continue de décrire l'ancien.
