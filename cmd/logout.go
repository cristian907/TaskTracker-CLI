package cmd

import (
	"fmt"
	"task-cli/internal/auth"

	"github.com/spf13/cobra"
)

// logoutCmd represents the logout command
var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logs out the current user",
	Run: func(cmd *cobra.Command, args []string) {
		err := auth.LogOut()
		if err != nil {
			fmt.Println("Error logging out:", err)
			return
		}
		fmt.Println("Session successfully closed.")
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)

}
