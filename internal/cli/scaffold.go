/*
Copyright © 2026 Mohamed Elmorsy
*/
package cli

import (
	"log"
	"path/filepath"

	"github.com/mohamed8eo/goforge/internal/scaffold"

	"github.com/spf13/cobra"
)

var scaffoldCmd = &cobra.Command{
	Use:   "scaffold",
	Short: "Create a Go project structure from a YAML file",
	Long: `Scaffold reads a YAML config file and generates your Go project
folder structure with all the files and directories defined in it.

If no file is provided, goforge looks for:
  1. goforge.yaml       (current directory)
  2. .goforge.yaml      (current directory)
  3. Interactive TUI will be launched with embedded templates

Examples:
  goforge scaffold                        # uses goforge.yaml in cwd
  goforge scaffold -f my-api.yaml         # custom yaml file
  goforge scaffold -o ./my-project        # output to specific folder
  goforge scaffold --dry-run              # preview without writing
  goforge scaffold -f api.yaml --force    # overwrite existing files`,

	RunE: func(cmd *cobra.Command, args []string) error {
		file, err := cmd.Flags().GetString("file")
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}

		output, err := cmd.Flags().GetString("output")
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}

		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			log.Fatalf("error: %s\n", err.Error())
		}

		if file == "" {
			return scaffold.RunTUI(output, dryRun, force)
		}

		projectName := filepath.Base(output)
		if projectName == "." || projectName == string(filepath.Separator) {
			projectName = "project"
		}

		return scaffold.Run(file, projectName, output, dryRun, force)
	},
}

func init() {
	rootCmd.AddCommand(scaffoldCmd)

	scaffoldCmd.Flags().StringP("file", "f", "", "path to YAML config file")
	scaffoldCmd.Flags().StringP("output", "o", ".", "output directory")
	scaffoldCmd.Flags().Bool("dry-run", false, "preview structure without writing any files")
	scaffoldCmd.Flags().Bool("force", false, "overwrite existing files instead of skipping")
}
