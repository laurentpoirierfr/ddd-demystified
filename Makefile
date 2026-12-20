# Raccourcis d'un livre au style « Basic Knowledge » (skill livre-technique).
# Copier à la racine du livre (là où est hugo.yaml) ; ajouter en bas les cibles
# propres au livre (labo, démonstrations…), avec un commentaire « ## » pour l'aide.
# `make` ou `make help` affiche la liste des cibles.

LIVRE      ?= $(notdir $(CURDIR))
SKILL      ?= $(HOME)/Projects/skills/livre-technique
PORT       ?= 1313
# Version d'une release : make release V=0.2.0 T="Chapitre II.3 Le Pod"
V          ?=
T          ?=

# Testcontainers sans Docker : viser le socket de Podman s'il existe
# (systemctl --user enable --now podman.socket).
ifeq ($(origin DOCKER_HOST),undefined)
  ifneq ($(wildcard $(XDG_RUNTIME_DIR)/podman/podman.sock),)
    export DOCKER_HOST := unix://$(XDG_RUNTIME_DIR)/podman/podman.sock
  endif
endif

.DEFAULT_GOAL := help
.PHONY: help serve site verifie pdf schema exemples release nettoie ihm

help: ## Affiche cette aide
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

serve: ## Prévisualise le livre avec rechargement à chaud (http://localhost:1313/<livre>/)
	hugo server --port $(PORT) --renderToMemory

site: ## Construit le site dans public/
	hugo --gc --minify

verifie: ## Vérifie le livre : construction, liens, numérotation, licence, exemples, historique
	$(SKILL)/verifie.sh

pdf: site ## Construit le livre PDF dans public/<livre>.pdf (Docker ou Podman)
	pdf/construit.sh public/$(LIVRE).pdf

schema: ## Capture un schéma SVG en PNG pour le relire : make schema F=chemin/schema.svg
	@test -n "$(F)" || { echo "usage : make schema F=chemin/du/schema.svg"; exit 1; }
	$(SKILL)/capture.sh $(F)
	$(SKILL)/capture.sh --sombre $(F)

exemples: ## Formate, analyse et teste les exemples Go (go.work)
	@for m in $$(go work edit -json 2>/dev/null | python3 -c 'import json,sys; print(" ".join(u["DiskPath"] for u in json.load(sys.stdin).get("Use") or []))'); do \
		echo "== $$m"; \
		test -z "$$(gofmt -l $$m)" || { gofmt -l $$m; exit 1; }; \
		(cd $$m && go vet ./... && go test -count=1 ./...) || exit 1; \
	done

release: verifie ## Publie une version : make release V=0.2.0 T="titre court" (git flow, push)
	@test -n "$(V)" || { echo "usage : make release V=X.Y.Z"; exit 1; }
	git flow release start v$(V)
	GIT_MERGE_AUTOEDIT=no git flow release finish -m "Version $(V)$(if $(T), : $(T))" v$(V)
	git push origin main develop
	git push origin v$(V)
	@echo "→ suivre la publication : gh run watch"

nettoie: ## Supprime les fichiers construits
	rm -rf public resources/_gen .hugo_build.lock

# --- Propre à ce livre --------------------------------------------------------
# Exemple :
# demo-possession: ## Rejoue la démonstration du chapitre II.3
# 	content/docs/langage/possession/deplacement/demo.sh

ihm: ## Lance tout le système et l'espace assuré, pour le parcourir dans un navigateur (Ctrl-C arrête)
	content/docs/backend/integration/ihm.sh
