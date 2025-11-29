package cmd

import (
	"fmt"

	"github.com/phankieuphu/go-hexagonal-cli/generator"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a hexagonal project",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectName := args[0]
		fmt.Println("Generating project:", projectName)
		generator.GenerateProject(projectName)
		fmt.Println("Done.")
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
