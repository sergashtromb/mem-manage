package cmd

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"windisk/internal/registry"
	"windisk/internal/ui"
)

// appsCmd represents the apps command.
var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "Analyze installed applications",
	Long: `Scan the Windows Registry to list all installed applications,
showing their names, versions, install locations, and sizes.

Examples:
  windisk apps                    Show top 50 installed apps
  windisk apps --all              Include system components
  windisk apps --min-size 500MB   Only apps larger than 500 MB
  windisk apps --top 100          Show top 100 apps`,
	Run: func(cmd *cobra.Command, args []string) {
		showAll, _ := cmd.Flags().GetBool("all")
		topN, _ := cmd.Flags().GetInt("top")
		minSizeStr, _ := cmd.Flags().GetString("min-size")

		if topN <= 0 {
			topN = 50
		}

		// Parse min-size
		minSize, err := parseSize(minSizeStr)
		if err != nil {
			ui.PrintError("Invalid --min-size value: " + err.Error())
			os.Exit(1)
		}

		ui.PrintInfo("Scanning Windows Registry for installed applications...")

		apps, err := registry.ReadInstalledApps(showAll)
		if err != nil {
			ui.PrintError("Error reading registry: " + err.Error())
			os.Exit(1)
		}

		if len(apps) == 0 {
			ui.PrintInfo("No applications found.")
			return
		}

		// Filter by min-size
		if minSize > 0 {
			filtered := make([]registry.InstalledApp, 0)
			for _, app := range apps {
				if app.EstimatedSize >= minSize {
					filtered = append(filtered, app)
				}
			}
			apps = filtered
		}

		if len(apps) == 0 {
			ui.PrintInfo("No applications match the specified filters.")
			return
		}

		// Sort by size descending
		sort.Slice(apps, func(i, j int) bool {
			return apps[i].EstimatedSize > apps[j].EstimatedSize
		})

		// Limit to top-N
		if topN < len(apps) {
			apps = apps[:topN]
		}

		ui.PrintSuccess("Registry scan complete. Found " + strconv.Itoa(len(apps)) + " applications.")
		ui.RenderAppsTable(apps)
	},
}

func init() {
	appsCmd.Flags().BoolP("all", "a", false, "Show system components as well")
	appsCmd.Flags().IntP("top", "t", 50, "Show only top N apps by size")
	appsCmd.Flags().StringP("min-size", "m", "", "Minimum size filter (e.g. 100MB, 1GB, 500KB)")
	rootCmd.AddCommand(appsCmd)
}

// parseSize parses a human-readable size string like "100MB", "1.5GB", "500KB" into bytes.
// Returns 0 if the string is empty.
func parseSize(s string) (int64, error) {
	if strings.TrimSpace(s) == "" {
		return 0, nil
	}

	s = strings.TrimSpace(strings.ToUpper(s))

	// Try plain number (interpreted as bytes)
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n, nil
	}

	// Parse with unit suffix
	multipliers := map[string]int64{
		"TB": 1 << 40,
		"GB": 1 << 30,
		"MB": 1 << 20,
		"KB": 1 << 10,
		"B":  1,
	}

	for _, unit := range []string{"TB", "GB", "MB", "KB", "B"} {
		if strings.HasSuffix(s, unit) {
			numStr := strings.TrimSuffix(s, unit)
			num, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return 0, fmt.Errorf("invalid number %q in size %q", numStr, s)
			}
			result := int64(num * float64(multipliers[unit]))
			return result, nil
		}
	}

	return 0, fmt.Errorf("unrecognized size format %q (use e.g. 100MB, 1.5GB, 500KB)", s)
}
