// Package ui provides terminal output utilities using PTerm.
// It handles tables, charts, color-coded output, and summary lines.
// When output is redirected to a file (non-TTY), colors and graphics
// are automatically disabled.
package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/pterm/pterm"

	"windisk/internal/disk"
	"windisk/internal/registry"
)

// globalNoColor is a mutex-protected flag for the --no-color CLI option.
var (
	globalNoColor bool
	noColorMu     sync.RWMutex
)

// DisableColors disables colored output globally.
// Called from cmd/root.go PersistentPreRun when --no-color is set.
func DisableColors() {
	noColorMu.Lock()
	globalNoColor = true
	noColorMu.Unlock()
	pterm.DisableColor()
	pterm.DisableStyling()
}

// isColorDisabled returns true if colors should be suppressed.
func isColorDisabled() bool {
	noColorMu.RLock()
	defer noColorMu.RUnlock()
	return globalNoColor
}

// isTTY checks whether stdout is a terminal.
func isTTY() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

// ensureTTY disables PTerm colors when output is not a TTY or --no-color is set.
func ensureTTY() {
	if !isTTY() || isColorDisabled() {
		pterm.DisableColor()
		pterm.DisableStyling()
	}
}

// ---------------------------------------------------------------------------
// Info / Success / Error helpers
// ---------------------------------------------------------------------------

// PrintInfo prints an informational message with a blue info icon.
func PrintInfo(msg string) {
	ensureTTY()
	pterm.Info.Println(msg)
}

// PrintSuccess prints a success message with a green checkmark.
func PrintSuccess(msg string) {
	ensureTTY()
	pterm.Success.Println(msg)
}

// PrintError prints an error message with a red X.
func PrintError(msg string) {
	ensureTTY()
	pterm.Error.Println(msg)
}

// PrintWarning prints a warning message with a yellow exclamation.
func PrintWarning(msg string) {
	ensureTTY()
	pterm.Warning.Println(msg)
}

// PrintProgressBar creates and returns a progress bar for tracking operations.
func PrintProgressBar(max int) *pterm.ProgressbarPrinter {
	bar, _ := pterm.DefaultProgressbar.
		WithTitle("Progress").
		WithTotal(max).
		Start()
	return bar
}

// PrintJSON prints data as formatted JSON to stdout.
func PrintJSON(data interface{}) {
	jsonBytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(jsonBytes))
}

// ---------------------------------------------------------------------------
// App table rendering
// ---------------------------------------------------------------------------

// ColorLevel represents a size category for color coding.
type ColorLevel int

const (
	ColorSmall    ColorLevel = iota // < 100 MB — green
	ColorMedium                     // 100 MB – 1 GB — yellow
	ColorLarge                      // > 1 GB — red
)

// ColorForSize returns the color level for a given size in bytes.
func ColorForSize(size int64) ColorLevel {
	const (
		medium = 100 * 1024 * 1024 // 100 MB
		large  = 1024 * 1024 * 1024 // 1 GB
	)
	switch {
	case size < 0:
		return ColorSmall
	case size < medium:
		return ColorSmall
	case size < large:
		return ColorMedium
	default:
		return ColorLarge
	}
}

// ColorForSizeString returns a colorized string for the given size.
func ColorForSizeString(size int64) string {
	switch ColorForSize(size) {
	case ColorSmall:
		return pterm.Green(disk.FormatSize(size))
	case ColorMedium:
		return pterm.Yellow(disk.FormatSize(size))
	case ColorLarge:
		return pterm.Red(disk.FormatSize(size))
	default:
		return disk.FormatSize(size)
	}
}

// RenderAppsTable renders a color-coded table of installed applications.
// Sorted by size descending. Shows total count and total size.
func RenderAppsTable(apps []registry.InstalledApp) {
	ensureTTY()

	if len(apps) == 0 {
		PrintInfo("No applications found.")
		return
	}

	// Sort by size descending
	sorted := make([]registry.InstalledApp, len(apps))
	copy(sorted, apps)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].EstimatedSize > sorted[j].EstimatedSize
	})

	// Build table rows
	headers := []string{"#", "Program", "Size", "Publisher", "Path"}
	rows := make([][]string, len(sorted))

	var totalSize int64
	for i, app := range sorted {
		totalSize += app.EstimatedSize
		rows[i] = []string{
			fmt.Sprintf("%d", i+1),
			truncate(app.DisplayName, 40),
			ColorForSizeString(app.EstimatedSize),
			truncate(app.Publisher, 25),
			truncate(app.InstallLocation, 45),
		}
	}

	// Print table
	box := pterm.DefaultBox.WithTitle("Installed Applications")
	tableData := pterm.TableData{headers}
	for _, row := range rows {
		tableData = append(tableData, row)
	}
	box.Println(pterm.DefaultTable.WithHasHeader(true).WithData(tableData))

	// Summary line
	PrintSummary(len(sorted), totalSize)
}

