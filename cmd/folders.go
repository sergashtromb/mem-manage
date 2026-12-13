package cmd

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"windisk/internal/disk"
	"windisk/internal/ui"
)

// foldersCmd represents the folders command.
var foldersCmd = &cobra.Command{
	Use:   "folders [path]",
	Short: "Analyze folder sizes and disk usage",
	Long: `Traverse the specified directory (or current directory by default)
and calculate the size of each subfolder. Displays a sorted table,
a visual bar chart (top 10), and a pie chart showing distribution.

Examples:
  windisk folders                 Analyze current directory
  windisk folders C:\\Users       Analyze Users folder
  windisk folders --top 5         Show only top 5 folders`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		// Resolve to absolute path for better display
		absPath, err := filepath.Abs(path)
		if err != nil {
			ui.PrintError("Error resolving path: " + err.Error())
			os.Exit(1)
		}

		topN, _ := cmd.Flags().GetInt("top")
		if topN <= 0 {
			topN = 10
		}

		ui.PrintInfo("Analyzing folder sizes in: " + absPath)

		infos, err := disk.AnalyzeFolders(absPath, topN)
		if err != nil {
			ui.PrintError("Error: " + err.Error())
			os.Exit(1)
		}

		if len(infos) == 0 {
			ui.PrintInfo("No folders found.")
			return
		}

		ui.RenderFolders(infos)
	},
}

func init() {
	foldersCmd.Flags().IntP("top", "n", 10, "Show only top N folders")
	rootCmd.AddCommand(foldersCmd)
}
