package cmd

import (
	"os"
	"runtime"

	"github.com/spf13/cobra"

	"mm/internal/ui"
)

// rootCmd represents the base command executed when no arguments are provided.
var rootCmd = &cobra.Command{
	Use:   "mm",
	Short: "Windows disk and application analyzer",
	Long: `mm — CLI utility for analyzing disk usage and installed applications on Windows.

Commands:
  apps      Analyze installed applications (queries Windows Registry)
  folders   Analyze folder sizes and disk usage
  explore   Interactive file system explorer with visual bars

Examples:
  mm apps                    Show top 50 installed apps
  mm apps --all              Include system components
  mm apps --min-size 500MB   Only apps larger than 500 MB
  mm folders                 Analyze current directory
  mm folders C:\\Users       Analyze Users folder
  mm explore                 Start interactive explorer
  mm explore C:\\Users       Start explorer in Users folder`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		noColor, _ := cmd.Flags().GetBool("no-color")
		if noColor {
			ui.DisableColors()
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if runtime.GOOS != "windows" {
		ui.PrintWarning("WARNING: This tool is designed for Windows. Registry features may not work.")
	}

	if err := rootCmd.Execute(); err != nil {
		ui.PrintError(err.Error())
		os.Exit(1)
	}
}

func init() {
	rootCmd.CompletionOptions.DisableDefaultCmd = true
	rootCmd.Flags().BoolP("no-color", "C", false, "Disable colored output")
}