// ---------------------------------------------------------------------------
// Folder table + bar chart + pie chart rendering
// ---------------------------------------------------------------------------

// RenderFolders renders a table, bar chart, and pie chart for folder sizes.
func RenderFolders(infos []disk.FolderInfo) {
	ensureTTY()

	if len(infos) == 0 {
		PrintInfo("No folders found.")
		return
	}

	// --- Table ---
	headers := []string{"#", "Folder", "Size", "Files"}
	rows := make([][]string, len(infos))
	var totalSize int64

	for i, info := range infos {
		totalSize += info.Size
		rows[i] = []string{
			fmt.Sprintf("%d", i+1),
			truncate(info.Path, 55),
			ColorForSizeString(info.Size),
			formatCount(info.FileCount),
		}
	}

	tableData := pterm.TableData{headers}
	for _, row := range rows {
		tableData = append(tableData, row)
	}
	pterm.DefaultBox.WithTitle("Top Folders by Size").
		Println(pterm.DefaultTable.WithHasHeader(true).WithData(tableData))

	// --- Bar chart (top 10) ---
	top10 := infos
	if len(top10) > 10 {
		top10 = top10[:10]
	}

	if isTTY() && !isColorDisabled() {
		printBarChart(top10)
	} else {
		printBarChartASCII(top10)
	}

	// --- Pie chart ---
	if isTTY() && !isColorDisabled() {
		printPieChart(infos)
	} else {
		printPieChartASCII(infos)
	}

	// --- Summary ---
	PrintSummary(len(infos), totalSize)
}

// ---------------------------------------------------------------------------
// Bar chart: rich (TTY) and ASCII (non-TTY)
// ---------------------------------------------------------------------------

// printBarChart renders a colored horizontal bar chart for the top 10 folders.
func printBarChart(infos []disk.FolderInfo) {
	var maxSize int64
	for _, info := range infos {
		if info.Size > maxSize {
			maxSize = info.Size
		}
	}
	if maxSize == 0 {
		return
	}

	chartWidth := 30

	pterm.Println()
	pterm.Println("Top Folders (visual):")

	for _, info := range infos {
		label := shortLabel(info.Path)
		barLen := int(float64(info.Size) / float64(maxSize) * float64(chartWidth))
		if barLen < 1 && info.Size > 0 {
			barLen = 1
		}

		bar := strings.Repeat("█", barLen)
		sizeStr := disk.FormatSize(info.Size)

		switch ColorForSize(info.Size) {
		case ColorSmall:
			pterm.Printf("  %s %s %s\n", pterm.Green(bar), pterm.Gray(label), pterm.Gray(sizeStr))
		case ColorMedium:
			pterm.Printf("  %s %s %s\n", pterm.Yellow(bar), pterm.Gray(label), pterm.Gray(sizeStr))
		case ColorLarge:
			pterm.Printf("  %s %s %s\n", pterm.Red(bar), pterm.Gray(label), pterm.Gray(sizeStr))
		default:
			pterm.Printf("  %s %s %s\n", bar, pterm.Gray(label), pterm.Gray(sizeStr))
		}
	}

	pterm.Println()
}

// printBarChartASCII renders a plain-text horizontal bar chart.
func printBarChartASCII(infos []disk.FolderInfo) {
	var maxSize int64
	for _, info := range infos {
		if info.Size > maxSize {
			maxSize = info.Size
		}
	}
	if maxSize == 0 {
		return
	}

	chartWidth := 30

	fmt.Println()
	fmt.Println("Top Folders (visual):")

	for _, info := range infos {
		label := shortLabel(info.Path)
		barLen := int(float64(info.Size) / float64(maxSize) * float64(chartWidth))
		if barLen < 1 && info.Size > 0 {
			barLen = 1
		}

		bar := strings.Repeat("#", barLen)
		sizeStr := disk.FormatSize(info.Size)

		fmt.Printf("  %s %s %s\n", bar, label, sizeStr)
	}

	fmt.Println()
}

