.PHONY: build test test-race coverage clean vet fmt lint tools release-smoke e2e thirdparty dogfood dogfood-iso8583tool dogfood-jose dogfood-career dogfood-gup dogfood-mimixbox dogfood-mobilepkg demo docs site diagrams website website-serve bench bench-compare help

APP         = atago
VERSION     = $(shell git describe --tags --always --dirty 2>/dev/null)
# Scenario concurrency for the spawn/IO-bound suites (atago-on-atago, sqly).
# Empty leaves it to atago's default of four per CPU; override with
# `make e2e PARALLEL=1`. NOT used for dogfood-gup: its scenarios each run a
# CPU-bound `go install` that already parallelizes compilation, so concurrency
# oversubscribes the CPU and is slower than serial.
PARALLEL    =
PARALLEL_FLAG = $(if $(PARALLEL),--parallel $(PARALLEL))
GO          = go
GO_BUILD    = $(GO) build
GO_FORMAT   = $(GO) fmt
GO_INSTALL  = $(GO) install
GO_LIST     = $(GO) list
GO_TEST     = $(GO) test -v
GO_TOOL     = $(GO) tool
GO_VET      = $(GO) vet
GOOS        = ""
GOARCH      = ""
GO_PKGROOT  = ./...
GO_PACKAGES = $(shell $(GO_LIST) $(GO_PKGROOT))
GO_LDFLAGS  = -ldflags '-X github.com/nao1215/atago/internal/buildinfo.Version=$(VERSION)'

build: ## Build binary
	env GO111MODULE=on CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO_BUILD) $(GO_LDFLAGS) -o $(APP) .

clean: ## Clean project artifacts
	-rm -rf $(APP) cover.out cover.html dist .coverage

test: ## Run tests with coverage output
	env GOOS=$(GOOS) $(GO_TEST) -cover -coverpkg=./... -coverprofile=cover.out $(GO_PKGROOT)
	$(GO_TOOL) cover -html=cover.out -o cover.html

test-race: ## Run tests under the race detector (CGO required, so no CGO_ENABLED=0)
	$(GO_TEST) -race -timeout 10m $(GO_PKGROOT)

coverage: ## Combine unit + self-hosted E2E coverage into cover.out / cover.html (uses a `go build -cover` atago; scratch under .coverage/)
	env PARALLEL=$(PARALLEL) bash ./scripts/coverage.sh

vet: ## Run go vet
	$(GO_VET) $(GO_PACKAGES)

fmt: ## Format Go source code
	$(GO_FORMAT) $(GO_PKGROOT)

lint: ## Run golangci-lint for every target OS (a linter only sees the files that build for its GOOS)
	for goos in linux darwin windows freebsd openbsd netbsd; do \
		echo "==> golangci-lint (GOOS=$$goos)"; \
		env GOOS=$$goos golangci-lint run --config .golangci.yml || exit 1; \
	done

tools: ## Install developer tools used by this repository
	$(GO_INSTALL) github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
	$(GO_INSTALL) github.com/nao1215/himorime@latest
	$(GO_INSTALL) github.com/google/go-licenses/v2@v2.0.1

bench: ## Measure atago with the himorime suite in bench/ (requires himorime on PATH)
	himorime run bench

bench-compare: ## Compare main with the working tree on the himorime suite (BASE=main)
	himorime compare --against $${BASE:-main} bench

release-smoke: ## Build release artifacts locally and smoke-test them (requires goreleaser; syft adds the SBOM check)
	@if command -v syft >/dev/null; then \
		goreleaser release --snapshot --clean --skip=publish,sign && \
		./scripts/smoke_artifacts.sh dist; \
	else \
		echo "syft not found; skipping SBOM generation (CI still enforces it)"; \
		goreleaser release --snapshot --clean --skip=publish,sign,sbom && \
		SMOKE_SKIP_SBOM=1 ./scripts/smoke_artifacts.sh dist; \
	fi

e2e: ## Build the binary and run the hermetic self-hosted E2E specs plus the git third-party suite (atago tested by atago)
	env CGO_ENABLED=0 $(GO_BUILD) $(GO_LDFLAGS) -o ./dist/$(APP) .
	./dist/$(APP) run $(PARALLEL_FLAG) ./test/e2e/atago ./test/e2e/thirdparty/git

