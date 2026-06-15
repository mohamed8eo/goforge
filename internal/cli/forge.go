package cli

import (
	"github.com/mohamed8eo/goforge/internal/forge"
	"github.com/spf13/cobra"
)

var forgeCmd = &cobra.Command{
	Use:   "forge",
	Short: "Forge your project with frameworks, drivers, and tools",
	Long:  `A multi-step TUI to help you install and configure Go frameworks, database drivers, and migration tools.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return forge.RunTUI()
	},
}

func init() {
	rootCmd.AddCommand(forgeCmd)
}