// ---------------------------------------------------------------------------
// Pie chart: rich (TTY) and ASCII (non-TTY)
// ---------------------------------------------------------------------------

// printPieChart renders a colored pie chart showing the proportion of each folder.
func printPieChart(infos []disk.FolderInfo) {
	var totalSize int64
	for _, info := range infos {
		totalSize += info.Size
	}
	if totalSize == 0 {
		return
	}

	display := infos
	if len(display) > 8 {
		display = display[:8]
	}

	pieChars := []rune("▁▂▃▄▅▆▇█")
	pieWidth := 40

	pterm.Println()
	pterm.Println("Disk Usage Distribution:")

	segments := make([]rune, pieWidth)
	for i := range segments {
		segments[i] = pieChars[0]
	}

	pos := 0
	for _, info := range display {
		segLen := int(float64(info.Size) / float64(totalSize) * float64(pieWidth))
		if segLen < 1 {
			segLen = 1
		}

		pct := float64(pos) / float64(pieWidth)
		charIdx := int(pct * float64(len(pieChars)-1))
		if charIdx >= len(pieChars) {
			charIdx = len(pieChars) - 1
		}
		char := pieChars[charIdx]

		for j := 0; j < segLen && pos < pieWidth; j++ {
			segments[pos] = char
			pos++
		}
	}

	pieBar := string(segments)
	pterm.Printf("  %s\n", pieBar)

	pterm.Println()
	for _, info := range display {
		pct := float64(info.Size) / float64(totalSize) * 100
		label := shortLabel(info.Path)
		pterm.Printf("    %s: %.1f%% (%s)\n",
			pcolor(label, info.Size),
			pct,
			disk.FormatSize(info.Size),
		)
	}

	pterm.Println()
}

// printPieChartASCII renders a plain-text pie chart with proportional bars.
func printPieChartASCII(infos []disk.FolderInfo) {
	var totalSize int64
	for _, info := range infos {
		totalSize += info.Size
	}
	if totalSize == 0 {
		return
	}

	display := infos
	if len(display) > 8 {
		display = display[:8]
	}

	fmt.Println()
	fmt.Println("Disk Usage Distribution:")

	barWidth := 40

	// Print proportional bars
	for _, info := range display {
		pct := float64(info.Size) / float64(totalSize) * 100
		barLen := int(pct / 100 * float64(barWidth))
		if barLen < 1 && info.Size > 0 {
			barLen = 1
		}

		bar := strings.Repeat("=", barLen)
		label := shortLabel(info.Path)
		sizeStr := disk.FormatSize(info.Size)

		fmt.Printf("  %s %s %.1f%% (%s)\n", bar, label, pct, sizeStr)
	}

	fmt.Println()
}

// pcolor returns a colorized label.
func pcolor(label string, size int64) string {
	switch ColorForSize(size) {
	case ColorSmall:
		return pterm.Green(label)
	case ColorMedium:
		return pterm.Yellow(label)
	case ColorLarge:
		return pterm.Red(label)
	default:
		return label
	}
}

// ---------------------------------------------------------------------------
// Summary
// ---------------------------------------------------------------------------

// PrintSummary prints the final summary line: total count and total size.
func PrintSummary(count int, totalSize int64) {
	ensureTTY()
	fmt.Println()
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("  %s %d items, total size: %s\n",
		pterm.Green("✔"),
		count,
		disk.FormatSize(totalSize),
	)
	fmt.Println(strings.Repeat("─", 60))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// truncate shortens a string to max runes, appending "..." if truncated.
func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

// shortLabel returns the last 2 components of a path.
func shortLabel(path string) string {
	path = strings.ReplaceAll(path, "\\", "/")
	parts := strings.Split(path, "/")
	n := len(parts)
	if n <= 2 {
		return path
	}
	return strings.Join(parts[n-2:], "/")
}

// formatCount formats a file count with thousand separators.
func formatCount(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}
	if n < 10000 {
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprintf("%dk", n/1000)
}
