package workbench

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
#include <stdint.h>
uintptr_t motty_validation_find(const char *title);
char *motty_validation_title(uintptr_t window);
*/
import "C"

import (
	"runtime"
	"strconv"
	"unsafe"

	"github.com/vivaui/viva/app"
)

var titleMain = make(chan func())

func init() { runtime.LockOSThread() }

func runTitleApplication(start func(*app.Application) error) error {
	result := make(chan error, 1)
	titleMain <- func() { result <- app.RunApplication(start) }
	return <-result
}

func nativeTitle(id, initial string) (string, string) {
	var ptr C.uintptr_t
	if id == "" {
		name := C.CString(initial)
		ptr = C.motty_validation_find(name)
		C.free(unsafe.Pointer(name))
		if ptr == 0 {
			return "", ""
		}
		id = strconv.FormatUint(uint64(ptr), 16)
	} else {
		value, err := strconv.ParseUint(id, 16, 64)
		if err != nil {
			return "", ""
		}
		ptr = C.uintptr_t(value)
	}
	name := C.motty_validation_title(ptr)
	if name == nil {
		return id, ""
	}
	defer C.free(unsafe.Pointer(name))
	return id, C.GoString(name)
}
