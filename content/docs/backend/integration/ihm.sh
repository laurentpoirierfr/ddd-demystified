#!/usr/bin/env bash
# Tout le système, avec l'espace assuré, pour le parcourir dans un navigateur
# (make ihm) : Contrats, Sinistres, Indemnisation, le BFF, et le contrat
# H-1042 de Mme Martin. Ctrl-C arrête tout.
. "$(dirname "$0")/systeme.sh"
demarrer || exit 1
demarrer_indemnisation
demarrer_bff espace-assure 127.0.0.1:18145
appel POST "$CONTRATS/v1/contrats" "$SOUSCRIPTION" >/dev/null
for _ in $(seq 100); do appel GET "$SINISTRES/v1/couvertures/H-1042"; [ "$CODE" = 200 ] && break; sleep 0.1; done
cat <<FIN

L'espace assuré : $ESPACE/contrats/H-1042

Les gestes qui ne sont pas ceux de l'assuré, pour voir l'écran suivre :
  l'expert chiffre les dommages du sinistre S-000001 :
    curl -X POST $SINISTRES/v1/sinistres/S-000001/expertise -H 'Content-Type: application/json' -d '{"dommages_centimes":200000}'
  un IBAN de compte clos, pour un virement rejeté : $COMPTE_CLOS

Ctrl-C pour tout arrêter.
FIN
while :; do sleep 3600; done
