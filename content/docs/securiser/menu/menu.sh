# Les gestes communs aux démonstrations du chapitre VII.7 (le menu selon
# l'utilisateur), à sourcer après systeme.sh.

# menu_de PERSONNE [JETON] : le menu de l'espace selon le service du menu,
# sur une ligne : les profils, puis les libellés. Sans personne ni jeton :
# l'anonyme. CODE garde le statut.
menu_de() {
  local qui=$1 j=${2:-} auth=()
  [ -n "$qui" ] && [ -z "$j" ] && j=$(jeton "$qui")
  [ -n "$j" ] && auth=(-H "Authorization: Bearer $j")
  CORPS=$(curl -s -w '\n%{http_code}' "${auth[@]}" "$MENU/v1/menu/espace")
  CODE=${CORPS##*$'\n'}
  CORPS=${CORPS%$'\n'*}
  if [ "$CODE" = 200 ]; then
    echo "$CORPS" | jq -r '"\(.profils | join(",")) → \([.entrees[].libelle] | join(" · "))"'
  else
    echo "$CODE $(echo "$CORPS" | jq -r .detail)"
  fi
}

# falsifier JETON ROLE : le même jeton, son contenu réécrit pour porter ce
# rôle, la signature d'origine gardée.
falsifier() {
  local entete contenu signature
  IFS=. read -r entete contenu signature <<<"$1"
  contenu=$(revendications "$1" | jq -c --arg r "$2" '.groups = [$r]' | base64 -w0 | tr '+/' '-_' | tr -d '=')
  echo "$entete.$contenu.$signature"
}

# col TEXTE LARGEUR : le texte, complété d'espaces jusqu'à la largeur, comptée
# en caractères (printf compte des octets : « données » en ferait un de trop).
col() { printf '%s%*s' "$1" $(($2 - ${#1})) ''; }
