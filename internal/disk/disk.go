// Package disk provides filesystem traversal utilities for analyzing
// disk usage and folder sizes with parallel processing.
package disk

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/pterm/pterm"
)

// FolderInfo holds metadata about a single folder's contents.
type FolderInfo struct {
	Path      string `json:"path"`
	Size      int64  `json:"size_bytes"`
	FileCount int    `json:"file_count"`
}

// AnalyzeFolders scans the directory tree rooted at `root`, calculates
// the total size and file count for each folder, and returns the top-N
// largest folders sorted by size descending.
//
// Parallelism: up to maxConcurrency goroutines process folders concurrently.
// Symlinks are skipped to avoid infinite loops. Permission errors are
// logged as warnings and skipped — the scan continues.
//
// If topN <= 0, all folders are returned (sorted).
func AnalyzeFolders(root string, topN int) ([]FolderInfo, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve path %q: %w", root, err)
	}

	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, fmt.Errorf("path %q does not exist", root)
	}

	// Phase 1: collect all folder paths (fast, single-threaded)
	folderPaths, err := collectFolders(root)
	if err != nil {
		return nil, fmt.Errorf("collect folders: %w", err)
	}

	if len(folderPaths) == 0 {
		return []FolderInfo{}, nil
	}

	// Phase 2: calculate sizes in parallel
	results := make([]FolderInfo, len(folderPaths))

	bar, _ := pterm.DefaultProgressbar.
		WithTitle("Scanning folders").
		WithTotal(len(folderPaths)).
		Start()

	const maxConcurrency = 16
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrency)

	for i, path := range folderPaths {
		wg.Add(1)
		sem <- struct{}{} // acquire worker slot

		go func(idx int, folderPath string) {
			defer wg.Done()
			defer func() { <-sem }() // release slot

			info, calcErr := calculateFolderSize(folderPath)
			if calcErr != nil {
				pterm.Warning.Printf("  ⚠ %s: %v\n", folderPath, calcErr)
			}

			results[idx] = FolderInfo{
				Path:      folderPath,
				Size:      info.Size,
				FileCount: info.FileCount,
			}

			bar.Increment()
		}(i, path)
	}

	wg.Wait()
	bar.Stop()

	// Filter out entries that failed completely (zero-length path)
	var valid []FolderInfo
	for _, r := range results {
		if r.Path != "" {
			valid = append(valid, r)
		}
	}

	// Sort descending by size
	sort.Slice(valid, func(i, j int) bool {
		if valid[i].Size != valid[j].Size {
			return valid[i].Size > valid[j].Size
		}
		return valid[i].Path < valid[j].Path // stable tie-break
	})

	// Top-N
	if topN > 0 && topN < len(valid) {
		valid = valid[:topN]
	}

	return valid, nil
}

// collectFolders walks the directory tree and returns a slice of all
// folder paths (including root). Symlinks are skipped.
func collectFolders(root string) ([]string, error) {
	var folders []string

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			// Permission denied or other error — warn and skip
			pterm.Warning.Printf("  ⚠ Skipping %s: %v\n", path, err)
			return nil // continue walking
		}

		folders = append(folders, path)
		return nil
	})

	return folders, err
}

// calculateFolderSize recursively computes the total size and file count
// of all files under the given folder. Symlinks are skipped.
func calculateFolderSize(folderPath string) (FolderInfo, error) {
	var size int64
	var fileCount int

	err := filepath.WalkDir(folderPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			// Permission denied — skip this subtree
			pterm.Warning.Printf("    ⚠ %s: %v\n", path, err)
			return nil // continue
		}

		// Skip symlinks to avoid infinite loops
		if d.Type()&os.ModeSymlink != 0 {
			pterm.Warning.Printf("    ⚠ Symlink skipped: %s\n", path)
			return nil
		}

		if d.IsDir() {
			return nil // directories themselves have no size
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		size += info.Size()
		fileCount++
		return nil
	})

	return FolderInfo{
		Path:      folderPath,
		Size:      size,
		FileCount: fileCount,
	}, err
}

// FormatSize converts bytes to a human-readable string (B, KB, MB, GB).
func FormatSize(bytes int64) string {
	const unit = 1024
	if bytes == 0 {
		return "0 B"
	}
	if bytes < 0 {
		return "-" + FormatSize(-bytes)
	}

	units := []string{"B", "KB", "MB", "GB", "TB"}
	unitIndex := 0
	size := float64(bytes)
	for size >= unit && unitIndex < len(units)-1 {
		size /= unit
		unitIndex++
	}

	if unitIndex == 0 {
		return fmt.Sprintf("%d %s", int(size), units[unitIndex])
	}
	return fmt.Sprintf("%.1f %s", size, units[unitIndex])
}
