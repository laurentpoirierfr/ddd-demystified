---
title: "V.5.3 Les délais"
weight: 3
---

# V.5.3 Les délais

## Ce qui arrive quand rien n'arrive

Une saga avance quand un message arrive. Mais les pires dossiers sont ceux
où **rien** n'arrive : l'expert ne rend pas son rapport, Indemnisation ne
répond pas. Aucun message ne signale un silence. Il faut l'attendre, avec
une date : c'est une **échéance**.

Les délais du dossier sont des règles métier, écrites avec le gestionnaire
de sinistres, et ce sont des constantes du domaine :

| Échéance | Posée | Due | Si elle a encore un sens |
|---|---|---|---|
| `relance_expert` | à la déclaration | J+10 | relancer l'expert |
| `escalade_expertise` | à la déclaration | J+20 | confier le dossier à un gestionnaire senior |
| `relance_reglement` | à chaque demande de règlement | 3 jours après | renvoyer la même demande ; après 3 relances, escalade |

## Ne jamais annuler une échéance

Le rapport arrive à J+12 : l'escalade de J+20 n'a plus d'objet. Faut-il la
supprimer ? Le livre ne le fait pas. Chaque étape de la saga devrait alors
savoir quelles échéances elle rend inutiles : la règle serait répartie
partout. Elle est inversée : une échéance **vérifie en échéant** si elle a
encore un sens, et l'agrégat décide.

```go
case EscaladeExpertise:
	if s.etat == EnExpertise && !s.escalade {
		s.escalade = true
		s.tracer(maintenant, "dossier confié à un gestionnaire senior : pas de rapport après %d jours", jours(maintenant.Sub(s.declareLe)))
		return true
	}
```

Une échéance sans objet est marquée traitée, sans rien changer au dossier.
La relance d'un règlement porte l'identifiant de sa demande (`Ref`) : celle
d'une demande `R1`, rejetée puis remplacée par `R2`, ne relance pas `R2`.

## L'heure vient de dehors

Le domaine ne lit jamais l'heure. Chaque méthode de l'agrégat reçoit
`maintenant` ; le service le tient d'une fonction `now`, `time.Now` en
production, une horloge qu'on avance à la main dans les tests. C'est ce qui
permet de démontrer vingt jours de relances en quelques secondes, et de
tester qu'une échéance échoit au bon jour, sans `time.Sleep`.

Les échéances vivent dans une table PostgreSQL, écrite dans la transaction
du sinistre, comme les commandes de l'outbox. Le worker les fait échoir à
intervalle régulier (`saga.echeancier_interval`, une minute par défaut),
une échéance par transaction, la plus ancienne d'abord :

```sql
SELECT id, sinistre, type, due_le, ref FROM echeances
WHERE traitee_le IS NULL AND due_le <= @maintenant
ORDER BY due_le, id
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

`FOR UPDATE` verrouille l'échéance jusqu'à la fin de la transaction ;
`SKIP LOCKED` fait passer les autres workers à la suivante, au lieu de les
faire attendre. Deux workers ne traitent jamais la même échéance. Si deux
échéances d'un même sinistre échoient en même temps dans deux workers, le
second bute sur la version du sinistre (le verrou optimiste du chapitre
IV.3) : sa transaction est annulée, et l'échéance reprise au tour suivant.

## La démonstration : l'horloge avance

Le test de la page précédente, sur PostgreSQL, avec une horloge qui avance
d'un jour à chaque tour, et l'échéancier lancé après chaque pas
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)). Chaque partie
part d'une base vide.

```text
  1. Aucun rapport d'expertise : l'échéancier tourne chaque jour
    J+10, relance_expert      → expert relancé : pas de rapport après 10 jours
    J+20, escalade_expertise  → dossier confié à un gestionnaire senior : pas de rapport après 20 jours
