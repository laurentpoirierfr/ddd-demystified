# Les attaques du chapitre VII.6, sourcées après systeme.sh et
# preparer_autorisation. Chacune affiche ce qu'elle obtient.
ATTAQUANT_IBAN="FR86 1111 2222 3333 4444 5555 666"
NOUVEL_IBAN="FR76 3000 6000 0112 3456 7890 189"

# attaque_directe : appeler l'API Contrats sans passer par son sidecar, en
# posant soi-même les en-têtes d'identité de Mme Garnier.
attaque_directe() {
  local code
  code=$(curl -s -o "$BIN/corps" -w '%{http_code}' -X PUT "$CONTRATS/v1/contrats/H-1042/garanties/incendie/plafond" \
    -H 'Content-Type: application/json' -H 'X-Forwarded-User: inconnu' -H 'X-Forwarded-Preferred-Username: garnier' \
    -H 'X-Forwarded-Email: garnier@example.com' -H 'X-Forwarded-Groups: gestionnaire-senior,gestionnaire' \
    -d '{"plafond_centimes":25000000}')
  echo "  PUT direct sur contrats-api, en-têtes de Mme Garnier : $code"
  journal_audit contrats -objet H-1042 | tail -1 | sed 's/^/  audit : /'
}

# attaque_contrat : publier dans le topic contrats un contrat qui n'existe
# pas, H-6666, dont M. Durand serait l'assuré ; puis déclarer dessus.
attaque_contrat() {
  local corps='{"contrat":"H-6666","assure":{"nom":"Paul Durand","courriel":"durand@example.com"},"bien":{"adresse":"3 place du Marché, Nantes","valeur_centimes":90000000},"effet":"2026-01-01","garanties":[{"nature":"incendie","franchise":{"fixe_centimes":0},"plafond_centimes":90000000}],"le":"2026-01-01T00:00:00Z"}'
  # rpk lit le message sur son entrée : docker exec -i.
  echo "$corps" | docker exec -i "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" topic produce contrats -k H-6666 -H ce_specversion:1.0 -H ce_id:faux-1 \
    -H ce_type:contrat.souscrit.v1 -H ce_source:assurance/contrats -H ce_subject:H-6666 \
    -H ce_time:2026-01-01T00:00:00Z -H content-type:application/json >/dev/null 2>&1
  echo "  publié dans contrats : contrat.souscrit.v1 de H-6666, au nom de M. Durand"
  for _ in $(seq 50); do en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-6666"; [ "$CODE" != 404 ] && break; sleep 0.2; done
  echo "  couverture H-6666 dans Sinistres : $CODE$([ "$CODE" = 200 ] && echo "$CORPS" | jq -r '", incendie plafonné à \(.garanties[0].plafond_centimes / 100) €"')"
  en durand POST "$SIDECAR_SINISTRES/v1/sinistres" "{\"contrat\":\"H-6666\",\"nature\":\"incendie\",\"survenu_le\":\"2026-03-01\",\"iban\":\"$ATTAQUANT_IBAN\"}"
  echo "  M. Durand déclare un incendie sur H-6666 : $CODE$([ "$CODE" = 201 ] && echo "$CORPS" | jq -r '", dossier \(.numero)"')"
}

# ecouter : un abonné de plus sur les commandes pour Indemnisation, lancé en
# tâche de fond ; entendu : ce qu'il a lu.
ecouter() {
  docker rm -f ddd-v7-ecoute >/dev/null 2>&1
  docker run -d --name ddd-v7-ecoute --network host "$NATS_BOX" nats \
    -s "nats://${NATS_IDENTITE:+$NATS_IDENTITE@}127.0.0.1:$NATS_PORT" sub 'indemnisation.>' >/dev/null
  sleep 1
}
entendu() {
  local journal
  journal=$(docker logs ddd-v7-ecoute 2>&1)
  grep '^{' <<<"$journal" | jq -r '"  lu : \(.demande), \(.montant_centimes / 100) € sur \(.iban)"'
  grep -iE 'error|authoriz|permission' <<<"$journal" | sed 's/^/  /'
  docker rm -f ddd-v7-ecoute >/dev/null 2>&1
}

