---
title: "VI.4.2 Le parcours de bout en bout"
weight: 2
---

# VI.4.2 Le parcours de bout en bout

## Ce que les composants ne voient pas

Les tests de la page précédente remplacent le BFF par un faux, qui répond
ce qu'on lui dit. Ils ne savent donc rien de ce qui se passe derrière : que
le BFF relaie bien le motif d'un refus, que Sinistres applique la franchise,
que la saga fait vraiment régler un dossier et que l'écran finit par le
montrer. Un **parcours de bout en bout** joue un trajet de l'assuré dans un
vrai navigateur, devant le vrai système : le BFF, Contrats, Sinistres,
Indemnisation, PostgreSQL, Redpanda et NATS, démarrés comme aux chapitres
V.4 à VI.3.

C'est le niveau le plus convaincant, et le plus cher : un système entier à
démarrer, des secondes par test au lieu de millisecondes, et des causes
d'échec qui ne sont pas toutes des bogues (un service lent, un port pris).
On en écrit donc **peu**, et on choisit lesquels.

## Trois parcours, pas trente

L'espace assuré a trois parcours, un par trajet qui traverse plusieurs
contextes et qu'aucun autre niveau ne peut jouer :

| Parcours | Ce qu'il traverse |
|---|---|
| déclarer un dégât des eaux, et le voir réglé sans recharger | l'écran, le BFF, Sinistres, la saga, Indemnisation, puis le suivi de l'écran |
| un vol que le contrat ne couvre pas | la décision de Sinistres, et son motif jusqu'à l'écran |
| un IBAN faux | le refus typé de Sinistres, relayé par le BFF, rangé sous son champ |

Ce qui n'y est pas : le double clic, la réponse perdue, l'état inconnu, les
huit états et leurs explications. Ces cas dépendent de l'écran seul ; les
composants les testent en quelques millisecondes, et un parcours n'y
ajouterait que de la lenteur.

Ils sont écrits avec Playwright (`frontend/e2e/parcours.spec.ts`), et
passent dans son image officielle, qui fournit les navigateurs. Le
schéma suit le premier.

![Un parcours de bout en bout : le test remplit le formulaire, joue l'expert, et attend que l'écran dise « réglé »](parcours.svg)

```ts
test('déclarer un dégât des eaux, et le voir réglé sans recharger la page', async ({ page, request }) => {
  await declarer(page, 'Dégât des eaux')
  const numero = await numeroDeclare(page)
  await expect(dossier(page, numero)).toContainText('en expertise')
  // L'expert envoie son rapport ; la saga fait le reste (chapitre V.5).
  const rapport = await request.post(`${SINISTRES}/v1/sinistres/${numero}/expertise`, {
    data: { dommages_centimes: 200000 },
  })
  expect(rapport.status()).toBe(200)
  await expect(dossier(page, numero)).toContainText('réglé', { timeout: 20_000 })
  await expect(dossier(page, numero)).toContainText(/1\s700,00/)
})
```

Le test joue l'assuré par l'écran, comme les composants : par les libellés
et les rôles. Il joue aussi l'**expert**, qui n'a pas d'écran dans ce livre,
en appelant directement l'API de Sinistres. Un parcours n'est pas obligé de
tout faire passer par l'interface qu'il teste ; il doit faire passer par
elle ce qu'il veut vérifier.

Le numéro du dossier n'est pas supposé : il est lu dans le message de
l'écran. Les parcours partagent un système, et un numéro écrit en dur
casserait dès que l'ordre des tests change. Pour la même raison, ils passent
l'un après l'autre (`workers: 1`).

## Attendre sans dormir

Le premier parcours attend une chose qui prend du temps : la saga doit
demander le règlement, Indemnisation payer, et le suivi de l'écran
recharger (1 s, puis 3 s, puis 7 s : chapitre VI.2.2). La tentation est
d'écrire `waitForTimeout(10_000)`. C'est la source classique des tests
**instables** : trop court, le test échoue sur une machine chargée ; trop
long, il fait perdre dix secondes à chaque passage, sur toutes les
machines.

Les expectations de Playwright se **répètent** jusqu'à être vraies, ou
jusqu'au délai : `toContainText('réglé', { timeout: 20_000 })` regarde
l'écran à intervalles courts, et rend la main dès que « réglé » s'affiche.
Le délai n'est plus une durée d'attente, c'est un plafond. Le test dit ce
que l'assuré doit voir, pas combien de temps il faut patienter.

Les parcours, devant le système démarré par
[`demo.sh`](demo.sh) ([`resultats.txt`](resultats.txt)) :

```text
== Les parcours, devant le vrai système
  ✓  1 e2e/parcours.spec.ts:25:1 › déclarer un dégât des eaux, et le voir réglé sans recharger la page (1.7s)
  ✓  2 e2e/parcours.spec.ts:40:1 › un vol que le contrat ne couvre pas : déclaré, puis refusé avec son motif (268ms)
  ✓  3 e2e/parcours.spec.ts:47:1 › un IBAN faux : le refus sous le champ, et aucun dossier (304ms)
  3 passed (2.8s)
```

Le premier parcours, déclaration et règlement compris, dure 1,7 s, et non
dix : le test a rendu la main dès que l'écran a montré « réglé ». Ces 2,8 s ne comptent
pas le démarrage du système, qui pèse bien plus lourd (page suivante).

## Ce qu'un parcours rouge veut dire

Un parcours qui échoue dit qu'un trajet de l'assuré est cassé ; il dit mal
**où**. Le BFF a-t-il perdu le motif, Sinistres l'a-t-il mal écrit, l'écran
l'a-t-il mal placé ? Playwright garde une trace de l'échec (`trace:
'retain-on-failure'` : les requêtes, le DOM et une capture à chaque étape),
ce qui aide, mais la réponse précise vient des niveaux plus bas, s'ils ont
un test pour ce cas. C'est la raison de la page suivante : savoir, pour
chaque sorte de bogue, quel niveau l'attrape.
