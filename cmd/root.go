package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "task-cli",
	Short: "A multi-user Task Tracker CLI",
	Long: `Task Tracker is a command-line application to manage your tasks.
It supports multiple users and saves information locally in JSON files.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Flags globales (Persistent Flags) y locales se agregarán aquí si son necesarios a futuro.
}