```

Le cas simple : deux échéances, deux traces au bon jour, rien les autres
jours.

```text
  2. Le rapport arrive à J+12, puis Indemnisation ne répond pas
    J+10, relance_expert      → expert relancé : pas de rapport après 10 jours
    J+12, rapport de l'expert → règlement S-000001/R1 demandé : 600,00 € sur FR76 **** **** 0189
    J+15, relance_reglement   → règlement S-000001/R1 sans réponse : demande renvoyée (relance 1)
    J+18, relance_reglement   → règlement S-000001/R1 sans réponse : demande renvoyée (relance 2)
    J+20, escalade_expertise  → sans objet, rien à faire
    J+21, relance_reglement   → règlement S-000001/R1 sans réponse : demande renvoyée (relance 3)
    J+24, relance_reglement   → règlement S-000001/R1 sans réponse après 3 relances : dossier confié à un gestionnaire senior
    Indemnisation se réveille : demande S-000001/R1 reçue 4 fois, 1 virement, état regle
```

L'escalade de J+20 échoit, mais le rapport est arrivé : sans objet. Puis
Indemnisation reçoit la demande et ne répond pas (dans le test, ses
réponses ne partent pas). Sinistres renvoie la **même** demande tous les
trois jours, puis, après trois relances, confie le dossier à un humain. Il
ne crée pas une demande `R2` : une nouvelle demande serait un second
virement possible. Quand Indemnisation se réveille, elle a reçu la demande
quatre fois, et ne vire qu'une fois, parce qu'elle reconnaît son
identifiant. C'est le partage du travail : Sinistres a le droit de
renvoyer parce qu'Indemnisation est idempotente sur la demande.

## Le worker arrêté, deux workers en même temps

```text
  3. Le worker est arrêté 30 jours, puis redémarre
    J+30, relance_expert      → expert relancé : pas de rapport après 30 jours
    J+30, escalade_expertise  → dossier confié à un gestionnaire senior : pas de rapport après 30 jours
    passage suivant : 0 échéance(s)
```

Une échéance n'est pas un minuteur en mémoire, qui serait perdu à l'arrêt
du processus : c'est une ligne en base. Au redémarrage, les échéances en
retard échoient, chacune une fois, dans l'ordre de leur date, et les traces
disent le vrai délai : 30 jours, pas 10. Les deux échéances échoient
ensemble ; relancer l'expert le jour où l'on confie le dossier à un senior
n'a plus grand sens. Sauter une échéance dépassée par une plus grave est
une règle à écrire avec le métier, dans `Echoir`, si elle est voulue :
l'échéancier ne la devine pas.

```text
  4. Deux workers font échoir 100 échéances en même temps
    premier worker : 47, second : 53 ; échéances traitées : 100 ; sinistres relancés deux fois : 0
```

Cinquante sinistres, deux échéances chacun, deux échéanciers lancés au même
instant. Ils se partagent le travail sans se concerter, et aucun expert
n'est relancé deux fois. Le partage (47 et 53 ici) change d'un passage à
l'autre ; le total et l'absence de doublon, non.

## Ce qu'il faut retenir du chapitre

- **Une saga, c'est des étapes locales et des compensations** : chaque
  étape est une transaction dans un seul contexte ; aucune transaction ne
  couvre Sinistres et Indemnisation, ni les jours d'une expertise.
- **L'orchestrateur, c'est l'agrégat** : l'état du sinistre est l'étape de
  la saga, et chaque commande, réponse ou échéance y produit des effets,
  écrits dans sa transaction (outbox, échéances). Le dossier dit à tout
  moment où il en est.
- **Les commandes passent par la messagerie** : NATS JetStream, des streams
  en file de travail, vides une fois les commandes traitées ; le journal de
  Contrats, lui, reste. Indemnisation arrêtée retarde un règlement, sans
  le perdre.
- **Une compensation n'est pas une annulation** : elle dépend de l'étape
  atteinte (refuser, annuler le règlement, engager un recours), et elle
  peut changer de nature quand une réponse arrive trop tard.
- **Les délais sont des échéances en base** : posées par l'agrégat, jamais
  annulées, vérifiées en échéant, partagées entre workers par
  `FOR UPDATE SKIP LOCKED`, et une demande renvoyée garde son identifiant :
  Indemnisation ne paie qu'une fois.
