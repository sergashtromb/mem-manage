//go:build windows

// Package install provides the "windisk install" command logic.
// It copies the current binary into a user directory and adds that
// directory to the user PATH via the Windows Registry (HKCU).
package install

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Run copies the current executable into the user Programs directory
// and ensures that directory is present in the user PATH registry value.
func Run() error {
	// 1. Check OS
	if runtime.GOOS != "windows" {
		return fmt.Errorf("install is only supported on Windows (current OS: %s)", runtime.GOOS)
	}

	// 2. Get current .exe path
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("getting executable path: %w", err)
	}

	// 3. Determine install directory
	installDir := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "windisk")

	// 4. Create install directory
	if err := os.MkdirAll(installDir, 0o755); err != nil {
		return fmt.Errorf("creating install directory %s: %w", installDir, err)
	}

	// 5. Check if already installed in the target directory
	if filepath.Dir(exePath) == installDir {
		// Already there — skip copy
	} else {
		// 6. Copy .exe to installDir\windisk.exe via temp file + rename
		exeName := filepath.Base(exePath)
		tmpPath := filepath.Join(installDir, exeName+".new")
		dstPath := filepath.Join(installDir, exeName)

		src, err := os.Open(exePath)
		if err != nil {
			return fmt.Errorf("opening source executable: %w", err)
		}

		dst, err := os.Create(tmpPath)
		if err != nil {
			src.Close()
			return fmt.Errorf("creating temporary file %s: %w", tmpPath, err)
		}

		if _, err := io.Copy(dst, src); err != nil {
			src.Close()
			dst.Close()
			os.Remove(tmpPath)
			return fmt.Errorf("copying binary: %w", err)
		}
		dst.Close()
		src.Close()

		if err := os.Rename(tmpPath, dstPath); err != nil {
			os.Remove(tmpPath)
			return fmt.Errorf("renaming %s to %s: %w", tmpPath, dstPath, err)
		}

		exePath = dstPath
	}

	// 7. Open HKCU\Environment for writing
	k, err := registry.OpenKey(registry.CURRENT_USER, `Environment`, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("opening registry key HKCU\\Environment: %w", err)
	}
	defer k.Close()

	// 8. Read current PATH value
	pathVal, _, err := k.GetStringValue("PATH")
	if err != nil {
		// Key or value may not exist — treat as empty
		pathVal = ""
	}

	// 9. Check if installDir is already in PATH
	alreadyPresent := false
	for _, p := range strings.Split(pathVal, ";") {
		if strings.EqualFold(strings.TrimRight(p, "\\"), installDir) {
			alreadyPresent = true
			break
		}
	}

	if alreadyPresent {
		// PATH already contains installDir
		fmt.Printf("Binary: %s\n", exePath)
		fmt.Printf("PATH:   уже содержит этот каталог, ничего не менял\n")
	} else {
		// 10. Append installDir to PATH
		newPath := pathVal + ";" + installDir
		if err := k.SetStringValue("PATH", newPath); err != nil {
			return fmt.Errorf("setting PATH in registry: %w", err)
		}
		fmt.Printf("Binary: %s\n", exePath)
		fmt.Printf("PATH:   добавлен %s\n", installDir)
	}

	// 11. Always print the reminder
	fmt.Println("Откройте новый терминал, чтобы изменения вступили в силу.")

	return nil
}
