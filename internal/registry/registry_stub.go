//go:build !windows

package registry

import "fmt"

// InstalledApp represents a single installed application entry read from
// the Windows Registry. Stub for non-Windows platforms.
type InstalledApp struct {
	DisplayName     string
	DisplayVersion  string
	Publisher       string
	InstallLocation string
	InstallDate     string
	EstimatedSize   int64
	SystemComponent bool
}

// RegistryPath defines which registry paths to scan. Stub for non-Windows.
type RegistryPath struct {
	HKLMMachine64  string
	HKLMMachineWOW string
	HKCUUser       string
}

// DefaultRegistryPaths returns empty paths on non-Windows.
func DefaultRegistryPaths() RegistryPath {
	return RegistryPath{}
}

// IsWindows returns false on non-Windows.
func IsWindows() bool {
	return false
}

// ReadInstalledApps returns an empty slice and an error on non-Windows.
func ReadInstalledApps(showAll bool) ([]InstalledApp, error) {
	return []InstalledApp{}, fmt.Errorf("registry analysis is only supported on Windows")
}

// ReadInstalledAppsWithPaths returns an empty slice and an error on non-Windows.
func ReadInstalledAppsWithPaths(showAll bool, paths RegistryPath) ([]InstalledApp, error) {
	return []InstalledApp{}, fmt.Errorf("registry analysis is only supported on Windows")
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
