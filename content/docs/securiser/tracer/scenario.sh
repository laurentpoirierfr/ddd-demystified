# Le scénario des démonstrations du chapitre VII.4, sourcé par chacune :
# le système du chapitre VII.3, puis les gestes de ses pages 2 et 3, jusqu'au
# règlement du dossier S-000001. Rien n'est affiché.
. "$(dirname "${BASH_SOURCE[0]}")/../../backend/integration/systeme.sh"
preparer_autorisation
C=$SIDECAR_CONTRATS/v1/contrats
S=$SIDECAR_SINISTRES/v1/sinistres
NOUVEL_IBAN="FR76 3000 6000 0112 3456 7890 189"
# Le plafond : M. Lefebvre au-delà de sa délégation, Mme Garnier, puis
# M. Lefebvre qui le ramène.
en lefebvre PUT "$C/H-1042/garanties/incendie/plafond" '{"plafond_centimes":20000000}'
en garnier PUT "$C/H-1042/garanties/incendie/plafond" '{"plafond_centimes":20000000}'
en lefebvre PUT "$C/H-1042/garanties/incendie/plafond" '{"plafond_centimes":18000000}'
# Le dossier : déclaré avec l'IBAN d'un compte clos, regardé par M. Durand,
# confié à M. Roussel, que Mme Martin tente de devancer.
en martin POST "$S" "{\"contrat\":\"H-1042\",\"nature\":\"degat-des-eaux\",\"survenu_le\":\"2026-04-02\",\"iban\":\"$COMPTE_CLOS\"}"
D=$(echo "$CORPS" | jq -r .numero)
en durand GET "$S/$D"
en lefebvre POST "$S/$D/mission" '{"expert":"roussel"}'
en martin POST "$S/$D/expertise" '{"dommages_centimes":100000000}'
en roussel POST "$S/$D/expertise" '{"dommages_centimes":345000}'
etat_attendu "$S/$D" coordonnees_a_rectifier || exit 1
# Le nouvel IBAN : M. Lefebvre ne peut pas, Mme Martin si (son jeton, par le
# sidecar : la confirmation d'identité du BFF est l'affaire de VII.3.3).
en lefebvre PUT "$S/$D/coordonnees" "{\"iban\":\"$NOUVEL_IBAN\"}"
en martin PUT "$S/$D/coordonnees" "{\"iban\":\"$NOUVEL_IBAN\"}"
etat_attendu "$S/$D" regle || exit 1