thirdparty: ## Run atago against third-party programs (needs git, caddy, helix, pushgateway, webhook, restic, rclone, minio+mc, prometheus+promtool, gitea, coredns+dig, lazygit, nats-server+nats, mailpit, ntfy, yazi, gum on PATH)
	env CGO_ENABLED=0 $(GO_BUILD) $(GO_LDFLAGS) -o ./dist/$(APP) .
	./dist/$(APP) run ./test/e2e/thirdparty

dogfood: ## Run atago against real nao1215 CLIs that just need a binary on PATH (gup, sqly, truss)
	env CGO_ENABLED=0 $(GO_BUILD) $(GO_LDFLAGS) -o ./dist/$(APP) .
	./dist/$(APP) run $(PARALLEL_FLAG) --retry-failed 3 --allow-flaky ./test/e2e/tools/gup ./test/e2e/tools/sqly ./test/e2e/tools/truss

dogfood-iso8583tool: ## Full iso8583tool e2e (builds latest iso8583tool + its TCP mock; set ISO_REPO)
	bash ./test/e2e/tools/iso8583tool/run.sh $(PARALLEL_FLAG)

dogfood-jose: ## Full jose e2e (builds latest jose with GOEXPERIMENT=jsonv2; set JOSE_REPO)
	bash ./test/e2e/tools/jose/run.sh $(PARALLEL_FLAG)

dogfood-career: ## Full career e2e (builds latest career; set CAREER_REPO)
	bash ./test/e2e/tools/career/run.sh $(PARALLEL_FLAG)

dogfood-gup: ## Full offline gup e2e (builds gup's in-repo module proxy; set GUP_REPO)
	# Runs serially on purpose: each scenario's `go install` is CPU-bound and
	# already parallelizes, so --parallel would oversubscribe and slow it down.
	bash ./test/e2e/tools/gup-offline/run.sh --parallel 1

dogfood-mimixbox: ## Full mimixbox applet e2e (builds + --full-installs applets; set MIMIXBOX_REPO)
	# Builds the mimixbox multi-call binary, installs every applet into an
	# isolated bin dir put FIRST on PATH, then runs the atago specs against the
	# real applets (the atago replacement for mimixbox's ShellSpec suite).
	# --parallel 1 on purpose: the kill-family scenarios (killall/pkill/pgrep)
	# signal processes BY NAME, so running them alongside other scenarios'
	# `sleep` processes is a cross-scenario race (seen as a flaky
	# "sleeps then returns" failure under --parallel 8).
	bash ./test/e2e/tools/mimixbox/run.sh --parallel 1

dogfood-mobilepkg: ## Full mobilepkg e2e (builds latest mobilepkg; set MOBILEPKG_REPO)
	bash ./test/e2e/tools/mobilepkg/run.sh $(PARALLEL_FLAG)

