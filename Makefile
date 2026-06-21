MODULES := errors grpc http/echo/v4 http/echo/v5

# VERSION must be supplied by the caller, e.g. make tag VERSION=v0.1.0
VERSION ?= $(error VERSION is required. Usage: make <target> VERSION=v0.1.0)

# ── day-to-day ────────────────────────────────────────────────────────────────

.PHONY: tidy
tidy:
	@for m in $(MODULES); do echo "→ tidy $$m"; go mod tidy -C $$m; done

.PHONY: test
test:
	@for m in $(MODULES); do echo "→ test $$m"; go test -C $$m ./...; done

.PHONY: build
build:
	@for m in $(MODULES); do echo "→ build $$m"; go build -C $$m ./...; done

.PHONY: vet
vet:
	@for m in $(MODULES); do echo "→ vet $$m"; (cd $$m && GOWORK=off go vet ./...); done

# test-ci runs each module in isolation (GOWORK=off), exactly as CI does, so a
# module is exercised the way an external consumer would import it.
.PHONY: test-ci
test-ci:
	@for m in $(MODULES); do echo "→ test-ci $$m"; (cd $$m && GOWORK=off go test -race ./...); done

# ── release ───────────────────────────────────────────────────────────────────
#
# Modules are released with coordinated versioning: all modules are tagged at
# the same VERSION. Because the dependent modules require errors, the base must
# be tagged and pushed FIRST so that `go mod tidy` can resolve errors@VERSION
# from the proxy. Run the steps in order:
#
#   make release-base  VERSION=v0.1.0   # 1. tag + push errors
#   make prepare       VERSION=v0.1.0   # 2. point deps at errors@VERSION, tidy
#   git add -A && git commit -m "chore: release v0.1.0"   # 3. commit go.mod/sum
#   make release-deps  VERSION=v0.1.0   # 4. tag + push grpc, echo/v4, echo/v5
#   make dev-restore                    # 5. restore replace directives
#   git add -A && git commit -m "chore: restore replace directives after v0.1.0"

DEP_MODULES := grpc http/echo/v4 http/echo/v5

# Step 1 — tag + push the dependency-free base module. Must run before prepare.
.PHONY: release-base
release-base:
	git tag errors/$(VERSION)
	git push origin errors/$(VERSION)
	@echo "errors/$(VERSION) pushed. Next: make prepare VERSION=$(VERSION)"

# Step 2 — point each dependent at errors@$(VERSION), drop the dev replace
# directive, and re-tidy. Requires errors/$(VERSION) to already be pushed.
.PHONY: prepare
prepare:
	@for m in $(DEP_MODULES); do \
		echo "→ prepare $$m"; \
		go mod edit \
			-require github.com/okysetiawan/go-utils/errors@$(VERSION) \
			-dropreplace github.com/okysetiawan/go-utils/errors $$m/go.mod; \
		go mod tidy -C $$m; \
	done
	@echo "Done. Commit go.mod/go.sum, then: make release-deps VERSION=$(VERSION)"

# Step 4 — tag + push the dependent modules (after committing the prepared go.mod).
.PHONY: release-deps
release-deps:
	@for m in $(DEP_MODULES); do \
		echo "→ tag+push $$m/$(VERSION)"; \
		git tag $$m/$(VERSION); \
		git push origin $$m/$(VERSION); \
	done

# Step 5 — re-add the local replace directives so workspace development works.
.PHONY: dev-restore
dev-restore:
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../errors grpc/go.mod
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../../../errors http/echo/v4/go.mod
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../../../errors http/echo/v5/go.mod
	@echo "Replace directives restored for local development."
