#!/usr/bin/env bash
# Chapitre V.10.1 : un changement de Contrats que les tests de chaque côté
# laissent passer. ./demo.sh > resultats.txt
# Nécessite Go et rsync ; aucun conteneur. Travaille sur une copie jetable.
source "$(dirname "$0")/../copie.sh"
P=contrats/internal/adapters/messaging

echo "== le changement, dans Contrats : nouveau_centimes devient plafond_centimes"
changer $P/events.go 's/`json:"nouveau_centimes"`/`json:"plafond_centimes"`/'
echo "  et le test de Contrats qui fige le message, mis à jour par le développeur :"
changer $P/events_test.go 's/"nouveau_centimes":500000/"plafond_centimes":500000/'
echo
echo "== les tests de Contrats d'avant ce chapitre"
resultat contrats ./internal/adapters/messaging 'TestTopic|TestEncodeDecode|TestV1EtV2|TestDecodeInconnu'
echo
echo "== les tests de Sinistres sur son décodeur"
resultat sinistres ./internal/adapters/messaging 'TestDecode'
echo
echo "== ce que Sinistres lit des messages que Contrats publie désormais"
ECH="$COPIE/echantillons"; mkdir -p "$ECH"
(cd "$CONTRATS" && ECHANTILLONS="$ECH" go test -count=1 -run 'TestEchantillons$' ./internal/adapters/messaging >/dev/null)
echo "  le message :"
jq -c .donnees "$ECH/contrat.plafond-modifie.v1.json" | sed 's/^/    /'
echo "  le fait qu'en tire Sinistres :"
ECHANTILLONS="$ECH" essai sinistres ./internal/adapters/messaging 'TestLireLesEchantillons$' \
  | grep 'plafond-modifie' | sed -E 's/ Le:[^}]*\}/}/'
