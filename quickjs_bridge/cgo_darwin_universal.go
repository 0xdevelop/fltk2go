//go:build darwin && (amd64 || arm64)

package quickjs_bridge

// #cgo darwin CFLAGS: -I${SRCDIR}/../libs/quickjs-ng/include -isysroot /Library/Developer/CommandLineTools/SDKs/MacOSX.sdk -mmacosx-version-min=12.0
// #cgo darwin LDFLAGS: ${SRCDIR}/../libs/quickjs-ng/darwin/universal/libqjs.a -lm -lpthread
import "C"
