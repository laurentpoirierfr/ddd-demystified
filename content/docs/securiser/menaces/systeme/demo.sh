#!/usr/bin/env bash
# Chapitre VII.1.2 : le système des parties V et VI, tel qu'il est, devant
# les menaces du registre. Aucune identité nulle part : ce que peut faire
# quelqu'un sur Internet (par le BFF), puis quelqu'un dans le réseau de la
# compagnie (en appelant les services et les flux). Et ce que le domaine
# refuse déjà, sans rien savoir de l'appelant.
#   ./demo.sh > resultats.txt
# Nécessite Go, curl, jq, et Docker ou Podman.
. "$(dirname "$0")/../../../backend/integration/systeme.sh"
demarrer || exit 1
demarrer_indemnisation
demarrer_bff espace-assure 127.0.0.1:18145
AUTRE='{"numero":"H-2077","assure":{"nom":"Paul Durand","courriel":"durand@example.com"},
  "bien":{"adresse":"3 place du Marché, Nantes","valeur_centimes":25000000},"effet":"2026-02-01",
  "garanties":[{"nature":"incendie","franchise":{"fixe_centimes":30000},"plafond_centimes":12000000},
    {"nature":"catastrophe-naturelle","franchise":{"pourcent":10,"min_centimes":38000,"max_centimes":150000},"plafond_centimes":12000000}]}'
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
appel POST "$CONTRATS/v1/contrats" "$AUTRE" >/dev/null
for c in H-1042 H-2077; do
  for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/$c"; [ "$CODE" = 200 ] && break; sleep 0.1; done
done
FRAUDEUR="FR28 3000 4000 0312 3456 7890 15"
# attendre_etat DOSSIER ÉTAT : attend que la saga amène le dossier à cet état.
attendre_etat() {
  for _ in $(seq 100); do
    appel GET "$SINISTRES/v1/sinistres/$1"
    [ "$(echo "$CORPS" | jq -r .etat)" = "$2" ] && return 0
    sleep 0.1
  done
  return 1
}

echo "== Depuis Internet, par le BFF, sans être connecté"
appel GET "$ESPACE/api/contrats"
echo "  lister les contrats           : $CODE, $(echo "$CORPS" | jq -r '[.contrats[] | "\(.assure.nom) <\(.assure.courriel)>"] | join(", ")')"
appel GET "$ESPACE/api/espace/H-2077"
echo "  l'espace de M. Durand         : $CODE, $(echo "$CORPS" | jq -r '.contrat | "\(.titulaire), \(.adresse)"')"
appel POST "$ESPACE/api/espace/H-1042/sinistres" \
  "{\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$FRAUDEUR\"}"
FRAUDE=$(echo "$CORPS" | jq -r .numero)
echo "  déclarer chez Mme Martin, avec son propre IBAN : $CODE, $FRAUDE $(echo "$CORPS" | jq -r .etat)"

echo
echo "== Depuis le réseau de la compagnie, en appelant les services"
appel POST "$SINISTRES/v1/sinistres/$FRAUDE/expertise" '{"dommages_centimes":100000000}'
echo "  expertiser soi-même le dossier, 1 000 000 € de dommages : $CODE"
attendre_etat "$FRAUDE" regle
echo "  le dossier $FRAUDE : $(echo "$CORPS" | jq -r '"\(.etat), indemnité \(.indemnite_centimes / 100) €, IBAN \(.iban)"')"
echo "  le virement, chez Indemnisation : $(sql indemnisation "SELECT montant / 100 || ' € vers ' || iban || ', ' || statut FROM reglements WHERE sinistre = '$FRAUDE'")"
docker exec -i "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" topic produce contrats -k H-6666 \
  -H ce_specversion:1.0 -H ce_id:faux-1 -H ce_type:contrat.souscrit.v1 -H ce_source:assurance/contrats \
  -H ce_subject:H-6666 -H content-type:application/json >/dev/null <<'JSON'
{"contrat":"H-6666","assure":{"courriel":"x@example.com"},"bien":{"adresse":"nulle part"},"effet":"2026-01-01","garanties":[{"nature":"vol","franchise":{"fixe_centimes":0},"plafond_centimes":5000000},{"nature":"incendie","franchise":{"fixe_centimes":0},"plafond_centimes":5000000}],"le":"2026-01-01T00:00:00Z"}
JSON
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-6666"; [ "$CODE" = 200 ] && break; sleep 0.1; done
echo "  publier un faux ContratOuvert sur le journal contrats : couverture H-6666 chez Sinistres : $CODE"
appel GET "$CONTRATS/v1/contrats/H-6666"
echo "      chez Contrats, le contrat H-6666 : $CODE"
appel POST "$SINISTRES/v1/sinistres" \
  "{\"contrat\":\"H-6666\",\"nature\":\"vol\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$FRAUDEUR\"}"
echo "      un vol déclaré sur H-6666 : $CODE $(echo "$CORPS" | jq -r '"\(.numero) \(.etat)"')"

echo
echo "== Ce que le domaine refuse déjà, sans savoir qui appelle"
appel POST "$SINISTRES/v1/sinistres" \
  '{"contrat":"H-1042","nature":"incendie","survenu_le":"2026-04-02","iban":"FR76 3000 6000 0112 3456 7890 189"}'
LEGITIME=$(echo "$CORPS" | jq -r .numero)
appel PUT "$SINISTRES/v1/sinistres/$LEGITIME/coordonnees" "{\"iban\":\"$FRAUDEUR\"}"
echo "  remplacer l'IBAN d'un dossier en expertise : $CODE $(echo "$CORPS" | jq -r .detail)"
appel POST "$SINISTRES/v1/sinistres/$FRAUDE/expertise" '{"dommages_centimes":100000000}'
echo "  expertiser une seconde fois un dossier réglé : $CODE $(echo "$CORPS" | jq -r .detail)"
appel POST "$ESPACE/api/espace/H-2077/sinistres" \
  "{\"nature\":\"vol\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$FRAUDEUR\"}"
echo "  un vol chez M. Durand, qui n'a pas la garantie : $CODE $(echo "$CORPS" | jq -r '"\(.etat) : \(.motif)"')"
