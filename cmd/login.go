package cmd

import (
	"fmt"
	"task-cli/internal/auth"

	"github.com/spf13/cobra"
)

// loginCmd represents the login command
var loginCmd = &cobra.Command{
	Use:   "login [usuario] [contraseña]",
	Short: "Log in to Task Tracker",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		password := args[1]

		err := auth.Login(username, password)
		if err != nil {
			fmt.Println("Error logging in:", err)
			return
		}

		fmt.Printf("Welcome, %s!\n", username)	},
}

func init() {
	rootCmd.AddCommand(loginCmd)

}
