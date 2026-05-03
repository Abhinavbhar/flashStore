package main

/*
#include "store.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"unsafe"
)

func Set(key, value string) {
	cKey := C.CString(key)
	cValue := C.CString(value)

	C.set_value(cKey, cValue)

	// IMPORTANT: free memory
	C.free(unsafe.Pointer(cKey))
	C.free(unsafe.Pointer(cValue))
}

func Get(key string) string {
	cKey := C.CString(key)
	defer C.free(unsafe.Pointer(cKey))

	res := C.get_value(cKey)
	if res == nil {
		return ""
	}

	return C.GoString(res)
}

func main() {
	Set("name", "abhinav")
	Server()
	fmt.Println(Get("name"))
}