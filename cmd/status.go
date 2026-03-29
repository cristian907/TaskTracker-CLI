package cmd

import (
	"fmt"
	"task-cli/internal/auth"

	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Shows which user is currently logged in",
	Run: func(cmd *cobra.Command, args []string) {
		username, err := auth.GetCurrentUser()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Active session: '%s'.\n", username)
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)

}
