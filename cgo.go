package hslabs

// The SDK's library, built in third_party/sdk/build by `make sdk`, taken whole: the game's library finds Android's log
// functions in the program (-rdynamic), and nothing in the program names them. Go allows these two linker flags only
// when told: CGO_LDFLAGS_ALLOW (the Makefile sets it).

/*
#cgo CFLAGS: -I${SRCDIR}/third_party/sdk/include
#cgo LDFLAGS: -Wl,--whole-archive ${SRCDIR}/third_party/sdk/build/libhslabs_objects.a -Wl,--no-whole-archive
#cgo LDFLAGS: -lcrypto -ldl -lc++_shared -rdynamic
*/
import "C"
