#!/usr/bin/env bash
# VIII.4.2 : les bus fermés. Redpanda exige un compte (SASL SCRAM) et
# applique les ACL de chacun ; NATS donne à chaque service ses sujets et ses
# flux. Puis un sinistre passe de la déclaration au règlement : les services,
# eux, ont tout ce qu'il leur faut.
set -uo pipefail
source "$(dirname "$0")/../../cluster.sh"
installer >/dev/null || exit 1
COMPTES="$MANIFESTES/overlays/minikube/secrets/redpanda-comptes.env"
mdp() { sed -n "s/^$1=//p" "$COMPTES"; }
# rpk COMPTE LIBELLÉ COMMANDE : la commande rpk, dans le pod du broker, avec
# ce compte (aucun : sans authentification) ; la première ligne utile.
rpk() {
  local u=$1 l=$2 c=$3 p="" auth="" r
  if [ "$u" != aucun ]; then
    p=$(mdp "MDP_${u^^}")
    auth=' -X user=$U -X pass=$P -X sasl.mechanism=SCRAM-SHA-256'
  fi
  r=$("${KA[@]}" exec redpanda-0 -c redpanda -- env U="$u" P="$p" timeout 10 \
    sh -c "$c -X brokers=localhost:9092$auth" 2>&1 | grep -v '^command terminated\|^TOPIC \|^NAME ' | head -1)
  r=${r#unable to produce record: }; r=${r#unable to check topic existence: }; r=${r#unable to list topics: }
  r=${r#contrats  }
  case $r in
    *"broker closed the connection"*) r="refusé : le broker ferme la connexion (SASL exigé)" ;;
    TOPIC_AUTHORIZATION_FAILED*) r="refusé : TOPIC_AUTHORIZATION_FAILED" ;;
  esac
  ligne "$l" "$(echo "$r" | sed -E 's/: Not authorized to access topics: \[Topic authorization failed.\]//; s/ which happens when.*//' | cut -c1-90)"
}

echo "== Redpanda"
rpk aucun "sans compte, lister les topics" "rpk topic list"
rpk sinistres "Sinistres lit le topic contrats" "rpk topic consume contrats -n 1 -o start -f 'permis\n'"
rpk sinistres "Sinistres écrit dans contrats" "echo faux | rpk topic produce contrats"
rpk sinistres "Sinistres supprime contrats" "rpk topic delete contrats"
rpk contrats "Contrats lit le topic sinistres" "rpk topic consume sinistres -n 1 -o start -f 'permis\n'"
ligne "ACL en place" "$("${KA[@]}" exec redpanda-0 -c redpanda -- env P="$(mdp MDP_ADMIN)" sh -c \
  'rpk security acl list -X brokers=localhost:9092 -X user=admin -X pass=$P -X sasl.mechanism=SCRAM-SHA-256' | grep -c '^User:')"

echo
echo "== NATS, avec le compte de Sinistres"
# Le client nats, dans un conteneur éphémère d'un pod de Sinistres : son
# réseau, et son adresse NATS (avec le mot de passe) par son Secret.
depuis sinistres-worker docker.io/natsio/nats-box:0.18.1 '
sleep 1
essai() { l=$1; shift; r=$(timeout 5 "$@" 2>&1 | grep -o "Authorization Violation\|Permissions Violation for [A-Za-z]* to \"[^\"]*\"" | head -1); echo "$l|${r:-permis}"; }
essai "sans compte, lister les flux" nats --server nats://nats:4222 stream ls
essai "lister les flux" nats --server "$MESSAGING_NATS_URL" stream ls
essai "lire la file d'\''Indemnisation" nats --server "$MESSAGING_NATS_URL" consumer next INDEMNISATION indemnisation --no-ack
essai "écouter indemnisation.>" nats --server "$MESSAGING_NATS_URL" sub "indemnisation.>" --count 1
essai "supprimer son flux SINISTRES" nats --server "$MESSAGING_NATS_URL" stream rm SINISTRES -f
' "$(secret_de sinistres-worker)" | grep -v '^Terminated' |
  sed 's/Permissions Violation for Publish to/refusé : publier sur/; s/Permissions Violation for Subscription to/refusé : s'"'"'abonner à/; s/|Authorization Violation/|refusé : Authorization Violation/' | tableau

echo
echo "== Un sinistre, de la déclaration au règlement"
# L'API Sinistres par son port 8080, depuis le poste (port-forward : un geste
# d'administrateur, qui passe par l'API de Kubernetes et non par le réseau
# des pods) ; l'identité, que le sidecar aurait posée, est donnée à la main.
"${KA[@]}" port-forward deploy/sinistres-api 18301:8080 >/dev/null 2>&1 &
PFS=$!
trap 'kill $PFS 2>/dev/null' EXIT
sleep 3
S=http://127.0.0.1:18301
en() { local u=$1 m=$2 g=$3; shift 3; curl -s -H "X-Forwarded-User: $u" -H "X-Forwarded-Preferred-Username: $u" \
  -H "X-Forwarded-Email: $m" -H "X-Forwarded-Groups: $g" -H 'Content-Type: application/json' "$@"; }
COURRIEL=martin@example.com
N=$(en martin "$COURRIEL" assure "$S/v1/sinistres" -d '{"contrat":"H-1042","nature":"incendie","survenu_le":"2026-12-20","iban":"FR7630006000011234567890189"}' | jq -r .numero)
ligne "déclaré par Mme Martin" "$N"
en dupont d@assurance.example gestionnaire "$S/v1/sinistres/$N/mission" -d '{"expert":"roussel"}' >/dev/null
r=$(en roussel r@assurance.example expert "$S/v1/sinistres/$N/expertise" -d '{"dommages_centimes":345000}')
ligne "expertisé" "$(jq -r '"\(.etat), indemnité \(.indemnite_centimes / 100) €"' <<<"$r")"
for _ in $(seq 60); do
  e=$(en dupont d@assurance.example gestionnaire "$S/v1/sinistres/$N" | jq -r .etat)
  [ "$e" = regle ] && break
  sleep 1
done
ligne "après Indemnisation, par NATS" "$e"
