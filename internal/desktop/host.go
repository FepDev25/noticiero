package desktop

/*
#cgo pkg-config: gtk4 webkitgtk-6.0
#include <stdlib.h>
#include "host.h"
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

var messageHandler func(string)
var focusHandler func()
var closeHandler func()

// Run owns the GTK main thread and exactly one application window.
func Run(document string, onMessage func(string), onFocus, onClose func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	messageHandler = onMessage
	focusHandler = onFocus
	closeHandler = onClose
	html := C.CString(document)
	defer C.free(unsafe.Pointer(html))
	if code := C.news_run(html); code != 0 {
		return errors.New("no se pudo abrir GTK: comprueba tu sesión gráfica y las bibliotecas GTK4/WebKitGTK")
	}
	return nil
}
func Deliver(javascript string) {
	s := C.CString(javascript)
	defer C.free(unsafe.Pointer(s))
	C.news_deliver(s)
}

//export goNewsMessage
func goNewsMessage(raw *C.char) {
	text := C.GoString(raw)
	if messageHandler != nil {
		messageHandler(text)
	}
}

//export goNewsFocus
func goNewsFocus() {
	if focusHandler != nil {
		focusHandler()
	}
}

//export goNewsClose
func goNewsClose() {
	if closeHandler != nil {
		closeHandler()
	}
}
