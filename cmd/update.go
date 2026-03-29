package cmd

import (
	"fmt"
	"strconv"
	"task-cli/internal/auth"
	"task-cli/internal/storage"

	"github.com/spf13/cobra"
)

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update [ID] '[Nueva Descripcion]'",
	Short: "Updates the description of an existing task",
	Args: cobra.ExactArgs(2),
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

		newDescription := args[1]

		err = storage.UpdateTask(username, id, newDescription)
		if err != nil {
			fmt.Println("Error updating:", err)
			return
		}

		fmt.Printf("Task %d updated successfully.\n", id)
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)

}
