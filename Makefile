# Builds, checks and runs everything in Docker: nothing runs on the host. The game's files are the user's own, named
# by GAME (a folder with libHs.App.Android.so, the names.tsv made from it, and the data tables in csv/).
#
#   make build                 the SDK's library, then the package and the examples
#   make test                  the tests that need no game
#   make test-game GAME=<dir>  the tests that run the game's code, offline: nothing connects
#   make check                 go vet, gofmt, include/hslabs.h against the SDK's, and the repository's own checks
IMAGE := hslabs/go:local
GAME  ?=
# The SDK's libhslabs.so, built in third_party/sdk/build: linked from there and found there at run time, beside the
# image's own libraries (ICU, which the game's runtime loads by name).
SDKLIB := /src/third_party/sdk/build
GOENV := -e CGO_ENABLED=1 -e CC=clang -e CXX=clang++ -e CGO_LDFLAGS=-L$(SDKLIB) \
	-e LD_LIBRARY_PATH=$(SDKLIB):/data/data/com.termux/files/usr/lib \
	-e GOCACHE=/tmp/go/cache -e GOPATH=/tmp/go/path -e GOFLAGS=-buildvcs=false -e TMPDIR=/tmp
RUN   := docker run --rm --platform linux/arm64 --network none --tmpfs /tmp:exec $(GOENV) -v $(CURDIR):/src -w /src

.PHONY: image sdk build test test-game check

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

test-game: build
	@test -n "$(GAME)" || { echo "GAME=<folder with libHs.App.Android.so, names.tsv and csv/>"; exit 2; }
	$(RUN) -v $(abspath $(GAME)):/game:ro -e HSLABS_GAME=/game $(IMAGE) go test -count=1 -v ./...

check: image
	$(RUN) $(IMAGE) sh -c 'out=$$(gofmt -l *.go examples); test -z "$$out" || { echo "$$out"; exit 1; }'
	$(RUN) $(IMAGE) go vet ./...
	cmp include/hslabs.h third_party/sdk/include/hslabs.h || { echo "include/hslabs.h differs from the SDK's: copy it"; exit 1; }
	tools/check-repo.sh
