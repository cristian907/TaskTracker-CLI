package cmd

import (
	"fmt"
	"strconv"
	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [ID]",
	Short: "Delete a task by its ID",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username, err := auth.GetCurrentUser()
		if err != nil {
			fmt.Println(err)
			return
		}

		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("Error: ID must be a valid number")
			return
		}

		err = storage.DeleteTask(username, id)
		if err != nil {
			fmt.Println("Error deleting:", err)
			return
		}

		fmt.Printf("Task %d successfully deleted.\n", id)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

}
