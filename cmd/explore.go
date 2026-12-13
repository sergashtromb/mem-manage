package cmd

import (
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"windisk/internal/explore"
	"windisk/internal/ui"
)

// exploreCmd represents the explore command.
var exploreCmd = &cobra.Command{
	Use:   "explore [path]",
	Short: "Interactive file system explorer",
	Long: `Launch an interactive terminal-based file explorer with:
  - Arrow key navigation
  - Visual size bars for directories
  - Sort by name, size, or modification time
  - Navigate into folders and go back

Examples:
  windisk explore                 Start in current directory
  windisk explore C:\\Users       Start in Users folder`,
	Args: cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			ui.PrintError("Error resolving path: " + err.Error())
			os.Exit(1)
		}

		if _, err := os.Stat(absPath); os.IsNotExist(err) {
			ui.PrintError("Directory does not exist: " + absPath)
			os.Exit(1)
		}

		m, err := explore.New(absPath)
		if err != nil {
			ui.PrintError("Error starting explorer: " + err.Error())
			os.Exit(1)
		}

		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			ui.PrintError("Explorer error: " + err.Error())
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(exploreCmd)
}
