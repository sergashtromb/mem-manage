package registry

import (
	"testing"
)

func TestFormatSizeMB(t *testing.T) {
	tests := []struct {
		name string
		bytes int64
		want string
	}{
		{"zero", 0, "0 B"},
		{"bytes", 512, "512 B"},
		{"1 KB", 1024, "1.0 KB"},
		{"1.5 KB", 1536, "1.5 KB"},
		{"1 MB", 1048576, "1.0 MB"},
		{"100 MB", 104857600, "100.0 MB"},
		{"1 GB", 1073741824, "1.0 GB"},
		{"2.5 GB", 2684354560, "2.5 GB"},
		{"negative", -100, "-100 B"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatSizeMB(tt.bytes)
			if got != tt.want {
				t.Errorf("FormatSizeMB(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}

func TestReadInstalledApps_NoPanic(t *testing.T) {
	// Verify that ReadInstalledApps does not panic even if registry
	// access is restricted or paths don't exist.
	apps, err := ReadInstalledApps(false)
	if err != nil {
		t.Logf("ReadInstalledApps error (may be expected in restricted env): %v", err)
	}
	// In a normal Windows environment we should get some results.
	// In CI or restricted environments we may get an empty slice — that's fine.
	if apps == nil {
		t.Error("ReadInstalledApps returned nil slice")
	}
	t.Logf("Found %d installed applications", len(apps))
}

func TestReadInstalledAppsWithPaths_NonExistentPath(t *testing.T) {
	// Passing a path that definitely doesn't exist should not panic
	// and should return an empty (non-nil) slice.
	paths := RegistryPath{
		HKLMMachine64:  `THIS_PATH_DOES_NOT_EXIST_\_`,
		HKLMMachineWOW: `THIS_PATH_DOES_NOT_EXIST_\_`,
		HKCUUser:       `THIS_PATH_DOES_NOT_EXIST_\_`,
	}
	apps, err := ReadInstalledAppsWithPaths(false, paths)
	if err != nil {
		t.Logf("ReadInstalledAppsWithPaths error: %v", err)
	}
	if apps == nil {
		t.Error("ReadInstalledAppsWithPaths returned nil slice")
	}
	if len(apps) != 0 {
		t.Errorf("expected 0 apps for non-existent path, got %d", len(apps))
	}
}

func TestReadInstalledApps_ShowAll(t *testing.T) {
	// Compare showAll=false vs showAll=true — the latter should return
	// equal or more results (never fewer).
	appsFiltered, err1 := ReadInstalledApps(false)
	appsAll, err2 := ReadInstalledApps(true)

	if err1 != nil {
		t.Logf("ReadInstalledApps(false) error: %v", err1)
	}
	if err2 != nil {
		t.Logf("ReadInstalledApps(true) error: %v", err2)
	}

	if appsFiltered == nil || appsAll == nil {
		t.Error("one of the result slices is nil")
	}

	if len(appsAll) < len(appsFiltered) {
		t.Errorf("showAll=true returned fewer apps (%d) than showAll=false (%d)",
			len(appsAll), len(appsFiltered))
	}
}
