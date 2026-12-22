---
title: "VII.1.3 Exigences et sécurité dès la conception"
weight: 3
---

# VII.1.3 Exigences et sécurité dès la conception

## Ce que la loi demande

Un assureur ne choisit pas seul son niveau de sécurité. Deux textes
européens l'encadrent directement.

Le **RGPD** (règlement UE 2016/679) s'applique dès qu'on traite des données
personnelles, et le fil rouge n'en manque pas :

- l'article 5 pose la **minimisation** (ne collecter que le nécessaire) et
  l'**intégrité et la confidentialité** des données ;
- l'article 25 demande la **protection des données dès la conception et
  par défaut** : la sécurité se décide avec le modèle, pas après ;
- l'article 32 demande des mesures de sécurité **adaptées au risque**, ce
  qui suppose d'avoir analysé le risque : c'est le registre de la page
  VII.1.1 ;
- l'article 33 impose de notifier une violation à l'autorité de contrôle
  (la CNIL en France) dans les 72 heures. La liste des assurés servie à un
  inconnu, à la page précédente, en est une.

**DORA** (*Digital Operational Resilience Act*, règlement UE 2022/2554),
applicable depuis le 17 janvier 2025, vise les entités financières, dont
les entreprises d'assurance : gestion du risque informatique, gestion et
notification des incidents, tests de résilience, maîtrise des prestataires.
Il demande notamment de savoir **qui a accès à quoi** et de pouvoir
**reconstituer un incident**, ce qui rejoint la traçabilité du
chapitre VII.4.

Ce livre n'est pas un guide juridique : la conformité se construit avec le
délégué à la protection des données et les équipes de conformité. Mais ces
textes disent la même chose que le registre : **analyser le risque, puis
concevoir en conséquence**.

## Sept exigences