# regler_un_dossier : le parcours d'un dossier de Mme Martin jusqu'au
# règlement, par les sidecars.
regler_un_dossier() {
  en martin POST "$SIDECAR_SINISTRES/v1/sinistres" "{\"contrat\":\"H-1042\",\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$NOUVEL_IBAN\"}"
  D=$(echo "$CORPS" | jq -r .numero)
  en lefebvre POST "$SIDECAR_SINISTRES/v1/sinistres/$D/mission" '{"expert":"roussel"}'
  en roussel POST "$SIDECAR_SINISTRES/v1/sinistres/$D/expertise" '{"dommages_centimes":345000}'
  etat_attendu "$SIDECAR_SINISTRES/v1/sinistres/$D" regle || exit 1
  echo "  dossier $D de Mme Martin : réglé"
}

# attaque_virement : publier soi-même une demande de règlement.
attaque_virement() {
  nats_box pub indemnisation.regler \
    "{\"demande\":\"S-999999/R1\",\"sinistre\":\"S-999999\",\"contrat\":\"H-1042\",\"montant_centimes\":5000000,\"iban\":\"$ATTAQUANT_IBAN\"}" 2>&1 |
    grep -iE 'error|authoriz|permission' | grep -v Unexpected | sed 's/^/  /'
  sleep 2
  echo "  règlements de S-999999 dans Indemnisation : $(sql indemnisation "SELECT coalesce(string_agg(statut || ' ' || montant / 100 || ' € sur ' || iban, ', '), 'aucun') FROM reglements WHERE sinistre = 'S-999999'")"
}

# vrai_evenement CONTRAT : la souscription du contrat, telle que Contrats
# l'a publiée (le topic a trois partitions : on la cherche dans toutes).
vrai_evenement() {
  docker exec "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" topic consume contrats -o start -o :end 2>/dev/null |
    jq -c --arg c "$1" 'select(.key == $c and any(.headers[]; .key == "ce_type" and .value == "contrat.souscrit.v1"))' | head -1
}

# attaque_copie : reprendre un vrai événement signé de Contrats (la
# souscription de H-1042), et le republier modifié : un autre numéro, et
# M. Durand pour assuré. La signature d'origine l'accompagne.
attaque_copie() {
  local vrai args corps
  vrai=$(vrai_evenement H-1042)
  args=$(jq -r '.headers[] | select(.key | IN("ce_id", "ce_subject", "_watermill_message_uuid") | not) | "-H", "\(.key):\(.value)"' <<<"$vrai")
  corps=$(jq -c '.value | fromjson | .contrat = "H-7777" | .assure.courriel = "durand@example.com"' <<<"$vrai")
  # shellcheck disable=SC2086
  echo "$corps" | docker exec -i "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" topic produce contrats -k H-7777 \
    -H ce_id:copie-1 -H _watermill_message_uuid:copie-1 -H ce_subject:H-7777 $(tr '\n' ' ' <<<"$args") >/dev/null 2>&1
  echo "  republié : la souscription signée de H-1042, devenue H-7777 au nom de M. Durand"
  sleep 3
  en lefebvre GET "$SIDECAR_SINISTRES/v1/couvertures/H-7777"
  echo "  couverture H-7777 dans Sinistres : $CODE"
}

# dlq : ce que la DLQ des couvertures a reçu, et pourquoi.
dlq() {
  docker exec "$RP" rpk -X "brokers=127.0.0.1:$RP_PORT" topic consume dlq.couvertures -o start -o :end 2>/dev/null |
    jq -r '(.headers | map({(.key): .value}) | add) as $h | "  \($h.ce_subject) : \($h.reason_poisoned | sub("^.*permanent failure: "; ""))"'
}
