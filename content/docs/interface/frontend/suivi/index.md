---
title: "VI.2.2 Suivre un dossier qui avance seul"
weight: 2
---

# VI.2.2 Suivre un dossier qui avance seul

## Un écran en retard sur le domaine

Un dossier de sinistre avance sans l'assuré. L'expert envoie son rapport,
la saga demande le règlement, Indemnisation le paie, la banque le rejette
parfois (chapitre V.5). Chacun de ces pas change l'état du dossier dans
Sinistres, et aucun ne passe par l'écran de Mme Martin.

Un écran chargé une fois montre donc l'état du dossier **au moment du
chargement**. Si l'onglet reste ouvert, il affiche « en expertise » pour un
dossier réglé depuis une heure. Ce n'est pas une panne : c'est le
fonctionnement normal d'un système où d'autres acteurs agissent, et l'écran
doit le prendre en compte.

## Trois façons de suivre

- **Pousser** : le serveur prévient l'écran (WebSocket, *Server-Sent
  Events*). C'est le plus réactif, mais il faut une connexion ouverte par
  onglet, un BFF qui écoute les événements de Sinistres (le journal du
  chapitre V.6), et de quoi reprendre après une coupure.
- **Recharger à intervalle fixe** : simple, mais aveugle. Un rechargement
  par seconde, c'est 3 600 requêtes par heure et par onglet, y compris pour
  des dossiers clos depuis des mois.
- **Recharger tant que c'est utile** : l'écran sait quels états attendent
  quelqu'un d'autre. Il ne recharge que si l'un de ses dossiers est dans
  l'un d'eux, et de moins en moins souvent.

L'espace assuré prend la troisième. Elle ne demande rien de plus au BFF ni
aux services, et le domaine dit déjà ce qu'il faut savoir : les états où le
dossier **avance seul**.

```ts
// Les états où un dossier avance sans l'assuré : la saga attend l'expert,
// Indemnisation ou la banque (chapitre V.5). Les autres attendent l'assuré
// (coordonnées à rectifier) ou sont clos.
const avanceSeul = new Set(['en_expertise', 'reglement_demande', 'annulation_demandee'])
```

Le crochet `useSuivi` recharge alors l'écran après 1 s, puis 2 s, 4 s, et
ainsi de suite jusqu'à 30 s entre deux rechargements. Dès qu'un dossier
change d'état, il repart à 1 s ; quand plus aucun dossier n'avance seul, il
s'arrête. Rien tant que l'onglet est caché, et un rechargement quand
l'assuré y revient.

```ts
export function useSuivi(actif: boolean, version: string, reload: () => void) {
  useEffect(() => {
    if (!actif) return
    let delai = PREMIER
    let minuteur = 0
    const planifier = () => {
      minuteur = window.setTimeout(() => {
        if (document.visibilityState === 'visible') reload()
        delai = Math.min(delai * 2, DERNIER)
        planifier()
      }, delai)
    }
    // … et un rechargement au retour sur l'onglet (visibilitychange)
    planifier()
    return () => window.clearTimeout(minuteur)
  }, [actif, version, reload])
}
```

`version` est la liste des dossiers et de leurs états : quand elle change,
l'effet est relancé, et l'attente repart de 1 s.

## Dans un vrai navigateur

La démonstration ouvre l'espace dans Chromium, déclare un dégât des eaux par
le formulaire, puis joue l'expert 5 s plus tard, par l'API de Sinistres.
Indemnisation paie aussitôt. Le script relève toutes les 50 ms ce que
l'écran affiche, et note chaque requête au BFF ([`demo.sh`](demo.sh),
[`suivi.js`](suivi.js), [`resultats.txt`](resultats.txt)) :

```text
== Ce que l'écran montre du dossier S-000001 (temps depuis le clic sur « Déclarer »)
    0.1 s  en expertise
    7.1 s  réglé
  (l'expert envoie son rapport à   5.0 s)
```

Ce qu'en dit Sinistres, dans l'historique du dossier :

```text
== Les mêmes étapes, selon l'historique de Sinistres
    0.0 s  déclaration : degat-des-eaux le 14/03/2026
    5.1 s  expertise : dommages 2 000,00 €, franchise 300,00 €, plafond 2 000,00 € → indemnité 1 700,00 €
    5.1 s  règlement S-000001/R1 demandé : 1 700,00 € sur FR76 …
    5.1 s  règlement S-000001/R1 effectué le 20/12/2026
```

Et les requêtes de l'écran :

```text
== Les requêtes de l'écran au BFF après la déclaration
    0.0 s  POST /api/espace/H-1042/sinistres
    0.0 s  GET /api/espace/H-1042
    1.1 s  GET /api/espace/H-1042
    3.1 s  GET /api/espace/H-1042
    7.1 s  GET /api/espace/H-1042
  dossier en cours (7 s) : 5 requête(s) ; dossier clos, pendant les 60 s suivantes : 0
```

![Chronologie : Sinistres déclare le dossier à 0 s et le règle à 5,1 s ; l'écran affiche « en expertise » jusqu'à 7,1 s, puis « réglé » ; les rechargements tombent à 0, 1,1, 3,1 et 7,1 s, espacés de 1, 2 puis 4 s, et plus aucun ensuite.](chronologie.svg)

L'écran a montré « réglé » **2 s** après le paiement : c'est le prix du
suivi à intervalle croissant. Il n'a jamais montré « règlement demandé » :
l'étape a duré moins d'un rechargement. Une fois le dossier clos, il n'a
plus rien demandé pendant une minute, et ne demandera plus rien. Un
rechargement à la seconde aurait fait 67 requêtes sur la même durée.

> [!NOTE]
> Le retard affiché n'est pas une incohérence à corriger : l'écran montre un
> état qui **a été** vrai, daté par sa dernière lecture. C'est la cohérence à
> terme du chapitre V.4, vue depuis l'utilisateur. Ce qui compte est de ne
> jamais afficher un état qui n'a pas existé, et de ne pas laisser l'écran
> figé indéfiniment.

## Quand le rechargement échoue

Si Sinistres ou le BFF ne répondent pas pendant le suivi, l'écran ne se vide
pas : `useApi` garde les données déjà affichées, et un bandeau dit que la
mise à jour a échoué. Le suivi continue, et le prochain rechargement
réussi efface le bandeau. Ce comportement n'est pas mesuré ici ; le
chapitre VI.4 le teste.

L'onglet caché, lui, ne recharge pas : ce comportement n'est pas mesuré non
plus, Chromium sans interface ne cachant pas ses onglets.
