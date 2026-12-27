#!/usr/bin/env bash
# Chapitre V.10.3 : Contrats vérifie ses messages contre les attentes de
# ses consommateurs. ./demo.sh > resultats.txt
# Nécessite Go et rsync ; aucun conteneur. Travaille sur une copie jetable.
source "$(dirname "$0")/../copie.sh"
P=contrats/internal/adapters/messaging
S=sinistres/internal/adapters/messaging
verifier() { resultat contrats ./internal/adapters/messaging 'TestLesAttentesDesConsommateurs$' | grep -v ' : [0-9]* champs lus\| : nom inconnu'; }

echo "== le code tel qu'il est : chaque événement publié, confronté aux attentes"
essai contrats ./internal/adapters/messaging 'TestLesAttentesDesConsommateurs$'
echo
echo "== 1. Contrats renomme nouveau_centimes en plafond_centimes"
changer $P/events.go 's/`json:"nouveau_centimes"`/`json:"plafond_centimes"`/'
verifier
retablir $P/events.go
echo
echo "== 2. Contrats cesse de publier ancien_centimes et la valeur du bien"
changer $P/events.go 's/`json:"ancien_centimes"`/`json:"-"`/; s/`json:"valeur_centimes"`/`json:"-"`/'
verifier
retablir $P/events.go
echo
echo "== 3. Contrats publie contrat.souscrit en v3"
changer contrats/internal/domain/contrat/evenements.go 's/"contrat.souscrit.v2"/"contrat.souscrit.v3"/'
verifier
retablir contrats/internal/domain/contrat/evenements.go
echo
echo "== 4. Sinistres se met à lire le téléphone de l'assuré"
changer $S/events.go 's/^(\t\tCourriel string `json:"courriel"`)$/\1\n\t\tTelephone string `json:"telephone"`/'
(cd "$SINISTRES" && UPDATE_ATTENTES=1 go test -count=1 -run 'TestLesAttentesSontAJour$' ./internal/adapters/messaging >/dev/null)
echo "  ses attentes régénérées, Contrats vérifie :"
verifier
retablir $S/events.go sinistres/api/attentes-contrats.json
echo
echo "== 5. Contrats ajoute un événement, sans l'échantillon qui le vérifierait"
E=contrats/internal/domain/contrat/evenements.go
printf '%s\n' '' 'type ContratRenouvele struct{ Contrat Numero }' '' \
  'func (ContratRenouvele) Type() string       { return "contrat.renouvele.v1" }' \
  'func (e ContratRenouvele) Concerne() Numero { return e.Contrat }' >> "$COPIE/exemples/$E"
diff -u "$RACINE/exemples/$E" "$COPIE/exemples/$E" | grep -E '^\+[^+]' | sed 's/^/    /'
verifier
true
