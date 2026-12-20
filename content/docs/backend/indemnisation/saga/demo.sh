#!/usr/bin/env bash
# Chapitre V.5.1 : la saga d'indemnisation, de la déclaration au règlement, sur le système complet.
#   ./demo.sh > resultats.txt
# Nécessite Go, Docker ou Podman, curl et jq. Ports 55441, 54241, 54242, 58222, 18141 à 18144.
# Les délais en millisecondes varient d'un passage à l'autre.
. "$(dirname "$0")/../../integration/systeme.sh"
demarrer
demarrer_indemnisation

IBAN="FR76 3000 6000 0112 3456 7890 189"
SURVENU=$(date -d "2 days ago" +%F) # le sinistre est survenu avant-hier

# declarer NATURE IBAN : déclare un sinistre de H-1042 survenu avant-hier ; garde son numéro dans $NUM.
declarer() {
  appel POST "$SINISTRES/v1/sinistres" "{\"contrat\":\"H-1042\",\"nature\":\"$1\",\"survenu_le\":\"$SURVENU\",\"iban\":\"$2\"}"
  NUM=$(jq -r .numero <<<"$CORPS")
}

# attendre_etat NUM ÉTAT : attend que le sinistre atteigne cet état, et rend le délai.
attendre_etat() {
  local d0; d0=$(ms)
  for _ in $(seq 300); do
    appel GET "$SINISTRES/v1/sinistres/$1"
    [ "$(jq -r .etat <<<"$CORPS")" = "$2" ] && { echo $(( $(ms) - d0 )); return; }
    sleep 0.05
  done
  echo "jamais"
}

# historique NUM : relit le sinistre et affiche son historique.
historique() { appel GET "$SINISTRES/v1/sinistres/$1"; jq -r '.historique[] | "  " + .quoi' <<<"$CORPS"; }

appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION"
for _ in $(seq 300); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.05; done

echo "== 1. Mme Martin déclare un dégât des eaux"
declarer degat-des-eaux "$IBAN"
echo "POST /v1/sinistres → $CODE $(jq -c '{numero, etat, iban}' <<<"$CORPS")"
echo "échéances posées :"
sql sinistres "SELECT '  ' || type || ' le ' || to_char(due_le, 'DD/MM/YYYY') FROM echeances WHERE sinistre = '$NUM' ORDER BY due_le"
echo

echo "== 2. L'expert chiffre les dommages à 3 450 € ; Sinistres demande le règlement à Indemnisation"
appel POST "$SINISTRES/v1/sinistres/$NUM/expertise" '{"dommages_centimes":345000}'
echo "POST expertise → $CODE $(jq -c '{etat, indemnite_centimes}' <<<"$CORPS")"
d=$(attendre_etat "$NUM" regle)
echo "réglé $d ms après la réponse de l'API"
historique "$NUM"
echo

echo "== 3. Un vol, que le contrat ne couvre pas"
declarer vol "$IBAN"
echo "POST /v1/sinistres → $CODE $(jq -c '{numero, etat, motif}' <<<"$CORPS")"
echo

echo "== 4. Le compte de l'assuré est clos : la banque rejette le virement"
declarer degat-des-eaux "$COMPTE_CLOS"
appel POST "$SINISTRES/v1/sinistres/$NUM/expertise" '{"dommages_centimes":120000}'
attendre_etat "$NUM" coordonnees_a_rectifier >/dev/null
echo "après le rejet : $(jq -c '{etat, motif}' <<<"$CORPS")"
appel PUT "$SINISTRES/v1/sinistres/$NUM/coordonnees" "{\"iban\":\"$IBAN\"}"
echo "PUT coordonnees → $CODE $(jq -c '{etat}' <<<"$CORPS")"
attendre_etat "$NUM" regle >/dev/null
historique "$NUM"
echo

echo "== 5. Indemnisation s'arrête ; la commande attend dans sa file"
arreter_service indemnisation
declarer degat-des-eaux "$IBAN"
appel POST "$SINISTRES/v1/sinistres/$NUM/expertise" '{"dommages_centimes":80000}'
sleep 2
appel GET "$SINISTRES/v1/sinistres/$NUM"
echo "2 s plus tard : $(jq -c '{numero, etat}' <<<"$CORPS") ; messages dans le stream INDEMNISATION : $(stream INDEMNISATION)"
d0=$(ms)
demarrer_indemnisation
attendre_etat "$NUM" regle >/dev/null
echo "Indemnisation redémarrée : réglé $(( $(ms) - d0 )) ms après le redémarrage ; messages dans le stream INDEMNISATION : $(stream INDEMNISATION)"
echo

echo "== 6. Ce qu'Indemnisation a payé"
curl -s "$INDEMNISATION/v1/reglements" | jq -r '.[] | "  \(.demande)  \(.statut | . + " " * (9 - length))  \(.montant_centimes / 100) €  (reçue \(.demandes) fois)"'
echo

echo "== 7. Messagerie et journal, après coup"
echo "commandes restées dans le stream INDEMNISATION : $(stream INDEMNISATION)"
echo "réponses restées dans le stream SINISTRES      : $(stream SINISTRES)"
echo "événements gardés dans le journal contrats     : $(rpk topic describe contrats -p | awk '$1 ~ /^[0-9]+$/ {s += $NF} END {print s}')"
