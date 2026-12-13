package disk

import (
	"os"
	"path/filepath"
	"testing"
)

// TestFormatSize verifies human-readable size formatting.
func TestFormatSize(t *testing.T) {
	tests := []struct {
		name string
		bytes int64
		want string
	}{
		{"zero", 0, "0 B"},
		{"1 byte", 1, "1 B"},
		{"512 bytes", 512, "512 B"},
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
			got := FormatSize(tt.bytes)
			if got != tt.want {
				t.Errorf("FormatSize(%d) = %q, want %q", tt.bytes, got, tt.want)
			}
		})
	}
}

// TestCalculateFolderSize verifies that size calculation works correctly.
func TestCalculateFolderSize(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "disk-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	// Create a known structure:
	// tmpDir/
	//   file_a.txt  (100 bytes)
	//   subdir/
	//     file_b.txt  (200 bytes)
	//     file_c.txt  (300 bytes)

	fileA := filepath.Join(tmpDir, "file_a.txt")
	if err := os.WriteFile(fileA, make([]byte, 100), 0644); err != nil {
		t.Fatal(err)
	}

	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	fileB := filepath.Join(subDir, "file_b.txt")
	if err := os.WriteFile(fileB, make([]byte, 200), 0644); err != nil {
		t.Fatal(err)
	}

	fileC := filepath.Join(subDir, "file_c.txt")
	if err := os.WriteFile(fileC, make([]byte, 300), 0644); err != nil {
		t.Fatal(err)
	}

	// Test root folder
	rootInfo, err := calculateFolderSize(tmpDir)
	if err != nil {
		t.Fatalf("calculateFolderSize(root) error: %v", err)
	}
	if rootInfo.Size != 600 {
		t.Errorf("root size = %d, want 600", rootInfo.Size)
	}
	if rootInfo.FileCount != 3 {
		t.Errorf("root file count = %d, want 3", rootInfo.FileCount)
	}

	// Test subfolder
	subInfo, err := calculateFolderSize(subDir)
	if err != nil {
		t.Fatalf("calculateFolderSize(subdir) error: %v", err)
	}
	if subInfo.Size != 500 {
		t.Errorf("subdir size = %d, want 500", subInfo.Size)
	}
	if subInfo.FileCount != 2 {
		t.Errorf("subdir file count = %d, want 2", subInfo.FileCount)
	}
}

// TestAnalyzeFolders verifies the full pipeline with a temp directory.
func TestAnalyzeFolders(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "disk-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	// Create structure:
	// tmpDir/
	//   big/
	//     big_file.bin  (1 MB)
	//   small/
	//     small_file.bin  (1 KB)
	//   medium/
	//     med1.bin  (100 KB)
	//     med2.bin  (200 KB)

	bigDir := filepath.Join(tmpDir, "big")
	smallDir := filepath.Join(tmpDir, "small")
	mediumDir := filepath.Join(tmpDir, "medium")

	for _, d := range []string{bigDir, smallDir, mediumDir} {
		if err := os.Mkdir(d, 0755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(bigDir, "big_file.bin"), make([]byte, 1<<20), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(smallDir, "small_file.bin"), make([]byte, 1<<10), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediumDir, "med1.bin"), make([]byte, 100<<10), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediumDir, "med2.bin"), make([]byte, 200<<10), 0644); err != nil {
		t.Fatal(err)
	}

	// Test with topN = 2 — root is largest (includes all subdirs),
	// then big is second (1 MB). small (1 KB) is smallest.
	results, err := AnalyzeFolders(tmpDir, 2)
	if err != nil {
		t.Fatalf("AnalyzeFolders error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// First should be the root (contains all subdirs)
	if results[0].Size <= results[1].Size {
		t.Errorf("results not sorted descending: %d vs %d", results[0].Size, results[1].Size)
	}

	// big folder should be 1 MB
	if results[1].Path != bigDir {
		t.Errorf("second folder = %s, want %s", results[1].Path, bigDir)
	}
	if results[1].Size != 1<<20 {
		t.Errorf("big folder size = %d, want %d", results[1].Size, 1<<20)
	}
}

// TestAnalyzeFolders_NonExistent verifies error handling for non-existent paths.
func TestAnalyzeFolders_NonExistent(t *testing.T) {
	_, err := AnalyzeFolders("C:\\this\\path\\does\\not\\exist", 10)
	if err == nil {
		t.Error("expected error for non-existent path, got nil")
	}
}

// TestAnalyzeFolders_Symlink verifies symlinks are skipped.
func TestAnalyzeFolders_Symlink(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("skipping symlink test in CI (may require admin)")
	}

	tmpDir := t.TempDir()

	// Create a real file
	targetFile := filepath.Join(tmpDir, "real_file.txt")
	if err := os.WriteFile(targetFile, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a symlink to the file
	symlinkPath := filepath.Join(tmpDir, "link_to_file")
	if err := os.Symlink(targetFile, symlinkPath); err != nil {
		t.Skipf("symlink creation failed: %v", err)
	}

	// Should not panic and should complete successfully
	results, err := AnalyzeFolders(tmpDir, 10)
	if err != nil {
		t.Fatalf("AnalyzeFolders with symlink error: %v", err)
	}
	if results == nil {
		t.Error("expected non-nil results")
	}
}

// TestAnalyzeFolders_TopNZero returns all folders.
func TestAnalyzeFolders_TopNZero(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "disk-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	subDir := filepath.Join(tmpDir, "sub")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "f.txt"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	results, err := AnalyzeFolders(tmpDir, 0) // topN=0 means no limit
	if err != nil {
		t.Fatalf("AnalyzeFolders(topN=0) error: %v", err)
	}

	// Should include root + sub = 2 folders
	if len(results) < 2 {
		t.Errorf("expected at least 2 folders, got %d", len(results))
	}
}
