package cmd

import (
	"mm/internal/install"
	"mm/internal/ui"

	"github.com/spf13/cobra"
)

// installCmd represents the install command.
var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install mm to user directory and add to PATH",
	Long: `Copies the current mm binary to %LOCALAPPDATA%\Programs\mm
and adds that directory to the user PATH via the Windows Registry (HKCU).

After running this command, open a new terminal for the PATH changes to take effect.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := install.Run(); err != nil {
			ui.PrintError("Install failed: " + err.Error())
			return
		}
	},
}

func init() {
	rootCmd.AddCommand(installCmd)
}