docs: ## Regenerate the committed behavior docs under doc/e2e/ and the error reference in doc/errors.md
	env CGO_ENABLED=0 $(GO_BUILD) $(GO_LDFLAGS) -o ./dist/$(APP) .
	env UPDATE_ERRORS=1 $(GO) test -run TestDocs_ErrorReferenceInSync .
	./dist/$(APP) doc --out doc/e2e/atago.md      ./test/e2e/atago
	./dist/$(APP) doc --out doc/e2e/actionlint.md  ./test/e2e/thirdparty/actionlint
	./dist/$(APP) doc --out doc/e2e/bats.md        ./test/e2e/thirdparty/bats
	./dist/$(APP) doc --out doc/e2e/shellspec.md   ./test/e2e/thirdparty/shellspec
	./dist/$(APP) doc --out doc/e2e/rbenv.md       ./test/e2e/thirdparty/rbenv
	./dist/$(APP) doc --out doc/e2e/git-secrets.md ./test/e2e/thirdparty/git-secrets
	./dist/$(APP) doc --out doc/e2e/getoptions.md  ./test/e2e/thirdparty/getoptions
	./dist/$(APP) doc --out doc/e2e/shdotenv.md    ./test/e2e/thirdparty/shdotenv
	./dist/$(APP) doc --out doc/e2e/git-open.md    ./test/e2e/thirdparty/git-open
	./dist/$(APP) doc --out doc/e2e/git-extras.md  ./test/e2e/thirdparty/git-extras
	./dist/$(APP) doc --out doc/e2e/transcrypt.md  ./test/e2e/thirdparty/transcrypt
	./dist/$(APP) doc --out doc/e2e/nb.md          ./test/e2e/thirdparty/nb
	./dist/$(APP) doc --out doc/e2e/mommy.md       ./test/e2e/thirdparty/mommy
	./dist/$(APP) doc --out doc/e2e/asdf.md        ./test/e2e/thirdparty/asdf
	./dist/$(APP) doc --out doc/e2e/pyenv.md       ./test/e2e/thirdparty/pyenv
	./dist/$(APP) doc --out doc/e2e/curl.md        ./test/e2e/thirdparty/curl
	./dist/$(APP) doc --out doc/e2e/aqua.md        ./test/e2e/thirdparty/aqua
	./dist/$(APP) doc --out doc/e2e/ecspresso.md   ./test/e2e/thirdparty/ecspresso
	./dist/$(APP) doc --out doc/e2e/git.md         ./test/e2e/thirdparty/git
	./dist/$(APP) doc --out doc/e2e/caddy.md       ./test/e2e/thirdparty/caddy
	./dist/$(APP) doc --out doc/e2e/pushgateway.md ./test/e2e/thirdparty/pushgateway
	./dist/$(APP) doc --out doc/e2e/webhook.md     ./test/e2e/thirdparty/webhook
	./dist/$(APP) doc --out doc/e2e/gitea.md       ./test/e2e/thirdparty/gitea
	./dist/$(APP) doc --out doc/e2e/jq.md          ./test/e2e/thirdparty/jq
	./dist/$(APP) doc --out doc/e2e/fzf.md         ./test/e2e/thirdparty/fzf
	./dist/$(APP) doc --out doc/e2e/fx.md          ./test/e2e/thirdparty/fx
	./dist/$(APP) doc --out doc/e2e/gum.md         ./test/e2e/thirdparty/gum
	./dist/$(APP) doc --out doc/e2e/helix.md       ./test/e2e/thirdparty/helix
	./dist/$(APP) doc --out doc/e2e/lazygit.md     ./test/e2e/thirdparty/lazygit
	./dist/$(APP) doc --out doc/e2e/htop.md        ./test/e2e/thirdparty/htop
	./dist/$(APP) doc --out doc/e2e/yazi.md        ./test/e2e/thirdparty/yazi
	./dist/$(APP) doc --out doc/e2e/redis.md       ./test/e2e/thirdparty/redis
	./dist/$(APP) doc --out doc/e2e/hugo.md        ./test/e2e/thirdparty/hugo
	./dist/$(APP) doc --out doc/e2e/openssl.md     ./test/e2e/thirdparty/openssl
	./dist/$(APP) doc --out doc/e2e/sqlite3.md     ./test/e2e/thirdparty/sqlite3
	./dist/$(APP) doc --out doc/e2e/minio.md       ./test/e2e/thirdparty/minio
	./dist/$(APP) doc --out doc/e2e/awscli.md      ./test/e2e/thirdparty/awscli
	./dist/$(APP) doc --out doc/e2e/python.md      ./test/e2e/thirdparty/python
	./dist/$(APP) doc --out doc/e2e/ssh-keygen.md  ./test/e2e/thirdparty/ssh-keygen
	./dist/$(APP) doc --out doc/e2e/ffmpeg.md      ./test/e2e/thirdparty/ffmpeg
	./dist/$(APP) doc --out doc/e2e/pandoc.md      ./test/e2e/thirdparty/pandoc
	./dist/$(APP) doc --out doc/e2e/imagemagick.md ./test/e2e/thirdparty/imagemagick
	./dist/$(APP) doc --out doc/e2e/zstd.md        ./test/e2e/thirdparty/zstd
	./dist/$(APP) doc --out doc/e2e/unzip.md       ./test/e2e/thirdparty/unzip
	./dist/$(APP) doc --out doc/e2e/rsync.md       ./test/e2e/thirdparty/rsync
	./dist/$(APP) doc --out doc/e2e/ghostscript.md ./test/e2e/thirdparty/ghostscript
	./dist/$(APP) doc --out doc/e2e/terraform.md   ./test/e2e/thirdparty/terraform
	./dist/$(APP) doc --out doc/e2e/age.md         ./test/e2e/thirdparty/age
	./dist/$(APP) doc --out doc/e2e/sops.md        ./test/e2e/thirdparty/sops
	./dist/$(APP) doc --out doc/e2e/kustomize.md   ./test/e2e/thirdparty/kustomize
	./dist/$(APP) doc --out doc/e2e/kubectx.md     ./test/e2e/thirdparty/kubectx
	./dist/$(APP) doc --out doc/e2e/prometheus.md  ./test/e2e/thirdparty/prometheus
	./dist/$(APP) doc --out doc/e2e/rclone.md      ./test/e2e/thirdparty/rclone
	./dist/$(APP) doc --out doc/e2e/restic.md      ./test/e2e/thirdparty/restic
	./dist/$(APP) doc --out doc/e2e/coredns.md     ./test/e2e/thirdparty/coredns
	./dist/$(APP) doc --out doc/e2e/nats.md        ./test/e2e/thirdparty/nats
	./dist/$(APP) doc --out doc/e2e/mailpit.md     ./test/e2e/thirdparty/mailpit
	./dist/$(APP) doc --out doc/e2e/ntfy.md        ./test/e2e/thirdparty/ntfy
	./dist/$(APP) doc --out doc/e2e/transfersh.md  ./test/e2e/thirdparty/transfersh
	./dist/$(APP) doc --out doc/e2e/gpg.md         ./test/e2e/thirdparty/gpg
	./dist/$(APP) doc --out doc/e2e/gotify.md      ./test/e2e/thirdparty/gotify
	./dist/$(APP) doc --out doc/e2e/grafana.md     ./test/e2e/thirdparty/grafana
	./dist/$(APP) doc --out doc/e2e/openfga.md     ./test/e2e/thirdparty/openfga
	./dist/$(APP) doc --out doc/e2e/gup.md         ./test/e2e/tools/gup
	./dist/$(APP) doc --out doc/e2e/sqly.md        ./test/e2e/tools/sqly
	./dist/$(APP) doc --out doc/e2e/truss.md       ./test/e2e/tools/truss
	./dist/$(APP) doc --out doc/e2e/iso8583tool.md ./test/e2e/tools/iso8583tool
	./dist/$(APP) doc --out doc/e2e/jose.md        ./test/e2e/tools/jose
	./dist/$(APP) doc --out doc/e2e/career.md      ./test/e2e/tools/career
	./dist/$(APP) doc --out doc/e2e/mimixbox.md    ./test/e2e/tools/mimixbox
	./dist/$(APP) doc --out doc/e2e/mobilepkg.md   ./test/e2e/tools/mobilepkg

