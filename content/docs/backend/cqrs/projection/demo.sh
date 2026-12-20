#!/usr/bin/env bash
# Chapitre V.6.2 : la projection du tableau de bord, sur le système complet.
#   ./demo.sh > resultats.txt
# Nécessite Go, Docker ou Podman, curl et jq. Ports 55441, 54241, 54242, 58222, 18141 à 18144.
# Les délais en millisecondes varient d'un passage à l'autre.
. "$(dirname "$0")/../../integration/systeme.sh"
demarrer
demarrer_indemnisation

IBAN="FR76 3000 6000 0112 3456 7890 189"
SURVENU=$(date -d "2 days ago" +%F)

declarer() {
  appel POST "$SINISTRES/v1/sinistres" "{\"contrat\":\"H-1042\",\"nature\":\"$1\",\"survenu_le\":\"$SURVENU\",\"iban\":\"$IBAN\"}"
  NUM=$(jq -r .numero <<<"$CORPS")
}

# tableau : le tableau de bord, en une ligne par case non vide.
tableau() {
  appel GET "$SINISTRES/v1/tableau"
  jq -r '"  événements appliqués : \(.evenements)",
    (.compteurs[] | "  \(.nature) \(.etat) : \(.nombre) dossier(s), \(.indemnites_centimes / 100) €")' <<<"$CORPS"
}

# attendre_evenements N : attend que le tableau ait appliqué N événements, et rend le délai.
attendre_evenements() {
  local d0; d0=$(ms)
  for _ in $(seq 400); do
    appel GET "$SINISTRES/v1/tableau"
    [ "$(jq -r .evenements <<<"$CORPS")" -ge "$1" ] && { echo $(( $(ms) - d0 )); return; }
    sleep 0.025
  done
  echo "jamais"
}

evenements() { appel GET "$SINISTRES/v1/tableau"; jq -r .evenements <<<"$CORPS"; }
en_attente() { sql sinistres "SELECT count(*) FROM watermill_journal"; }

appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION"
for _ in $(seq 300); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.05; done

echo "== 1. Une déclaration, lue des deux côtés"
declarer degat-des-eaux
echo "POST /v1/sinistres → $CODE $(jq -c '{numero, etat}' <<<"$CORPS")"
appel GET "$SINISTRES/v1/sinistres/$NUM"
echo "aussitôt, GET /v1/sinistres/$NUM → $CODE $(jq -c '{etat}' <<<"$CORPS")"
echo "le tableau l'a appliquée $(attendre_evenements 1) ms après la réponse de l'API :"
tableau
echo

echo "== 2. L'expertise, puis le règlement par Indemnisation"
appel POST "$SINISTRES/v1/sinistres/$NUM/expertise" '{"dommages_centimes":345000}'
echo "POST expertise → $CODE $(jq -c '{etat}' <<<"$CORPS")"
echo "trois événements de plus (expertise, règlement demandé, réglé) : appliqués en $(attendre_evenements 4) ms"
tableau
echo "le dernier événement du dossier, dans le topic sinistres (data) :"
rpk topic consume sinistres -n 4 -f '%v\n' | tail -1 | jq -c .
echo

echo "== 3. Le worker s'arrête : l'API écrit, le tableau attend"
arreter_service sinistres-worker
avant=$(evenements)
appel GET "$SINISTRES/v1/tableau"; date_avant=$(jq -r .a_jour_au <<<"$CORPS")
for n in incendie degat-des-eaux vol; do declarer "$n"; echo "POST /v1/sinistres ($n) → $CODE $(jq -c '{numero, etat}' <<<"$CORPS")"; done
sleep 1
appel GET "$SINISTRES/v1/tableau"
echo "1 s plus tard, GET /v1/tableau → $CODE ; événements appliqués : $(jq -r .evenements <<<"$CORPS") (avant : $avant) ; à jour au : inchangé ($([ "$(jq -r .a_jour_au <<<"$CORPS")" = "$date_avant" ] && echo oui || echo non))"
echo "événements en attente dans l'outbox du journal : $(en_attente)"
d0=$(ms)
lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
pret "$WORKER" || exit 1
attendre_evenements $(( avant + 4 )) >/dev/null # 4 événements : le vol est déclaré, puis refusé
echo "worker redémarré : le tableau a rattrapé en $(( $(ms) - d0 )) ms, démarrage compris ; outbox du journal : $(en_attente)"
tableau
echo

echo "== 4. Le groupe tableau relit le journal depuis le début"
arreter_service sinistres-worker
avant=$(evenements)
rpk group seek tableau --to start >/dev/null
echo "à relire : $(rpk group describe tableau | awk '/^TOTAL-LAG/ {print $2}') événements (le décalage du groupe)"
lancer sinistres-worker sinistres-worker 127.0.0.1:18143 sinistres
pret "$WORKER" || exit 1
for _ in $(seq 200); do [ "$(rpk group describe tableau | awk '/^TOTAL-LAG/ {print $2}')" = 0 ] && break; sleep 0.05; done
echo "relus : décalage $(rpk group describe tableau | awk '/^TOTAL-LAG/ {print $2}') ; événements appliqués : $(evenements) (avant : $avant) : chacun était déjà appliqué, d'après son rang"
tableau
arreter
