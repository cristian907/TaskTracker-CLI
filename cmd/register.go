package cmd

import (
	"fmt"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// registerCmd represents the register command
var registerCmd = &cobra.Command{
	Use:   "register [usuario] [contraseña]",
	Short: "Creates a new user account",
	Args: cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		password := args[1]

		err := storage.RegisterUser(username, password)
		if err != nil {
			fmt.Println("Error registering:", err)
			return
		}

		fmt.Printf("User '%s' registered successfully!\n", username)
		fmt.Printf("You can now log in by running: task-cli login %s %s\n", username, password)

	},
}

func init() {
	rootCmd.AddCommand(registerCmd)

}
