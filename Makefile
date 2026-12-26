# Builds, checks and runs everything in Docker: nothing runs on the host. The game's files are the user's own, named
# by GAME (a folder with libHs.App.Android.so and the data tables in csv/).
#
#   make build                 the SDK's library, then the package and the examples
#   make test                  the tests that need no game
#   make test-fake             the package's own copying, against a stand-in for libhslabs.so (testdata/fake)
#   make test-game GAME=<dir>  the tests that run the game's code, offline: nothing connects
#   make lint                  golangci-lint (.golangci.yml), on the package and the examples
#   make vuln                  govulncheck: known vulnerabilities in the code's call paths and its dependencies
#   make check                 lint, vuln, go vet, include/hslabs.h against the SDK's, and the repository's own checks
#
# The tools are pinned in tools/go/go.mod; lint and vuln are the only targets given the network, to fetch them and the
# vulnerability database, into .cache/.
IMAGE := hslabs/go:local
GAME  ?=
# The SDK's libhslabs.so, built in third_party/sdk/build: linked from there and found there at run time, beside the
# image's own libraries (ICU, which the game's runtime loads by name).
SDKLIB := /src/third_party/sdk/build
GOENV := -e CGO_ENABLED=1 -e CC=clang -e CXX=clang++ -e CGO_LDFLAGS=-L$(SDKLIB) \
	-e LD_LIBRARY_PATH=$(SDKLIB):/data/data/com.termux/files/usr/lib \
	-e GOCACHE=/tmp/go/cache -e GOPATH=/tmp/go/path -e GOFLAGS=-buildvcs=false -e TMPDIR=/tmp
RUN   := docker run --rm --platform linux/arm64 --network none --tmpfs /tmp:exec $(GOENV) -v $(CURDIR):/src -w /src
TOOLENV := $(GOENV) -e GOMODCACHE=/src/.cache/go/mod -e GOLANGCI_LINT_CACHE=/src/.cache/go/lint
TOOL  := docker run --rm --platform linux/arm64 --tmpfs /tmp:exec $(TOOLENV) -v $(CURDIR):/src -w /src $(IMAGE) \
	go tool -modfile=tools/go/go.mod

# The stand-in for libhslabs.so, with the same functions: linked and loaded from build/fake in its place.
FAKELIB := /src/build/fake
FAKEENV := -e CGO_LDFLAGS=-L$(FAKELIB) -e LD_LIBRARY_PATH=$(FAKELIB)

.PHONY: image sdk build test test-fake test-game lint vuln check

image:
	$(MAKE) -C third_party/sdk image
	docker build -q --platform linux/arm64 -t $(IMAGE) docker/build

sdk: image
	$(MAKE) -C third_party/sdk build

build: sdk
	mkdir -p build && chmod a+rwx build
	$(RUN) $(IMAGE) sh -c 'go build ./... && go build -o build/ ./examples/...'

test: build
	$(RUN) $(IMAGE) go test ./...

test-fake: image
	mkdir -p build/fake && chmod a+rwx build build/fake
	$(RUN) $(IMAGE) clang -std=c11 -Wall -Wextra -Werror -fPIC -shared -Iinclude -o build/fake/libhslabs.so \
		testdata/fake/hslabs_fake.c
	$(RUN) $(FAKEENV) $(IMAGE) go test -count=1 -tags hslabsfake ./hslabs/...

test-game: build
	@test -n "$(GAME)" || { echo "GAME=<folder with libHs.App.Android.so and csv/>"; exit 2; }
	$(RUN) -v $(abspath $(GAME)):/game:ro -e HSLABS_GAME=/game $(IMAGE) go test -count=1 -v ./...

# The container's user writes the tools, the modules and the linter's cache into .cache.
.cache/go:
	mkdir -p .cache/go && chmod a+rwx .cache .cache/go

lint: sdk | .cache/go
	$(TOOL) golangci-lint run ./...

vuln: sdk | .cache/go
	$(TOOL) govulncheck ./...

check: lint vuln
	$(RUN) $(IMAGE) go vet ./...
	for h in hslabs.h hslabs_sim.h; do cmp include/$$h third_party/sdk/include/$$h || { echo "include/$$h differs from the SDK's: copy it"; exit 1; }; done
	tools/check-repo.sh
