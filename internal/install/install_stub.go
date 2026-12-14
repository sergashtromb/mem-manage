//go:build !windows

// Package install provides the "mm install" command logic.
// Stub for non-Windows platforms.
package install

import "fmt"

// Run returns an error on non-Windows platforms.
func Run() error {
	return fmt.Errorf("install is only supported on Windows")
}
