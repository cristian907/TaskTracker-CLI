package cmd

import (
	"fmt"
	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add '[descripcion]'",
	Short: "Add a new task to your list",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username, err := auth.GetCurrentUser()
		if err != nil {
			fmt.Println(err)
			return
		}

		descripcion := args[0]

		task, err := storage.AddTask(username, descripcion)
		if err != nil {
			fmt.Println("Error saving task:", err)
			return
		}

		fmt.Printf("Task successfully added (ID: %d)\n", task.ID)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

}