Chaque menace du registre renvoie à une ou plusieurs exigences. Il y en a
sept, chacune confiée à un chapitre de la partie VII
(`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Par exigence : les menaces qu'elle doit écarter, et son chapitre
  E1  VII.2  11 menaces  authentifier chaque personne, et traiter l'anonyme comme un profil à part entière
  E2  VII.3   1 menace   confirmer hors du canal habituel les gestes qui déplacent de l'argent
  E3  VII.3  16 menaces  autoriser selon le domaine : son contrat, son portefeuille, ses missions, son plafond
  E4  VII.4   7 menaces  tracer qui a décidé quoi, quand, sur quelle base, sans pouvoir le réécrire
  E5  VII.5   4 menaces  ne publier et ne garder que les données personnelles nécessaires
  E6  VII.6   9 menaces  authentifier les services, propager l'identité, valider chaque message reçu
  E7  VII.7   0 menace   n'offrir à l'écran que les gestes permis, sans y voir une protection
```

**E3 couvre 16 menaces sur 26** : l'autorisation selon le domaine est le
cœur de la partie. L'authentification (E1) dit *qui* appelle ; elle ne dit
pas si Mme Martin peut lire le dossier S-000002. Seul le domaine sait que
ce dossier est sur un autre contrat que le sien.

**E2 n'écarte qu'une menace**, mais la plus coûteuse : remplacer l'IBAN
d'un dossier pour détourner l'indemnité. Une session volée suffit à le
faire ; une confirmation hors du canal habituel (un code envoyé à l'assuré,
une validation par le gestionnaire) l'empêche. Elle viendra avec le
chapitre VII.3, quand l'espace assuré permettra de rectifier son IBAN, et
seulement sur ses propres dossiers.

**E7 n'écarte aucune menace**, et c'est voulu. Le menu selon le profil
(chapitre VII.7) améliore l'écran : l'assuré ne voit pas « expertiser », et
l'anonyme ne voit que ce qui le concerne. Mais un bouton masqué ne protège
rien : l'attaquant de la page précédente n'a jamais ouvert l'écran, il
appelait les services. Chaque service revérifie, toujours.

## Qui doit pouvoir faire quoi

Le registre donne aussi la cible, acteur par acteur
(`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Qui doit pouvoir faire quoi, selon le registre (19 opérations)
  anonyme        0 opération
  assure         8 opérations
      contrats   lire-contrat, resilier
      espace     declarer-sinistre, lire-espace
      sinistres  declarer-sinistre, lire-sinistre, lister-sinistres, rectifier-coordonnees
  gestionnaire  12 opérations
      contrats   ajouter-garantie, changer-de-bien, lire-contrat, lister-contrats, modifier-plafond, resilier, retirer-garantie
      sinistres  declarer-sinistre, lire-delais-expertise, lire-sinistre, lire-tableau, lister-sinistres
  expert         2 opérations
      sinistres  expertiser-sinistre, lire-sinistre
  service        5 opérations
      contrats   souscrire
      sinistres  declarer-sinistre, lire-couverture, lister-sinistres, verifier-couverture
```

Aujourd'hui, les 19 opérations sont ouvertes à quiconque joint le service.
La cible en ouvre **aucune à l'anonyme**, et **deux seulement à l'expert**.

L'anonyme à zéro n'est pas la fin de l'histoire : le chapitre VII.7 lui
donnera des gestes propres (un devis, la documentation, la connexion), qui
seront de nouvelles opérations. Le test du registre obligera à les y
inscrire, avec leurs menaces : un formulaire de devis ouvert à tous est une
cible de choix pour le déni de service.

Ce tableau sera, à quelques ajustements près, la matrice d'autorisation du
chapitre VII.3 et la source du menu du chapitre VII.7. Il ne dit pas encore
**sur quoi** chaque acteur agit : « l'assuré peut lire un sinistre » doit
devenir « l'assuré peut lire *ses* sinistres ». C'est le travail du
domaine.

## La sécurité dès la conception

« Dès la conception » ne veut pas dire « tout avant de commencer » :
l'exemple a construit le domaine d'abord, et c'est ce domaine qui refuse
déjà une partie des attaques. Cela veut dire que la sécurité **se décide
avec le modèle**, dans les mêmes conversations et avec les mêmes mots.
Quatre principes guident la suite :

- **refuser par défaut** : une opération sans règle d'autorisation est
  fermée, pas ouverte. C'est déjà la règle du BFF pour les routes
  (chapitre VI.1) ; elle devient celle de chaque opération ;
- **le domaine décide** : la règle « l'expert missionné, et lui seul »
  vit dans le contexte Sinistres, à côté de « une seule expertise », pas
  dans une passerelle qui ignore ce qu'est une mission ;
- **l'identité est une donnée du domaine** : l'expertise devient « l'expert
  E-17 a chiffré 2 400 € », pas « quelqu'un a chiffré 2 400 € ». Elle entre
  dans la commande, dans l'événement, et dans la trace ;
- **défense en profondeur** : le menu masque, le BFF filtre, le sidecar
  vérifie le jeton, le domaine décide, le journal d'audit garde la preuve.
  Chaque couche suppose que la précédente a pu céder.

## L'architecture cible

![L'architecture cible : le navigateur ne garde qu'un cookie, le BFF garde le jeton, le service de menu est le seul à le lire, un sidecar le vérifie devant chaque service, le domaine décide, les messages sont authentifiés, chaque décision va au journal d'audit](cible.svg)

- **Le navigateur ne garde qu'un cookie de session.** Les jetons
  OpenID Connect restent côté serveur, dans le BFF ; une faille de script
  dans l'écran ne peut pas les voler (chapitre VII.2).
- **Le service de menu est le seul à lire le jeton.** Il en tire le profil
  (anonyme, assuré, gestionnaire, expert) et rend le menu permis
  (chapitre VII.7). Aucun autre code applicatif ne manipule le jeton.
- **Devant chaque service, un sidecar vérifie le jeton** : signature,
  émetteur, expiration. Il transmet au service une identité déjà vérifiée ;
  le service n'a plus qu'à la lire et à décider. Le livre retient
  **oauth2-proxy** : un seul binaire, quelques options, OpenID Connect
  connu nativement. Envoy (filtre JWT ou ext_authz) ferait le même travail
  avec une configuration bien plus longue ; un maillage comme Istio
  ajoute l'identité des services, mais suppose Kubernetes : il est étudié
  au chapitre VIII.10.
- **Le domaine décide** (chapitre VII.3), **trace** chaque décision dans un
  journal qu'on ne peut pas réécrire sans le voir (chapitre VII.4), et ne
  publie que les données nécessaires (chapitre VII.5).
- **Les messages portent l'identité de leur émetteur** et sont validés à
  l'entrée de chaque contexte : le faux ContratOuvert de la page précédente
  doit être refusé par Sinistres (chapitre VII.6).

Ce découpage a un prix : deux composants de plus par service (le sidecar,
sa configuration) et un service de menu à tenir à jour. Il a un avantage
décisif pour une équipe DDD : **le code des contextes ne contient aucune
cryptographie**. Il reçoit une identité vérifiée et parle de contrats, de
missions et de plafonds.

## Ce qu'il faut retenir du chapitre

- **Partir de ce que le domaine a à perdre** : l'argent, les données
  personnelles, les décisions, la preuve. Chaque commande a un acteur
  légitime ; la question est « et si c'était quelqu'un d'autre ? ».
- **Un registre des menaces versionné et testé** : 19 opérations, 3 flux,
  26 menaces classées par STRIDE. Une opération publiée sans entrée fait
  échouer le test : la question de sécurité est posée quand l'opération
  naît.
- **Jouer le registre sur le vrai système** : sans identité, un inconnu lit
  la liste des assurés et déclare chez un autre ; dans le réseau, il
  expertise son propre dossier et se fait virer 2 000 €.
- **Un domaine riche est déjà une défense** : ses invariants bornent la
  fraude (une expertise, le plafond, les garanties souscrites) sans rien
  savoir de l'appelant. Ce qui lui manque, c'est l'identité.
- **Sept exigences, un chapitre chacune** : l'autorisation selon le domaine
  en couvre 16 menaces sur 26 ; le menu n'en couvre aucune. Le service de
  menu est le seul à lire le jeton, un sidecar le vérifie devant chaque
  service, et le domaine décide.
