//go:build windows

// Package registry provides Windows Registry access utilities for reading
// installed applications from Uninstall keys.
//
// Registry paths queried:
//
//	- HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall
//	- HKLM\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall
//	- HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall
package registry

import (
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// InstalledApp represents a single installed application entry read from
// the Windows Registry.
type InstalledApp struct {
	DisplayName     string `json:"display_name"`
	DisplayVersion  string `json:"display_version"`
	Publisher       string `json:"publisher"`
	InstallLocation string `json:"install_location"`
	InstallDate     string `json:"install_date"`
	EstimatedSize   int64  `json:"estimated_size_bytes"` // size in bytes
	SystemComponent bool   `json:"system_component"`     // true if a Windows component
}

// RegistryPath defines which registry paths to scan.
type RegistryPath struct {
	// HKLM 64-bit (native on 64-bit Windows)
	HKLMMachine64 string
	// HKLM 32-bit on 64-bit Windows (WOW6432Node)
	HKLMMachineWOW string
	// HKCU per-user installations
	HKCUUser string
}

// DefaultRegistryPaths returns the standard registry paths to scan.
func DefaultRegistryPaths() RegistryPath {
	return RegistryPath{
		HKLMMachine64:  `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
		HKLMMachineWOW: `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`,
		HKCUUser:       `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`,
	}
}

// IsWindows returns true if the current OS is Windows.
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// ReadInstalledApps scans the Windows Registry for installed applications.
// If showAll is true, system components are also included.
// Returns an error if running on a non-Windows platform.
func ReadInstalledApps(showAll bool) ([]InstalledApp, error) {
	if !IsWindows() {
		return nil, fmt.Errorf("registry access is only supported on Windows (current OS: %s)", runtime.GOOS)
	}
	return ReadInstalledAppsWithPaths(showAll, DefaultRegistryPaths())
}

// ReadInstalledAppsWithPaths scans the given registry paths for installed
// applications. If showAll is true, system components are also included.
func ReadInstalledAppsWithPaths(showAll bool, paths RegistryPath) ([]InstalledApp, error) {
	apps := make([]InstalledApp, 0)

	seen := make(map[string]struct{}) // dedup by display name

	readKey := func(root registry.Key, subKey string) ([]InstalledApp, error) {
		k, err := registry.OpenKey(root, subKey, registry.READ)
		if err != nil {
			// Some paths may not exist (e.g. WOW6432Node on 32-bit OS) — skip silently
			return nil, nil
		}
		defer k.Close()

		subkeys, err := k.ReadSubKeyNames(0)
		if err != nil {
			return nil, fmt.Errorf("failed to read subkeys: %w", err)
		}

		var result []InstalledApp
		for _, name := range subkeys {
			app, err := readAppEntry(k, name)
			if err != nil {
				continue // skip malformed entries
			}
			if app == nil {
				continue
			}
			if !showAll && app.SystemComponent {
				continue
			}
			// Deduplicate by display name (case-insensitive)
			key := strings.ToLower(app.DisplayName)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, *app)
		}
		return result, nil
	}

	// HKLM 64-bit
	if list, err := readKey(registry.LOCAL_MACHINE, paths.HKLMMachine64); err == nil {
		apps = append(apps, list...)
	}

	// HKLM 32-bit on 64-bit OS
	if paths.HKLMMachineWOW != "" {
		if list, err := readKey(registry.LOCAL_MACHINE, paths.HKLMMachineWOW); err == nil {
			apps = append(apps, list...)
		}
	}

	// HKCU per-user
	if list, err := readKey(registry.CURRENT_USER, paths.HKCUUser); err == nil {
		apps = append(apps, list...)
	}

	return apps, nil
}

// readAppEntry reads a single application entry from a parent key by subkey name.
func readAppEntry(parent registry.Key, subkeyName string) (*InstalledApp, error) {
	k, err := registry.OpenKey(parent, subkeyName, registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer k.Close()

	// Required: DisplayName — skip if missing
	displayName, _, err := k.GetStringValue("DisplayName")
	if err != nil || strings.TrimSpace(displayName) == "" {
		return nil, nil
	}

	app := &InstalledApp{
		DisplayName: strings.TrimSpace(displayName),
	}

	// Optional string fields
	if v, _, err := k.GetStringValue("DisplayVersion"); err == nil {
		app.DisplayVersion = strings.TrimSpace(v)
	}
	if v, _, err := k.GetStringValue("Publisher"); err == nil {
		app.Publisher = strings.TrimSpace(v)
	}
	if v, _, err := k.GetStringValue("InstallLocation"); err == nil {
		app.InstallLocation = strings.TrimSpace(v)
	}
	if v, _, err := k.GetStringValue("InstallDate"); err == nil {
		app.InstallDate = strings.TrimSpace(v)
	}

	// EstimatedSize is stored in KB
	if v, _, err := k.GetIntegerValue("EstimatedSize"); err == nil {
		// Registry stores EstimatedSize in KB; convert to bytes
		app.EstimatedSize = int64(v) * 1024
	}

	// SystemComponent = 1 means it's a Windows component
	if v, _, err := k.GetIntegerValue("SystemComponent"); err == nil && v == 1 {
		app.SystemComponent = true
	}

	// Also check ParentKeyName as a heuristic for system components
	if v, _, err := k.GetStringValue("ParentKeyName"); err == nil && strings.TrimSpace(v) != "" {
		app.SystemComponent = true
	}

	return app, nil
}

// FormatSizeMB converts bytes to a human-readable string in MB.
func FormatSizeMB(bytes int64) string {
	if bytes == 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB"}
	size := float64(bytes)
	unitIndex := 0
	for size >= 1024 && unitIndex < len(units)-1 {
		size /= 1024
		unitIndex++
	}
	if unitIndex == 0 {
		return fmt.Sprintf("%d %s", int(size), units[unitIndex])
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}