site: ## Regenerate the browsable docs site under site/ (drift-guarded by TestSite_InSync)
	env UPDATE_SITE=1 $(GO) test -run TestSite_InSync .

diagrams: ## Regenerate the SVG diagrams under doc/img/diagrams/ (README and website)
	python3 website/tools/gen-diagrams.py

website: ## Build the hosted documentation website into website/public (requires hugo on PATH)
	cd website && hugo --gc --minify --cleanDestinationDir

website-serve: ## Serve the website locally with live reload (requires hugo on PATH)
	cd website && hugo server

demo: ## Regenerate the README GIFs with vhs (requires vhs on PATH)
	env CGO_ENABLED=0 $(GO_BUILD) $(GO_LDFLAGS) -o ./dist/$(APP) .
	rm -f doc/demo/snapshots/help.txt
	vhs doc/vhs/demo.tape
	vhs doc/vhs/snapshot.tape
	vhs doc/vhs/review.tape

.DEFAULT_GOAL := help
help:
	@grep -E '^[0-9a-zA-Z_-]+[[:blank:]]*:.*?## .*$$' $(MAKEFILE_LIST) | sort \
	| awk 'BEGIN {FS = ":.*?## "}; {printf "\033[1;32m%-15s\033[0m %s\n", $$1, $$2}'
