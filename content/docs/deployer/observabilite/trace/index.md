---
title: "VIII.5.1 Une trace, de l'écran au règlement"
weight: 1
---

# VIII.5.1 Une trace, de l'écran au règlement

## Une trace, des spans

Une trace est l'arbre des opérations déclenchées par une requête. Chaque
nœud est un span : un nom, un début, une durée, des attributs, et le span
parent. L'appel HTTP reçu par l'API est un span. La requête SQL qu'il
lance en est un autre, enfant du premier. Le message qu'il publie aussi.

Pour que l'arbre traverse les services, chacun transmet le contexte de la
trace (identifiant de trace, span parent, décision d'échantillonnage) à
celui qu'il appelle. Le format est celui du W3C, l'en-tête `traceparent` :

```
traceparent: 00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01
             │  │                                │                └ échantillonnée
             │  └ identifiant de la trace        └ span parent
             └ version
```

Sur HTTP, c'est un en-tête. Dans un message, c'est une métadonnée. Les
services du livre l'écrivent dans l'outbox avec le message (chapitre
V.4) : le relais le recopie dans Redpanda ou NATS, et le consommateur
reprend la trace là où elle s'était arrêtée, même des heures plus tard.

## Le collecteur et Jaeger

Les services n'envoient pas leurs spans directement à Jaeger. Ils les
envoient à un collecteur OpenTelemetry, par le protocole OTLP. Le
collecteur les transforme, puis les confie à Jaeger, qui les range et les
affiche. Ce relais a trois raisons d'être. Les services ne connaissent
qu'une adresse (`http://collecteur:4318`), et le stockage change sans eux.
Le nettoyage des données personnelles se fait à un seul endroit (page
suivante). Et une panne de Jaeger ne ralentit pas les services : le
collecteur absorbe.

Les deux tournent dans l'espace de noms `assurance`, avec le niveau
`restricted` de Pod Security et leurs politiques réseau (chapitre VIII.4).
Tout pod peut envoyer au collecteur, et seul le collecteur écrit dans
Jaeger. L'interface de Jaeger n'est pas sur l'entrée publique : on la
consulte par port-forward, comme un outil d'administration.

Trois services n'envoyaient rien. Le BFF avait ses traces désactivées par
défaut. Indemnisation, écrit à part au chapitre V.5, n'avait pas de
traces du tout : la saga se serait arrêtée à la porte de NATS. Il reprend
maintenant le contexte de la commande et le réécrit dans sa réponse :

```go
// La trace de la commande continue ici : le contexte vient de
// l'en-tête traceparent écrit par Sinistres.
mctx := otel.GetTextMapPropagator().Extract(ctx, entetes(m.Headers()))
mctx, span := tracer.Start(mctx, m.Subject()+" process", trace.WithSpanKind(trace.SpanKindConsumer), …)
```

Le type `entetes` adapte les en-têtes NATS au propagateur. Il garde les
clés telles quelles : Sinistres écrit `traceparent` en minuscules, et les
en-têtes NATS distinguent la casse. Le menu, enfin, n'est pas instrumenté.
Il ne participe pas au parcours d'un sinistre, et le BFF trace déjà ses
appels vers lui.

## La déclaration, depuis l'écran

Mme Martin se connecte dans un vrai navigateur, puis la démonstration
envoie la déclaration que fait l'écran, avec son cookie de session :

```text
== La déclaration, depuis l'écran
  sinistre déclaré                   : S-000010
  traceparent envoyé par l'appelant  : 0af7651916cd43dd…
  trace ouverte par le BFF           : 25940452765999a6…
  lien vers le contexte reçu         : 1
  POST /api/espace/{contrat}/sinistres                               espace-assure          4.6 ms
    HTTP POST                                                        espace-assure          4.3 ms
      POST /v1/sinistres                                             sinistres-api          3.3 ms
        sinistres send                                               sinistres-api          0.1 ms
          sinistre.declare.v1 process (tableau)                      sinistres-worker       4.3 ms
          sinistre.declare.v1 process (delais-expertise)             sinistres-worker       0.1 ms
  29 spans, 3 services
```

L'arbre masque les requêtes SQL, qui sont des spans eux aussi. Le span
`HTTP POST` est l'appel du BFF vers l'API. Entre les deux, le sidecar
(chapitre VII.2) relaie l'en-tête `traceparent` sans créer de span : il
est transparent pour la trace. Puis l'événement `sinistre.declare.v1`
part dans Redpanda, et ses deux lecteurs, le tableau de bord et le suivi
des délais d'expertise, rejoignent la même trace.

## L'expertise, jusqu'au règlement

```text
== L'expertise, jusqu'au règlement
  état du dossier                    : regle
  POST /v1/sinistres/{numero}/expertise                              sinistres-api          6.6 ms
    sinistres send                                                   sinistres-api          0.3 ms
      sinistre.expertise.v1 process (delais-expertise)               sinistres-worker       2.1 ms
      sinistre.expertise.v1 process (tableau)                        sinistres-worker       4.6 ms
    sinistres send                                                   sinistres-api          0.3 ms
      sinistre.reglement-demande.v1 process (delais-expertise)       sinistres-worker       0.1 ms
      sinistre.reglement-demande.v1 process (tableau)                sinistres-worker       4.8 ms
    indemnisation.regler send                                        sinistres-api          0.3 ms
      indemnisation.regler process                                   indemnisation          5.0 ms
        sinistres.reglement-effectue send                            indemnisation          0.9 ms
          sinistres.reglement-effectue.v1 process                    sinistres-worker      11.3 ms
            sinistres send                                           sinistres-worker       1.7 ms
              sinistre.regle.v1 process (delais-expertise)           sinistres-worker       0.1 ms
              sinistre.regle.v1 process (tableau)                    sinistres-worker       7.4 ms
  64 spans, 3 services
  dont SQL : 50 spans
```

Toute la saga du chapitre V.5 est là, dans une seule trace. L'expertise
publie deux événements dans Redpanda et une commande dans NATS.
Indemnisation la traite et répond. Le worker de Sinistres reçoit la
réponse, marque le dossier réglé, et publie `sinistre.regle.v1`. La
profondeur de l'arbre suit la causalité, pas le temps : la réponse
d'Indemnisation est un enfant de la commande, qui est un enfant de
l'expertise.

La déclaration et l'expertise sont deux traces, pas une. Entre les deux,
il y a des jours, et deux personnes : le gestionnaire et l'expert. Une
trace suit une requête et ses suites, pas la vie d'un dossier. Ce qui
relie les traces d'un même dossier, c'est son numéro, `S-000010`, que les
spans portent dans leurs URL.

## Deux défauts, vus dans les vraies traces

Le premier coup d'œil à Jaeger a montré des spans tous nommés `POST`, sans
la route. Le middleware `Tracing` nomme pourtant les spans par leur route
(`POST /v1/sinistres/{numero}/expertise`), et son test le vérifiait. Le
test plaçait `Tracing` juste devant le routeur. Dans le vrai programme,
d'autres middlewares s'intercalent (celui de l'identité, par exemple), et
chacun de ceux qui ajoutent une valeur au contexte copie la requête (`r.WithContext`). Le
routeur écrit la route choisie (`r.Pattern`) sur la dernière copie, et
`Tracing` ne la voit jamais. La correction est un petit middleware,
`Route`, placé juste devant le routeur, qui lui demande la route qu'il va
choisir et renomme le span. Son test reproduit la chaîne réelle : un
middleware qui copie la requête entre les deux.

Le second défaut touche à la sécurité. La démonstration envoie au BFF un
`traceparent` inventé. Avant la correction, le BFF le reprenait : la
déclaration rejoignait une trace dont l'appelant avait choisi
l'identifiant, et la décision d'échantillonnage. Un appel refusé un peu
plus tôt, avec le même en-tête, se retrouvait dans la même trace. Un
appelant extérieur peut ainsi mêler ses requêtes à celles des autres, ou
forcer l'échantillonnage de tout ce qu'il envoie. Le BFF est l'entrée
publique : il ouvre désormais une nouvelle trace pour chaque requête, et
garde le contexte reçu comme simple lien
(`otelhttp.WithPublicEndpointFn`). C'est la ligne `lien vers le contexte
reçu : 1` de la sortie. Les services internes, eux, continuent de
reprendre le contexte : il vient du BFF ou d'un autre service.

## Les journaux de la même trace

Chaque ligne de journal écrite pendant une requête porte `trace_id` et
`span_id` (chapitre V.1). Indemnisation les écrit aussi désormais. Une
trace retrouve donc ses journaux, dans tous les services :

```text
== Les journaux de la même trace
  sinistres-api     request /v1/sinistres/S-000010/expertise
  sinistres-worker  reply handled S-000010/R1
  indemnisation     règlement S-000010/R1
```

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt). L'arbre est affiché par
[`arbre.py`](../arbre.py), qui lit une trace dans l'API de Jaeger.
