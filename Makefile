.DEFAULT_GOAL := help
INFRA_ENV_FILE ?= $(CURDIR)/infra/.env

.PHONY: help status push latest-tags config config-extra deploy deploy-extra deploy-latest broker-pki postgres-upgrade

help:
	@printf '%s\n' 'make local-up       Prepare local configuration/tokens, build and start Compose' 'make local-auth     Prepare development broker credentials without starting containers' 'make status         Show parent/subrepo changes and unpushed commit counts (local refs)' 'make push           Show status, then offer to push subrepo branches and all tags (Y/N)' 'make latest-tags    Fetch stable service tags and the newest published Caddy tag' 'make broker-pki     Prepare an internal broker CA and TLS secret' 'make postgres-upgrade  Back up and upgrade PostgreSQL with Caddy offline' 'make config         Validate and render the Swarm stack' 'make deploy         Deploy the core stack with the selected tags' 'make config-extra   Validate extra apps without deploying' 'make deploy-extra   Fetch broker credentials and deploy extra apps' 'make deploy-latest  Select the latest tags and deploy'

status:
	@bash scripts/status.sh

push: status
	@git submodule foreach --recursive '\
		branch=$$(git symbolic-ref --quiet --short HEAD) || { \
			printf "Detached HEAD in %s; switch to a branch before pushing.\n" "$$displaypath" >&2; exit 1; \
		}; \
		git rev-parse --verify "@{upstream}" >/dev/null 2>&1 || { \
			printf "No upstream for %s in %s; configure one before pushing.\n" "$$branch" "$$displaypath" >&2; exit 1; \
		}; \
		git for-each-ref --format="Push %(refname:short) to %(upstream:short), including all tags" "refs/heads/$$branch"'
	@printf 'Push current branches and ALL tags in initialized subrepos? [y/N] '; \
	if read -r answer && { [ "$$answer" = y ] || [ "$$answer" = Y ]; }; then \
		git submodule foreach --recursive '\
			branch=$$(git symbolic-ref --quiet --short HEAD) && \
			remote=$$(git config "branch.$$branch.remote") && \
			destination=$$(git config "branch.$$branch.merge") && \
			git push --tags "$$remote" "HEAD:$$destination"'; \
	else \
		printf 'Push cancelled.\n'; \
	fi

latest-tags:
	bash scripts/update-image-tags.sh "$(INFRA_ENV_FILE)"

config config-extra deploy deploy-extra broker-pki postgres-upgrade:
	$(MAKE) -C infra ENV_FILE="$(abspath $(INFRA_ENV_FILE))" $@

deploy-latest: latest-tags
	$(MAKE) -C infra ENV_FILE="$(abspath $(INFRA_ENV_FILE))" deploy

.PHONY: local-up local-auth
local-up:
	@command -v go >/dev/null 2>&1 || { printf '%s\n' 'Install Go 1.27 or newer, then retry make local-up.' >&2; exit 1; }
	go run scripts/local-up.go

local-auth:
	go -C services/database-broker run ./scripts/prepare-dev-auth.go --policy "$(CURDIR)/dev/broker-clients.yml" --directory "$(CURDIR)/.local/broker-auth" --deployment-id razzie-cloud-development

.PHONY: test-localization
test-localization:
	python3 scripts/test-localization.py
	python3 scripts/check-localization.py
	@for app in access-gateway files notes chess sudoku gomoku planner collections watchtower; do go -C "services/$$app" test ./internal/web || exit; done
	@for app in landing devtools; do go -C "services/$$app" test ./internal/locale || exit; done
