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

# prepare: update require version + drop replace directives in dependent modules,
# then re-tidy. Run this, commit the go.mod changes, then run `make tag`.
.PHONY: prepare
prepare:
	@echo "Preparing $(VERSION) release..."
	go mod edit \
		-require github.com/okysetiawan/go-utils/errors@$(VERSION) \
		-dropreplace github.com/okysetiawan/go-utils/errors \
		grpc/go.mod
	go mod edit \
		-require github.com/okysetiawan/go-utils/errors@$(VERSION) \
		-dropreplace github.com/okysetiawan/go-utils/errors \
		http/echo/v4/go.mod
	go mod edit \
		-require github.com/okysetiawan/go-utils/errors@$(VERSION) \
		-dropreplace github.com/okysetiawan/go-utils/errors \
		http/echo/v5/go.mod
	go mod tidy -C grpc
	go mod tidy -C http/echo/v4
	go mod tidy -C http/echo/v5
	@echo "Done. Commit the go.mod changes, then run: make tag VERSION=$(VERSION)"

# tag: create git tags for every module at the given version.
# errors is listed first because grpc and echo depend on it.
.PHONY: tag
tag:
	@for m in $(MODULES); do echo "→ tag $$m/$(VERSION)"; git tag $$m/$(VERSION); done
	@echo "Tagged all modules at $(VERSION). Run: make push-tags VERSION=$(VERSION)"

.PHONY: push-tags
push-tags:
	@for m in $(MODULES); do echo "→ push $$m/$(VERSION)"; git push origin $$m/$(VERSION); done

# dev-restore: re-add replace directives after a release so local dev works again.
.PHONY: dev-restore
dev-restore:
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../errors grpc/go.mod
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../../../errors http/echo/v4/go.mod
	go mod edit -replace github.com/okysetiawan/go-utils/errors=../../../errors http/echo/v5/go.mod
	@echo "Replace directives restored for local development."

# release: full sequence — prepare → commit → tag → push → restore.
# Suitable for CI. In local dev you may prefer running steps individually.
.PHONY: release
release: prepare
	git add grpc/go.mod http/echo/v4/go.mod http/echo/v5/go.mod
	git add grpc/go.sum http/echo/v4/go.sum http/echo/v5/go.sum
	git commit -m "chore: release $(VERSION)"
	$(MAKE) tag VERSION=$(VERSION)
	$(MAKE) push-tags VERSION=$(VERSION)
	$(MAKE) dev-restore
	git add grpc/go.mod http/echo/v4/go.mod http/echo/v5/go.mod
	git commit -m "chore: restore replace directives after $(VERSION)"
