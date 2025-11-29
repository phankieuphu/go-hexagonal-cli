package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "hexagonal",
	Short: "Hexagonal Architecture project generator",
}

func Execute() error {
	return rootCmd.Execute()
}
