// Package debug provides helpers for inspecting values while developing.
package debug

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Dump prints each value with its type and Go-syntax representation to
// Stdout, prefixed with the file and line it was called from.
func Dump(values ...any) {
	location := "unknown"
	if _, file, line, ok := runtime.Caller(1); ok {
		location = fmt.Sprintf("%s:%d", filepath.Base(file), line)
	}

	for _, v := range values {
		fmt.Fprintf(os.Stdout, "[dump %s] %T %#v\n", location, v, v)
	}
}
