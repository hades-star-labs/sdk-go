package hslabs

// The SDK's C API, as libhslabs.so: ../include/hslabs.h is the SDK's own header, for the release third_party/sdk pins
// (make check compares them). Link with the folder holding libhslabs.so in CGO_LDFLAGS (-L<folder>), and run with it
// where the loader finds it (LD_LIBRARY_PATH); the Makefile does both for the copy it builds.

/*
#cgo CFLAGS: -I${SRCDIR}/../include
#cgo LDFLAGS: -lhslabs
*/
import "C"
